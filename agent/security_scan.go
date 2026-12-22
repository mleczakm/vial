package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/henrygd/beszel/agent/security"
	"github.com/henrygd/beszel/agent/utils"
	"github.com/henrygd/beszel/internal/common"
	securityEntity "github.com/henrygd/beszel/internal/entities/security"
	"github.com/henrygd/beszel/internal/entities/system"
)

const (
	// securityScanInterval is slightly below the hub's one minute poll so jitter doesn't skip a scan.
	securityScanInterval = 50 * time.Second
	// securityScanTimeout bounds a whole scan, across all containers.
	securityScanTimeout = 3 * time.Second
	// securityMaxBytes is the most log data read per source and scan.
	securityMaxBytes      = 512 * 1024
	securityTotalMaxBytes = 2 * 1024 * 1024
	// securityLineBuffer bounds buffered reads; records are limited by securityMaxBytes.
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
// authentication log. Only the optional auth file stays open between scans. Each
// hub poll that asks for a scan starts one short background pass over the lines
// written since the last one, reading a single source at a time.
type securityScanner struct {
	docker      *dockerManager
	journal     bool   // the system journal can be read
	authLog     string // optional host authentication log; takes precedence over journal
	authFile    *os.File
	authOffset  int64
	authDiscard bool // skip the remainder of a line larger than the read budget

	mu        sync.Mutex // guards the fields below
	report    *securityEntity.Report
	running   bool
	scannedAt time.Time

	// Only used by the running scan.
	tracker     *security.Tracker
	cursors     map[string]securityLogCursor
	lastAttempt map[string]time.Time
	stalls      map[string]int
	gaps        map[string]securityEntity.SourceGap
}

// Docker has no opaque log cursor. Resume inclusively at the last timestamp,
// skipping the number of records already consumed at that timestamp.
type securityLogCursor struct {
	timestamp time.Time
	seen      uint64
	journal   string
}

var errSecurityIncomplete = errors.New("security log scan incomplete")

const securityMaxCursorStalls = 3
const securityGapRetention = 24 * time.Hour

// newSecurityScanner returns nil if scanning is disabled with SKIP_SECURITY_SCAN.
func newSecurityScanner(a *Agent) *securityScanner {
	if skip, _ := utils.GetEnv("SKIP_SECURITY_SCAN"); skip == "true" {
		return nil
	}
	authLog, _ := utils.GetEnv("SECURITY_AUTH_LOG")
	return &securityScanner{
		docker:  a.dockerManager,
		journal: authLog == "" && a.systemdManager != nil && a.systemdManager.logsEnabled,
		authLog: authLog,
	}
}

// The metrics cache is shared across requests, including ones without SecurityScan.
// Attach the immutable report to a request-local copy even on a cache hit.
func (a *Agent) attachSecurityReport(data *system.CombinedData, options common.DataRequestOptions) *system.CombinedData {
	if !options.SecurityScan || a.securityScanner == nil || options.CacheTimeMs != defaultDataCacheTimeMs {
		return data
	}
	dockerStatus := "unconfigured"
	var containers []securityContainer
	if a.dockerManager != nil {
		dockerStatus = "unavailable"
		if data.Containers != nil {
			dockerStatus = "available"
			containers = a.dockerManager.runningContainers()
		}
	}
	response := *data
	response.Security = a.securityScanner.get(time.Now(), containers, a.tcpConnections[tcpSynRecvIndex], dockerStatus)
	return &response
}

// get returns the report of the last finished scan, nil if there is none, and
// starts the next scan in the background so metrics never wait for logs.
func (s *securityScanner) get(now time.Time, containers []securityContainer, synRecv uint32, dockerStatus string) *securityEntity.Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running && now.Sub(s.scannedAt) >= securityScanInterval {
		s.running = true
		s.scannedAt = now
		go func() {
			report := s.scanSources(now, containers, synRecv, dockerStatus != "unavailable")
			report.DockerStatus = dockerStatus
			s.mu.Lock()
			s.report = report
			s.running = false
			s.mu.Unlock()
		}()
	}
	// A scan from before an extended pause must not retrigger old findings.
	if s.report != nil && now.Sub(time.Unix(s.report.ScannedAt, 0)) > 3*time.Minute {
		return nil
	}
	return s.report
}

func (s *securityScanner) scan(now time.Time, containers []securityContainer, synRecv uint32) *securityEntity.Report {
	return s.scanSources(now, containers, synRecv, true)
}

func (s *securityScanner) scanSources(now time.Time, containers []securityContainer, synRecv uint32, containerListValid bool) *securityEntity.Report {
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), securityScanTimeout)
	defer cancel()
	if s.tracker == nil {
		s.tracker = security.NewTracker()
		s.cursors = make(map[string]securityLogCursor)
		s.lastAttempt = make(map[string]time.Time)
		s.stalls = make(map[string]int)
		s.gaps = make(map[string]securityEntity.SourceGap)
	}
	s.tracker.Advance(now)
	s.tracker.SynFlood(synRecv >= synFloodThreshold)
	remaining := int64(securityTotalMaxBytes)
	incomplete := !containerListValid
	skipped := 0
	hostStatus := "unavailable"
	var unavailable []string
	markUnavailable := func(name string) {
		if len(unavailable) < securityEntity.MaxReportedSources {
			unavailable = append(unavailable, name)
		}
	}
	if s.authLog != "" {
		hostStatus = "available"
		used, err := s.scanAuthFile(min(remaining, securityMaxBytes))
		remaining -= used
		if err != nil {
			incomplete = true
			hostStatus = "incomplete"
			slog.Warn("Security scan incomplete", "source", "auth log", "err", err)
		}
	} else if s.journal {
		hostStatus = "available"
		used, err := s.scanJournal(ctx, now, min(remaining, securityMaxBytes))
		remaining -= used
		if err != nil {
			incomplete = true
			hostStatus = "incomplete"
			slog.Warn("Security scan incomplete", "source", "journal", "err", err)
		}
	}
	if !containerListValid {
		containers = nil
	}
	// Rotate by last attempt even when a source is continuously busy or fails.
	slices.SortStableFunc(containers, func(a, b securityContainer) int {
		if order := s.lastAttempt[a.id].Compare(s.lastAttempt[b.id]); order != 0 {
			return order
		}
		if securityProxy(a.name) != securityProxy(b.name) {
			if securityProxy(a.name) {
				return -1
			}
			return 1
		}
		return 0
	})
	active := make(map[string]bool, len(containers))
	for _, ctr := range containers {
		active[ctr.id] = true
		if _, ok := s.cursors[ctr.id]; !ok {
			// Pin the first window even if this source is skipped or fails.
			s.cursors[ctr.id] = securityLogCursor{timestamp: now.Add(-security.Window)}
		}
	}
	for _, ctr := range containers {
		if ctx.Err() != nil || remaining <= 0 {
			incomplete = true
			skipped++
			markUnavailable(ctr.name)
			continue
		}
		budget := min(remaining, securityMaxBytes)
		before := s.cursors[ctr.id]
		used, blocked, err := s.scanContainer(ctx, ctr, now, budget)
		remaining -= used
		// Give a source cut short by the global limit a full turn next time.
		if used < budget || budget == securityMaxBytes {
			s.lastAttempt[ctr.id] = now
		}
		if err != nil {
			incomplete = true
			markUnavailable(ctr.name)
			slog.Warn("Security scan incomplete", "source", ctr.name, "err", err)
		}
		if err == nil || before != s.cursors[ctr.id] {
			delete(s.stalls, ctr.id)
		} else if budget == securityMaxBytes && used == budget {
			s.stalls[ctr.id]++
			if s.stalls[ctr.id] >= securityMaxCursorStalls {
				resume := now
				if !blocked.IsZero() {
					resume = blocked.Add(time.Nanosecond)
				}
				s.cursors[ctr.id] = securityLogCursor{timestamp: resume}
				s.recordContainerGap(ctr, now, "cursor_stalled")
			}
		}
	}
	// A vanished container cannot be resumed; keep active but failing sources.
	if containerListValid {
		for id := range s.cursors {
			if id != "" && !active[id] {
				delete(s.cursors, id)
			}
		}
		for id := range s.lastAttempt {
			if !active[id] {
				delete(s.lastAttempt, id)
				delete(s.stalls, id)
			}
		}
	}
	report := s.tracker.Report(now)
	report.Incomplete = report.Incomplete || incomplete
	report.HostLogStatus = hostStatus
	report.UnavailableSources = unavailable
	report.ScannedAt = now.Unix()
	for id, gap := range s.gaps {
		if now.Sub(time.Unix(gap.Time, 0)) >= securityGapRetention {
			delete(s.gaps, id)
			continue
		}
		report.RecentGaps = append(report.RecentGaps, gap)
	}
	slices.SortFunc(report.RecentGaps, func(a, b securityEntity.SourceGap) int { return strings.Compare(a.Source, b.Source) })
	slog.Debug("Security scan finished", "duration", time.Since(started), "bytes", securityTotalMaxBytes-remaining, "skipped_sources", skipped, "incomplete", report.Incomplete)
	return report
}

// Keep a warning visible even after subsequent scans succeed.
func (s *securityScanner) recordContainerGap(ctr securityContainer, now time.Time, reason string) {
	delete(s.stalls, ctr.id)
	if _, exists := s.gaps[ctr.id]; !exists && len(s.gaps) >= securityEntity.MaxReportedSources {
		var oldestID string
		var oldest int64
		for id, gap := range s.gaps {
			if oldestID == "" || gap.Time < oldest {
				oldestID, oldest = id, gap.Time
			}
		}
		delete(s.gaps, oldestID)
	}
	s.gaps[ctr.id] = securityEntity.SourceGap{Source: ctr.name, Time: now.Unix(), Reason: reason}
	slog.Warn("Security log cursor recovered with possible data loss", "source", ctr.name, "reason", reason)
}

func securityProxy(name string) bool {
	name = strings.ToLower(name)
	return strings.Contains(name, "caddy") || strings.Contains(name, "traefik") || strings.Contains(name, "nginx")
}

// Check the path before opening it (opening a FIFO may block), then verify the
// opened descriptor in case rotation replaced the file in the meantime.
func (s *securityScanner) openAuthFile(first bool) error {
	info, err := os.Stat(s.authLog)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("auth log is not a regular file")
	}
	f, err := os.Open(s.authLog)
	if err != nil {
		return err
	}
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		if err != nil {
			return err
		}
		return errors.New("auth log is not a regular file")
	}
	if s.authFile != nil {
		s.authFile.Close()
	}
	s.authFile, s.authOffset, s.authDiscard = f, 0, false
	if first {
		s.authOffset = info.Size()
	}
	return nil
}

// Drain a renamed log before switching to its replacement. On first use
// start at EOF to avoid alerting on historical logins.
func (s *securityScanner) scanAuthFile(budget int64) (int64, error) {
	if s.authFile == nil {
		return 0, s.openAuthFile(true)
	}
	var used int64
	var incomplete error
	for used < budget {
		info, err := s.authFile.Stat()
		if err != nil {
			return used, err
		}
		if info.Size() < s.authOffset { // copytruncate
			s.authOffset, s.authDiscard = 0, false
		}
		start := s.authOffset
		limited := &io.LimitedReader{R: io.NewSectionReader(s.authFile, start, budget-used), N: budget - used}
		_, err = readSecurityRecords(limited, func(line []byte) error {
			if !s.authDiscard {
				s.tracker.HostLine(line)
			}
			s.authDiscard = false
			s.authOffset += int64(len(line) + 1)
			return nil
		})
		read := budget - used - limited.N
		used += read
		if limited.N == 0 {
			if s.authOffset == start && read == securityMaxBytes {
				// This record cannot fit in a single scan. Never parse its tail.
				s.authOffset += read
				s.authDiscard = true
			}
			return used, errSecurityIncomplete
		}
		if err != nil {
			if !errors.Is(err, errSecurityIncomplete) {
				return used, err
			}
			// Retry an unfinished line on the current file, but do not let an
			// unterminated last line in a rotated file block all future logins.
			incomplete = err
		}
		pathInfo, err := os.Stat(s.authLog)
		if err != nil {
			return used, err
		}
		if os.SameFile(info, pathInfo) {
			return used, incomplete
		}
		if err := s.openAuthFile(false); err != nil {
			return used, err
		}
	}
	return used, errSecurityIncomplete
}

// scanContainer consumes only complete, timestamped records. Docker returns all
// records at the inclusive since timestamp, so ties are skipped by position.
func (s *securityScanner) scanContainer(ctx context.Context, ctr securityContainer, now time.Time, budget int64) (int64, time.Time, error) {
	cursor := s.cursors[ctr.id]
	endpoint, err := buildDockerContainerEndpoint(ctr.id, "logs", url.Values{
		"stdout": {"1"}, "stderr": {"1"}, "timestamps": {"1"},
		"since": {dockerTimestamp(cursor.timestamp)}, "until": {dockerTimestamp(now)},
	})
	if err != nil {
		return 0, time.Time{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, time.Time{}, err
	}
	resp, err := s.docker.client.Do(req)
	if err != nil {
		return 0, time.Time{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, time.Time{}, fmt.Errorf("logs request failed: %s", resp.Status)
	}
	limited := &io.LimitedReader{R: resp.Body, N: budget}
	raw := bufio.NewReaderSize(limited, securityLineBuffer)
	var input io.Reader = raw
	if detectDockerMultiplexedStream(raw) {
		input = &dockerFrameReader{r: raw}
	}
	skip := cursor.seen
	var missing, malformed bool
	partial, err := readSecurityRecords(input, func(line []byte) error {
		stamp, msg, ok := bytes.Cut(line, []byte{' '})
		at, err := time.Parse(time.RFC3339Nano, string(stamp))
		if !ok || err != nil || at.Before(cursor.timestamp) {
			// Do not rewind the cursor or let a bad record hide later findings.
			malformed = true
			return nil
		}
		if at.Equal(cursor.timestamp) && skip > 0 {
			skip--
			return nil
		}
		if skip > 0 {
			// The old cursor rotated out. Consume the available newer records
			// now, before they can rotate out as well.
			missing = true
			skip = 0
		}
		s.tracker.ContainerLine(msg, ctr.name)
		if at.Equal(cursor.timestamp) {
			cursor.seen++
		} else {
			cursor.timestamp = at
			cursor.seen = 1
		}
		s.cursors[ctr.id] = cursor
		return nil
	})
	used := budget - limited.N
	if skip > 0 && err == nil && limited.N > 0 && !malformed {
		// Clean EOF with fewer records than before at the cursor timestamp.
		s.cursors[ctr.id] = securityLogCursor{timestamp: cursor.timestamp.Add(time.Nanosecond)}
		missing = true
	}
	if missing {
		s.recordContainerGap(ctr, now, "cursor_missing")
	}
	if limited.N == 0 {
		// The unfinished record may be newer than the last committed one.
		stamp, _, _ := bytes.Cut(partial, []byte{' '})
		blocked, parseErr := time.Parse(time.RFC3339Nano, string(stamp))
		if (parseErr != nil || blocked.Before(cursor.timestamp)) && cursor.seen > 0 {
			blocked = cursor.timestamp
		}
		return used, blocked, errSecurityIncomplete
	}
	if err == nil && (missing || malformed) {
		err = errSecurityIncomplete
	}
	return used, time.Time{}, err
}

// The journal's opaque cursor resumes after the exact last complete record.
func (s *securityScanner) scanJournal(ctx context.Context, now time.Time, budget int64) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	cursor := s.cursors[""]
	args := []string{"--system", "--quiet", "--no-pager", "--output=json"}
	if cursor.journal != "" {
		args = append(args, "--after-cursor="+cursor.journal)
	} else {
		args = append(args, "--since=@"+unixTimestamp(now.Add(-security.Window)))
	}
	args = append(args, "--until=@"+unixTimestamp(now), "--identifier=sshd", "--identifier=sshd-session", "--identifier=sshd-auth", "--identifier=dropbear", "--identifier=sudo", "--identifier=su")
	cmd := exec.CommandContext(ctx, "journalctl", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return 0, err
	}
	stopClose := context.AfterFunc(ctx, func() { _ = stdout.Close() })
	defer stopClose()
	if err = cmd.Start(); err != nil {
		return 0, err
	}
	limited := &io.LimitedReader{R: stdout, N: budget}
	var omitted bool
	_, readErr := readSecurityRecords(limited, func(line []byte) error {
		var entry struct {
			Cursor  string          `json:"__CURSOR"`
			Message json.RawMessage `json:"MESSAGE"`
		}
		if err := json.Unmarshal(line, &entry); err != nil || entry.Cursor == "" {
			return fmt.Errorf("%w: malformed journal record", errSecurityIncomplete)
		}
		var message string
		if len(entry.Message) == 0 || bytes.Equal(entry.Message, []byte("null")) {
			// journalctl may omit an oversized field. Keep the opaque cursor
			// and continue scanning the subsequent entries.
			omitted = true
		} else if err := json.Unmarshal(entry.Message, &message); err != nil {
			var binaryMessage []byte
			if err := json.Unmarshal(entry.Message, &binaryMessage); err != nil {
				omitted = true
			} else {
				message = string(binaryMessage)
			}
		}
		s.tracker.HostLine([]byte(message))
		cursor.journal = entry.Cursor
		s.cursors[""] = cursor
		return nil
	})
	used := budget - limited.N
	if limited.N == 0 {
		readErr = errSecurityIncomplete
	}
	if readErr != nil {
		_ = cmd.Process.Kill()
	}
	waitErr := cmd.Wait()
	if readErr != nil {
		return used, readErr
	}
	if waitErr != nil {
		return used, fmt.Errorf("journalctl: %w", waitErr)
	}
	if omitted {
		return used, errSecurityIncomplete
	}
	return used, nil
}

// readSecurityRecords never commits a partial record, including at a byte limit.
// The returned fragment can identify the timestamp of a blocked Docker record.
func readSecurityRecords(input io.Reader, fn func([]byte) error) ([]byte, error) {
	r := bufio.NewReaderSize(input, securityLineBuffer)
	var record []byte
	for {
		part, err := r.ReadSlice('\n')
		record = append(record, part...)
		if len(record) > securityMaxBytes {
			return record, errSecurityIncomplete
		}
		if err == nil {
			if err := fn(bytes.TrimSuffix(record, []byte{'\n'})); err != nil {
				return nil, err
			}
			record = record[:0]
			continue
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if errors.Is(err, io.EOF) && len(record) == 0 {
			return nil, nil
		}
		if errors.Is(err, io.EOF) {
			return record, errSecurityIncomplete
		}
		return record, err
	}
}

// The Engine API expects Unix seconds with a nine-digit fractional part.
// RFC3339 timestamps work in the Docker CLI because the CLI converts them.
func dockerTimestamp(t time.Time) string {
	return fmt.Sprintf("%d.%09d", t.Unix(), t.Nanosecond())
}

// unixTimestamp formats t with microseconds for journalctl.
func unixTimestamp(t time.Time) string {
	return fmt.Sprintf("%d.%06d", t.Unix(), t.Nanosecond()/1000)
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
			return 0, err
		}
		d.remaining = binary.BigEndian.Uint32(header[4:])
		if (header[0] != 1 && header[0] != 2) || header[1] != 0 || header[2] != 0 || header[3] != 0 || d.remaining > maxLogFrameSize {
			return 0, errSecurityIncomplete
		}
	}
	n, err := d.r.Read(p[:min(len(p), int(d.remaining))])
	d.remaining -= uint32(n)
	if errors.Is(err, io.EOF) && d.remaining != 0 {
		err = io.ErrUnexpectedEOF
	}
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
		if ctr == nil || ctr.State != "running" || len(ctr.Names) == 0 || len(ctr.Names[0]) < 2 {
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
