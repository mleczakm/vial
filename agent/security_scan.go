package agent

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os/exec"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/henrygd/beszel/agent/security"
	"github.com/henrygd/beszel/agent/utils"
	securityEntity "github.com/henrygd/beszel/internal/entities/security"
)

const (
	// securityScanInterval is slightly below the hub's one minute poll so jitter doesn't skip a scan.
	securityScanInterval = 50 * time.Second
	// securityScanTimeout bounds a whole scan, across all containers.
	securityScanTimeout = 25 * time.Second
	// securityMaxLines is the newest lines read per source and scan. Docker needs
	// it too: with a tail, it seeks from the end instead of reading the whole log file.
	securityMaxLines = 2000
	// securityMaxBytes is the most log data read per source and scan.
	securityMaxBytes = 1024 * 1024
	// securityLineBuffer is the longest part of a line that is inspected.
	securityLineBuffer = 8 * 1024

	// tcpSynRecvIndex is the half-open connection count in Agent.tcpConnections.
	tcpSynRecvIndex = 4
	// synFloodThreshold is far above what a busy server sees outside of an attack.
	synFloodThreshold = 256
)

// securityContainer is a running container whose logs can be scanned.
type securityContainer struct {
	id   string
	name string
}

// securityScanner looks for attacks in container logs and the host's
// authentication log. It has no goroutine or open stream between scans: each
// hub poll that asks for a scan starts one short background pass over the lines
// written since the last one, reading a single source at a time.
type securityScanner struct {
	docker  *dockerManager
	journal bool // the system journal can be read

	mu        sync.Mutex // guards the fields below
	report    *securityEntity.Report
	running   bool
	scannedAt time.Time

	// Only used by the running scan.
	tracker *security.Tracker
	since   map[string]time.Time // end of the last scanned period by container ID, "" for the journal
}

// newSecurityScanner returns nil if scanning is disabled with SKIP_SECURITY_SCAN.
func newSecurityScanner(a *Agent) *securityScanner {
	if skip, _ := utils.GetEnv("SKIP_SECURITY_SCAN"); skip == "true" {
		return nil
	}
	return &securityScanner{
		docker:  a.dockerManager,
		journal: a.systemdManager != nil && a.systemdManager.logsEnabled,
	}
}

// get returns the report of the last finished scan, nil if there is none, and
// starts the next scan in the background so metrics never wait for logs.
func (s *securityScanner) get(now time.Time, containers []securityContainer, synRecv uint32) *securityEntity.Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running && now.Sub(s.scannedAt) >= securityScanInterval {
		s.running = true
		s.scannedAt = now
		go func() {
			report := s.scan(now, containers, synRecv)
			s.mu.Lock()
			s.report = report
			s.running = false
			s.mu.Unlock()
		}()
	}
	return s.report
}

func (s *securityScanner) scan(now time.Time, containers []securityContainer, synRecv uint32) *securityEntity.Report {
	ctx, cancel := context.WithTimeout(context.Background(), securityScanTimeout)
	defer cancel()

	if s.tracker == nil {
		s.tracker = security.NewTracker()
		s.since = make(map[string]time.Time)
	}
	s.tracker.Advance(now)

	if synRecv >= synFloodThreshold {
		s.tracker.SynFlood()
	}

	if s.journal {
		if err := s.scanJournal(ctx, s.sinceFor("", now), now); err != nil {
			slog.Debug("Security scan", "source", "journal", "err", err)
		} else {
			s.since[""] = now
		}
	}

	// Oldest first, so a source that didn't fit in the last scan goes first in this one.
	slices.SortStableFunc(containers, func(a, b securityContainer) int {
		return s.since[a.id].Compare(s.since[b.id])
	})
	reader := bufio.NewReaderSize(nil, securityLineBuffer)
	for _, ctr := range containers {
		if ctx.Err() != nil {
			break
		}
		if err := s.scanContainer(ctx, reader, ctr, s.sinceFor(ctr.id, now), now); err != nil {
			slog.Debug("Security scan", "source", ctr.name, "err", err)
			continue
		}
		s.since[ctr.id] = now
	}

	// Forget sources that are gone or have been failing for longer than the window.
	for id, since := range s.since {
		if now.Sub(since) > security.Window {
			delete(s.since, id)
		}
	}
	return s.tracker.Report(now)
}

// sinceFor returns where to resume a source. A source that is new to the scanner
// starts one window back, so an agent restart doesn't hide an ongoing attack.
func (s *securityScanner) sinceFor(id string, now time.Time) time.Time {
	oldest := now.Add(-security.Window)
	if since := s.since[id]; since.After(oldest) {
		return since
	}
	return oldest
}

func (s *securityScanner) scanContainer(ctx context.Context, lines *bufio.Reader, ctr securityContainer, since, until time.Time) error {
	endpoint, err := buildDockerContainerEndpoint(ctr.id, "logs", url.Values{
		"stdout": []string{"1"},
		"stderr": []string{"1"},
		"since":  []string{unixTimestamp(since)},
		"until":  []string{unixTimestamp(until)},
		"tail":   []string{strconv.Itoa(securityMaxLines)},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := s.docker.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("logs request failed: %s", resp.Status)
	}

	raw := bufio.NewReaderSize(io.LimitReader(resp.Body, securityMaxBytes), securityLineBuffer)
	if detectDockerMultiplexedStream(raw) {
		lines.Reset(&dockerFrameReader{r: raw})
	} else {
		lines.Reset(raw)
	}
	// Lines before a read error have been counted, so don't return it: reading the
	// same period again would count them twice.
	if err := forEachLine(lines, func(line []byte) { s.tracker.ContainerLine(line, ctr.name) }); err != nil {
		slog.Debug("Security scan", "source", ctr.name, "err", err)
	}
	return nil
}

// scanJournal reads authentication messages only. The identifiers are indexed by
// journald, so this stays cheap on hosts with a busy journal.
func (s *securityScanner) scanJournal(ctx context.Context, since, until time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "journalctl", "--system", "--quiet", "--no-pager", "--output=cat",
		"--since=@"+unixTimestamp(since), "--until=@"+unixTimestamp(until), "--lines="+strconv.Itoa(securityMaxLines),
		"--identifier=sshd", "--identifier=sshd-session", "--identifier=sshd-auth", "--identifier=dropbear",
		"--identifier=sudo", "--identifier=su")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	readErr := forEachLine(bufio.NewReaderSize(io.LimitReader(stdout, securityMaxBytes), securityLineBuffer), s.tracker.HostLine)
	if readErr != nil {
		slog.Debug("Security scan", "source", "journal", "err", readErr)
	}
	// Wait closes the pipe, so journalctl can't block if the size limit was reached.
	// Its exit code is irrelevant once lines have been counted.
	_ = cmd.Wait()
	return nil
}

// unixTimestamp formats t with microseconds, as accepted by Docker and journalctl.
func unixTimestamp(t time.Time) string {
	return fmt.Sprintf("%d.%06d", t.Unix(), t.Nanosecond()/1000)
}

// forEachLine calls fn with each line in r, without its line ending. The slice is
// only valid during the call. Lines longer than r's buffer are cut to its size.
func forEachLine(r *bufio.Reader, fn func(line []byte)) error {
	for {
		line, err := r.ReadSlice('\n')
		for len(line) > 0 && (line[len(line)-1] == '\n' || line[len(line)-1] == '\r') {
			line = line[:len(line)-1]
		}
		if len(line) > 0 {
			fn(line)
		}
		for errors.Is(err, bufio.ErrBufferFull) {
			_, err = r.ReadSlice('\n')
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

// dockerFrameReader strips the frame headers from Docker's multiplexed log stream.
type dockerFrameReader struct {
	r         *bufio.Reader
	remaining uint32
}

func (d *dockerFrameReader) Read(p []byte) (int, error) {
	for d.remaining == 0 {
		var header [8]byte
		if _, err := io.ReadFull(d.r, header[:]); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				err = io.EOF // cut off by the size limit
			}
			return 0, err
		}
		d.remaining = binary.BigEndian.Uint32(header[4:])
	}
	n, err := d.r.Read(p[:min(len(p), int(d.remaining))])
	d.remaining -= uint32(n)
	return n, err
}

// runningContainers lists the monitored running containers from the last poll.
// The caller must hold the agent lock.
func (dm *dockerManager) runningContainers() []securityContainer {
	if dm == nil {
		return nil
	}
	containers := make([]securityContainer, 0, len(dm.apiContainerList))
	for _, ctr := range dm.apiContainerList {
		if ctr.State != "running" || len(ctr.Names) == 0 || len(ctr.Names[0]) < 2 {
			continue
		}
		name := ctr.Names[0][1:]
		if dm.shouldExcludeContainer(name) {
			continue
		}
		if ctr.DisplayName != "" {
			name = ctr.DisplayName
		}
		containers = append(containers, securityContainer{id: ctr.Id, name: name})
	}
	return containers
}
