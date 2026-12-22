//go:build testing

package agent

import (
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/henrygd/beszel/internal/common"
	"github.com/henrygd/beszel/internal/entities/container"
	securityEntity "github.com/henrygd/beszel/internal/entities/security"
	"github.com/henrygd/beszel/internal/entities/system"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testContainerA = "aaaaaaaaaaaaaaaaaaaaaaaa"
	testContainerB = "bbbbbbbbbbbbbbbbbbbbbbbb"
)

// frame wraps s in Docker's multiplexed stream header.
func frame(s string) []byte {
	header := []byte{1, 0, 0, 0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(header[4:], uint32(len(s)))
	return append(header, s...)
}

type fakeLogs struct {
	mu      sync.Mutex
	queries map[string][]url.Values
	respond func(id string, w http.ResponseWriter)
}

func (f *fakeLogs) scanner(t *testing.T) *securityScanner {
	t.Helper()
	f.queries = make(map[string][]url.Values)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.Split(r.URL.Path, "/")[2]
		f.mu.Lock()
		f.queries[id] = append(f.queries[id], r.URL.Query())
		f.mu.Unlock()
		f.respond(id, w)
	}))
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	require.NoError(t, err)
	return &securityScanner{docker: &dockerManager{client: &http.Client{
		Timeout:   2 * time.Second,
		Transport: &http.Transport{Proxy: func(*http.Request) (*url.URL, error) { return target, nil }},
	}}}
}

const scanLine = `203.0.113.5 - - [x] "GET /.env HTTP/1.1" 404 1 "-" "-"` + "\n"
const testStamp = "2026-01-01T00:00:00.123456789Z "

var testScanTime = time.Date(2026, 1, 1, 0, 1, 0, 123, time.UTC)

func TestSecurityScanContainers(t *testing.T) {
	logs := &fakeLogs{respond: func(id string, w http.ResponseWriter) {
		if id == testContainerB { // a TTY container has no frame headers
			fmt.Fprint(w, testStamp+"hello\n"+testStamp+"mining on stratum+tcp://pool.example:1\n")
			return
		}
		w.Write(frame(strings.Repeat(testStamp+scanLine, 9)))
		// one line split over two frames
		line := testStamp + scanLine
		w.Write(frame(line[:20]))
		w.Write(frame(line[20:]))
	}}
	scanner := logs.scanner(t)
	now := testScanTime
	report := scanner.scan(now, []securityContainer{{testContainerA, "web"}, {testContainerB, "app"}}, 0)

	require.Len(t, report.Findings, 2)
	assert.Equal(t, securityEntity.Finding{Rule: securityEntity.RuleMiner, Source: "app", Critical: true, Count: 1}, report.Findings[0])
	assert.Equal(t, securityEntity.Finding{Rule: securityEntity.RuleWebScan, Source: "web", Count: 10, IPs: []string{"203.0.113.5"}}, report.Findings[1])

	// The next scan resumes at the last record timestamp.
	scanner.scan(now.Add(time.Minute), []securityContainer{{testContainerA, "web"}}, 0)
	queries := logs.queries[testContainerA]
	require.Len(t, queries, 2)
	assert.Equal(t, "1767225600.123456789", queries[1].Get("since"))
	assert.Equal(t, fmt.Sprintf("%d.%09d", now.Unix(), now.Nanosecond()), queries[0].Get("until"))
	assert.Equal(t, "1", queries[1].Get("timestamps"))
	assert.Empty(t, queries[1].Get("tail"))
}

func TestSecurityScanRetriesFailedSource(t *testing.T) {
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) { w.WriteHeader(http.StatusInternalServerError) }}
	scanner := logs.scanner(t)
	now := testScanTime
	containers := []securityContainer{{testContainerA, "web"}}
	scanner.scan(now, containers, 0)
	logs.respond = func(_ string, w http.ResponseWriter) {}
	scanner.scan(now.Add(time.Minute), containers, 0)

	queries := logs.queries[testContainerA]
	require.Len(t, queries, 2)
	assert.Equal(t, queries[0].Get("since"), queries[1].Get("since"), "the failed period must be read again")
}

func TestSecurityContainerResumesAfterTruncatedStream(t *testing.T) {
	calls := 0
	line := testStamp + "mining on stratum+tcp://pool.example:1\n"
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) {
		calls++
		if calls == 1 {
			// A complete record followed by an incomplete Docker frame.
			w.Write(frame(line))
			w.Write(frame(line)[:12])
			return
		}
		w.Write(frame(line + line))
	}}
	scanner := logs.scanner(t)
	now := testScanTime
	containers := []securityContainer{{testContainerA, "app"}}
	first := scanner.scan(now, containers, 0)
	require.True(t, first.Incomplete)
	assert.Equal(t, "unavailable", first.HostLogStatus)
	assert.Equal(t, []string{"app"}, first.UnavailableSources)
	require.Len(t, first.Findings, 1)
	assert.EqualValues(t, 1, first.Findings[0].Count)
	second := scanner.scan(now.Add(time.Minute), containers, 0)
	assert.False(t, second.Incomplete)
	require.Len(t, second.Findings, 1)
	assert.EqualValues(t, 2, second.Findings[0].Count, "the first record must not be counted twice")
}

func TestSecurityContainerRecoversMissingCursor(t *testing.T) {
	calls := 0
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) {
		calls++
		if calls == 1 {
			fmt.Fprint(w, testStamp+"ordinary line\n")
			return
		}
		fmt.Fprint(w, "2026-01-01T00:00:01Z mining on stratum+tcp://pool.example:1\n")
	}}
	scanner := logs.scanner(t)
	now := testScanTime
	containers := []securityContainer{{testContainerA, "app"}}
	assert.False(t, scanner.scan(now, containers, 0).Incomplete)
	report := scanner.scan(now.Add(time.Minute), containers, 0)
	assert.True(t, report.Incomplete)
	require.Len(t, report.RecentGaps, 1)
	assert.Equal(t, "cursor_missing", report.RecentGaps[0].Reason)
	require.Len(t, report.Findings, 1, "available records must be processed during recovery")
	report = scanner.scan(now.Add(2*time.Minute), containers, 0)
	assert.False(t, report.Incomplete)
	require.Len(t, report.Findings, 1)
	assert.Equal(t, securityEntity.RuleMiner, report.Findings[0].Rule)
	assert.Len(t, report.RecentGaps, 1, "the warning survives recovery")
	resumeSince := logs.queries[testContainerA][2].Get("since")
	assert.Equal(t, "1767225601.000000000", resumeSince)
	assert.EqualValues(t, 1, report.Findings[0].Count)
	report = scanner.scan(now.Add(securityGapRetention+2*time.Minute), containers, 0)
	assert.Empty(t, report.RecentGaps, "gap warnings expire after their retention period")
}

func TestSecurityContainerCursorSurvivesUnavailableList(t *testing.T) {
	line := testStamp + "mining on stratum+tcp://pool.example:1\n"
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) { fmt.Fprint(w, line) }}
	scanner := logs.scanner(t)
	now := testScanTime
	containers := []securityContainer{{testContainerA, "app"}}
	first := scanner.scan(now, containers, 0)
	require.Len(t, first.Findings, 1)
	scanner.scanSources(now.Add(time.Minute), nil, 0, false)
	assert.EqualValues(t, 1, scanner.cursors[testContainerA].seen)
	last := scanner.scan(now.Add(2*time.Minute), containers, 0)
	require.Len(t, last.Findings, 1)
	assert.EqualValues(t, 1, last.Findings[0].Count)
}

func TestSecurityContainerRecoversStalledTimestamp(t *testing.T) {
	calls := 0
	line := testStamp + strings.Repeat("x", 256) + "\n"
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) {
		calls++
		if calls <= 4 {
			fmt.Fprint(w, strings.Repeat(line, securityMaxBytes/len(line)+2))
			return
		}
		fmt.Fprint(w, "2026-01-01T00:00:01Z mining on stratum+tcp://pool.example:1\n")
	}}
	scanner := logs.scanner(t)
	now := testScanTime
	containers := []securityContainer{{testContainerA, "app"}}
	for i := 0; i < 4; i++ {
		report := scanner.scan(now.Add(time.Duration(i)*time.Minute), containers, 0)
		assert.True(t, report.Incomplete)
		if i == 3 {
			require.Len(t, report.RecentGaps, 1)
			assert.Equal(t, "cursor_stalled", report.RecentGaps[0].Reason)
		}
	}
	report := scanner.scan(now.Add(4*time.Minute), containers, 0)
	assert.False(t, report.Incomplete)
	require.Len(t, report.Findings, 1)
	assert.Equal(t, securityEntity.RuleMiner, report.Findings[0].Rule)
}

func TestSecurityJournalFailureKeepsCursor(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "journalctl")
	entry := `{"__CURSOR":"first","MESSAGE":"Failed password for root from 203.0.113.5 port 22 ssh2"}`
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\necho '"+entry+"'\nexit 1\n"), 0o755))
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	scanner := &securityScanner{journal: true}
	now := time.Now()
	assert.True(t, scanner.scan(now, nil, 0).Incomplete)
	assert.Equal(t, "first", scanner.cursors[""].journal)
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nprintf '%s' \"$*\" > '"+filepath.Join(dir, "args")+"'\n"), 0o755))
	assert.False(t, scanner.scan(now.Add(time.Minute), nil, 0).Incomplete)
	args, err := os.ReadFile(filepath.Join(dir, "args"))
	require.NoError(t, err)
	assert.Contains(t, string(args), "--after-cursor=first")
}

func TestSecurityJournalLimitStopsProducer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "journalctl")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nwhile :; do echo '{\"__CURSOR\":\"one\",\"MESSAGE\":\"ordinary line\"}'; done\n"), 0o755))
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	scanner := &securityScanner{journal: true}
	started := time.Now()
	report := scanner.scan(started, nil, 0)
	assert.True(t, report.Incomplete)
	assert.Less(t, time.Since(started), 2*time.Second)
}

func TestSecurityJournalTimeoutStopsRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "journalctl"), []byte("#!/bin/sh\nexec sleep 5\n"), 0o755))
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	scanner := &securityScanner{journal: true}
	started := time.Now()
	report := scanner.scan(started, nil, 0)
	assert.True(t, report.Incomplete)
	assert.Equal(t, "incomplete", report.HostLogStatus)
	assert.Less(t, time.Since(started), 2*time.Second)
}

func TestSecurityAuthLogRotation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.log")
	require.NoError(t, os.WriteFile(path, []byte("old content\n"), 0o600))
	scanner := &securityScanner{authLog: path}
	t.Cleanup(func() {
		if scanner.authFile != nil {
			scanner.authFile.Close()
		}
	})
	now := time.Now()
	assert.False(t, scanner.scan(now, nil, 0).Incomplete)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = f.WriteString(strings.Repeat("Failed password for root from 203.0.113.5 port 22 ssh2\n", 3))
	require.NoError(t, err)
	require.NoError(t, f.Close())
	assert.False(t, scanner.scan(now.Add(time.Minute), nil, 0).Incomplete)
	f, err = os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = f.WriteString("Failed password for root from 203.0.113.5 port 22 ssh2\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())
	require.NoError(t, os.Rename(path, path+".1"))
	require.NoError(t, os.WriteFile(path, []byte("Failed password for root from 203.0.113.5 port 22 ssh2\n"+"Accepted password for root from 203.0.113.5 port 22 ssh2\n"), 0o600))
	report := scanner.scan(now.Add(2*time.Minute), nil, 0)
	assert.False(t, report.Incomplete)
	require.Len(t, report.Findings, 1)
	assert.Equal(t, securityEntity.RuleSSHLoginAfterFailures, report.Findings[0].Rule)
}

func TestSecurityAuthLogPartialLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.log")
	require.NoError(t, os.WriteFile(path, nil, 0o600))
	scanner := &securityScanner{authLog: path}
	t.Cleanup(func() {
		if scanner.authFile != nil {
			scanner.authFile.Close()
		}
	})
	now := time.Now()
	scanner.scan(now, nil, 0)
	require.NoError(t, os.WriteFile(path, []byte("Failed password for root"), 0o600))
	assert.True(t, scanner.scan(now.Add(time.Minute), nil, 0).Incomplete)
	assert.Zero(t, scanner.authOffset)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = f.WriteString(" from 203.0.113.5 port 22 ssh2\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())
	assert.False(t, scanner.scan(now.Add(2*time.Minute), nil, 0).Incomplete)
	assert.Positive(t, scanner.authOffset)
}

func TestSecurityAuthLogCopytruncate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.log")
	require.NoError(t, os.WriteFile(path, []byte(strings.Repeat("older log line\n", 100)), 0o600))
	scanner := &securityScanner{authLog: path}
	t.Cleanup(func() {
		if scanner.authFile != nil {
			scanner.authFile.Close()
		}
	})
	now := time.Now()
	assert.False(t, scanner.scan(now, nil, 0).Incomplete)
	require.NoError(t, os.WriteFile(path, []byte("mining is ignored in host logs\n"), 0o600))
	assert.False(t, scanner.scan(now.Add(time.Minute), nil, 0).Incomplete)
	assert.EqualValues(t, len("mining is ignored in host logs\n"), scanner.authOffset)
}

func TestSecurityScanReadsBoundedData(t *testing.T) {
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) {
		chunk := frame(strings.Repeat("x", 64*1024))
		for range 1000 { // 64 MB
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}}
	scanner := logs.scanner(t)
	started := time.Now()
	report := scanner.scan(started, []securityContainer{{testContainerA, "web"}}, 0)
	assert.Empty(t, report.Findings)
	assert.Less(t, time.Since(started), 2*time.Second)
}

func TestSecurityScanRotatesSourcesAfterBudget(t *testing.T) {
	line := testStamp + strings.Repeat("x", 256) + "\n"
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) {
		fmt.Fprint(w, strings.Repeat(line, securityMaxBytes/len(line)+2))
	}}
	scanner := logs.scanner(t)
	var containers []securityContainer
	for i := 1; i <= 6; i++ {
		containers = append(containers, securityContainer{id: fmt.Sprintf("%024x", i), name: fmt.Sprint(i)})
	}
	fifth, sixth := containers[4].id, containers[5].id
	now := testScanTime
	assert.True(t, scanner.scan(now, containers, 0).Incomplete)
	assert.Len(t, logs.queries, 4, "the shared budget allows four full sources")
	assert.True(t, scanner.scan(now.Add(time.Minute), containers, 0).Incomplete)
	assert.NotEmpty(t, logs.queries[fifth], "skipped sources run first next time")
	assert.NotEmpty(t, logs.queries[sixth])
}

func TestSecurityScanPrioritizesProxyWithoutStarvation(t *testing.T) {
	order := make(chan string, 4)
	logs := &fakeLogs{respond: func(id string, _ http.ResponseWriter) { order <- id }}
	scanner := logs.scanner(t)
	now := time.Now()
	containers := []securityContainer{{testContainerA, "app"}, {testContainerB, "caddy"}}
	assert.False(t, scanner.scan(now, containers, 0).Incomplete)
	assert.Equal(t, []string{testContainerB, testContainerA}, []string{<-order, <-order})
	scanner.lastAttempt[testContainerA] = now.Add(-time.Minute)
	scanner.scan(now.Add(time.Minute), containers, 0)
	assert.Equal(t, []string{testContainerA, testContainerB}, []string{<-order, <-order})
}

func TestSecurityScanJournal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\necho \"$@\" > " + dir + "/args\n" +
		"for i in 1 2 3 4 5; do echo '{\"__CURSOR\":\"'\"$i\"'\",\"MESSAGE\":\"Failed password for root from 203.0.113.5 port 22 ssh2\"}'; done\n" +
		"echo '{\"__CURSOR\":\"6\",\"MESSAGE\":\"Accepted password for root from 203.0.113.5 port 22 ssh2\"}'\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "journalctl"), []byte(script), 0o755))
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	scanner := &securityScanner{journal: true}
	report := scanner.scan(time.Now(), nil, 0)
	require.Len(t, report.Findings, 1)
	assert.Equal(t, securityEntity.RuleSSHLoginAfterFailures, report.Findings[0].Rule)

	args, err := os.ReadFile(filepath.Join(dir, "args"))
	require.NoError(t, err)
	assert.Contains(t, string(args), "--identifier=sshd ")
	assert.Contains(t, string(args), "--output=json")
	assert.NotContains(t, string(args), "--lines=")
}

func TestSecurityScannerGet(t *testing.T) {
	scanner := &securityScanner{}
	now := time.Now()
	assert.Nil(t, scanner.get(now, nil, 0, "unavailable"), "nothing is known before the first scan finishes")
	require.Eventually(t, func() bool { return scanner.get(now, nil, 0, "unavailable") != nil }, time.Second, time.Millisecond)
	assert.Empty(t, scanner.get(now, nil, 0, "unavailable").Findings)
	assert.True(t, scanner.get(now, nil, 0, "unavailable").Incomplete)
	assert.Equal(t, "unavailable", scanner.get(now, nil, 0, "unavailable").DockerStatus)
	assert.Equal(t, now, scanner.scannedAt, "polling again within the interval must not scan again")
}

func TestSecurityScanOnlyWhenRequested(t *testing.T) {
	agent := &Agent{
		cache:              NewSystemDataCache(),
		fsStats:            map[string]*system.FsStats{},
		diskPrev:           map[uint16]map[string]prevDisk{},
		diskBaseline:       map[string]prevDisk{},
		netIoStats:         map[uint16]system.NetIoStats{},
		storagePoolManager: newStoragePoolManager(),
		sensorConfig:       &SensorConfig{},
		securityScanner:    &securityScanner{},
	}
	agent.gatherStats(common.DataRequestOptions{CacheTimeMs: defaultDataCacheTimeMs})
	agent.gatherStats(common.DataRequestOptions{CacheTimeMs: 1000, SecurityScan: true})
	assert.True(t, agent.securityScanner.scannedAt.IsZero())

	options := common.DataRequestOptions{CacheTimeMs: defaultDataCacheTimeMs, SecurityScan: true}
	require.Eventually(t, func() bool {
		return agent.gatherStats(options).Security != nil
	}, time.Second, time.Millisecond, "a cache hit must still start the requested scan")
	options.SecurityScan = false
	assert.Nil(t, agent.gatherStats(options).Security, "a report must never leak through the metrics cache")
}

func TestSkipSecurityScan(t *testing.T) {
	t.Setenv("VIAL_AGENT_SKIP_SECURITY_SCAN", "true")
	assert.Nil(t, newSecurityScanner(&Agent{}))
}

func TestRunningContainers(t *testing.T) {
	var none *dockerManager
	assert.Empty(t, none.runningContainers())

	dm := &dockerManager{excludeContainers: []string{"secret-*"}, apiContainerList: []*container.ApiInfo{
		{Id: "1", Names: []string{"/web"}, State: "running"},
		{Id: "2", Names: []string{"/web-x7"}, State: "running", DisplayName: "nice"},
		{Id: "3", Names: []string{"/stopped"}, State: "exited"},
		{Id: "4", Names: []string{"/secret-app"}, State: "running"},
		{Id: "5", State: "running"},
	}}
	assert.Equal(t, []securityContainer{{"1", "web"}, {"2", "nice"}}, dm.runningContainers())
}

func TestSecurityRecordsRejectPartialLine(t *testing.T) {
	var got []string
	_, err := readSecurityRecords(strings.NewReader("complete\nincomplete"), func(line []byte) error {
		got = append(got, string(line))
		return nil
	})
	require.ErrorIs(t, err, errSecurityIncomplete)
	assert.Equal(t, []string{"complete"}, got)
}

func TestSecurityContainerSkipsOnlyOversizedRecord(t *testing.T) {
	calls := 0
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) {
		calls++
		if calls <= securityMaxCursorStalls+1 {
			fmt.Fprint(w, testStamp+"ordinary line\n2026-01-01T00:00:02.000000001Z "+strings.Repeat("x", securityMaxBytes))
			return
		}
		fmt.Fprint(w, "2026-01-01T00:00:03Z mining on stratum+tcp://pool.example:1\n")
	}}
	scanner := logs.scanner(t)
	now := testScanTime
	containers := []securityContainer{{testContainerA, "app"}}
	for range securityMaxCursorStalls + 1 {
		require.True(t, scanner.scan(now, containers, 0).Incomplete)
		now = now.Add(time.Minute)
	}
	report := scanner.scan(now, containers, 0)
	require.False(t, report.Incomplete)
	require.Len(t, report.Findings, 1)
	require.Len(t, report.RecentGaps, 1)
	assert.Equal(t, "1767225602.000000002", logs.queries[testContainerA][securityMaxCursorStalls+1].Get("since"))
}

func TestSecurityAuthLogResumesAfterOversizedOrRotatedPartialLine(t *testing.T) {
	const failure = "Failed password for root from 203.0.113.5 port 22 ssh2\n"
	const login = "Accepted password for root from 203.0.113.5 port 22 ssh2\n"
	for _, rotate := range []bool{false, true} {
		t.Run(fmt.Sprintf("rotate=%t", rotate), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "auth.log")
			require.NoError(t, os.WriteFile(path, nil, 0o600))
			scanner := &securityScanner{authLog: path}
			now := time.Now()
			require.False(t, scanner.scan(now, nil, 0).Incomplete)
			t.Cleanup(func() { scanner.authFile.Close() })
			records := strings.Repeat(failure, 5) + login
			if rotate {
				require.NoError(t, os.WriteFile(path, []byte("partial"), 0o600))
				require.NoError(t, os.Rename(path, path+".1"))
			} else {
				records = strings.Repeat("x", securityMaxBytes) + failure + records
			}
			require.NoError(t, os.WriteFile(path, []byte(records), 0o600))
			report := scanner.scan(now.Add(time.Minute), nil, 0)
			require.True(t, report.Incomplete)
			if !rotate {
				report = scanner.scan(now.Add(2*time.Minute), nil, 0)
				require.False(t, report.Incomplete)
			}
			require.Len(t, report.Findings, 1)
			assert.Equal(t, securityEntity.RuleSSHLoginAfterFailures, report.Findings[0].Rule)
		})
	}
}

func TestSecurityMissingCursorAtEOF(t *testing.T) {
	calls := 0
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) {
		calls++
		if calls == 1 {
			fmt.Fprint(w, testStamp+"ordinary line\n")
		}
	}}
	scanner := logs.scanner(t)
	containers := []securityContainer{{testContainerA, "web"}}
	require.False(t, scanner.scan(testScanTime, containers, 0).Incomplete)
	require.True(t, scanner.scan(testScanTime.Add(time.Minute), containers, 0).Incomplete)
	require.False(t, scanner.scan(testScanTime.Add(2*time.Minute), containers, 0).Incomplete)
	assert.Equal(t, "1767225600.123456790", logs.queries[testContainerA][2].Get("since"))
}

func TestSecurityMalformedRecordDoesNotBlockLaterFindings(t *testing.T) {
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) {
		fmt.Fprint(w, "no timestamp\n"+testStamp+"mining on stratum+tcp://pool.example:1\n")
	}}
	scanner := logs.scanner(t)
	report := scanner.scan(testScanTime, []securityContainer{{testContainerA, "web"}}, 0)
	require.True(t, report.Incomplete)
	require.Len(t, report.Findings, 1)
}

func TestSecurityScanRotatesPartiallyBudgetedSource(t *testing.T) {
	order := make(chan string, 8)
	logs := &fakeLogs{respond: func(id string, w http.ResponseWriter) {
		order <- id
		fmt.Fprint(w, testStamp+strings.Repeat("x", securityMaxBytes))
	}}
	scanner := logs.scanner(t)
	scanner.authLog = filepath.Join(t.TempDir(), "auth.log")
	require.NoError(t, os.WriteFile(scanner.authLog, nil, 0o600))
	scanner.scan(testScanTime, nil, 0)
	t.Cleanup(func() { scanner.authFile.Close() })
	require.NoError(t, os.WriteFile(scanner.authLog, []byte("line\n"), 0o600))
	var containers []securityContainer
	for i := 1; i <= 4; i++ {
		containers = append(containers, securityContainer{id: fmt.Sprintf("%024x", i), name: fmt.Sprint(i)})
	}
	last := containers[3].id
	require.True(t, scanner.scan(testScanTime.Add(time.Minute), containers, 0).Incomplete)
	require.Len(t, order, 4)
	for range 4 {
		<-order
	}
	require.True(t, scanner.scan(testScanTime.Add(2*time.Minute), containers, 0).Incomplete)
	assert.Equal(t, last, <-order)
}
