//go:build testing

package agent

import (
	"bufio"
	"bytes"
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

func TestSecurityScanContainers(t *testing.T) {
	logs := &fakeLogs{respond: func(id string, w http.ResponseWriter) {
		if id == testContainerB { // a TTY container has no frame headers
			fmt.Fprint(w, "hello\r\nmining on stratum+tcp://pool.example:1\r\n")
			return
		}
		w.Write(frame(strings.Repeat(scanLine, 9)))
		// one line split over two frames
		w.Write(frame(scanLine[:20]))
		w.Write(frame(scanLine[20:]))
	}}
	scanner := logs.scanner(t)
	now := time.Now()
	report := scanner.scan(now, []securityContainer{{testContainerA, "web"}, {testContainerB, "app"}}, 0)

	require.Len(t, report.Findings, 2)
	assert.Equal(t, securityEntity.Finding{Rule: securityEntity.RuleMiner, Source: "app", Critical: true, Count: 1}, report.Findings[0])
	assert.Equal(t, securityEntity.Finding{Rule: securityEntity.RuleWebScan, Source: "web", Count: 10, IPs: []string{"203.0.113.5"}}, report.Findings[1])

	// The next scan resumes exactly where this one ended, and always limits the number of lines
	scanner.scan(now.Add(time.Minute), []securityContainer{{testContainerA, "web"}}, 0)
	queries := logs.queries[testContainerA]
	require.Len(t, queries, 2)
	assert.Equal(t, queries[0].Get("until"), queries[1].Get("since"))
	assert.Equal(t, "2000", queries[1].Get("tail"))
}

func TestSecurityScanRetriesFailedSource(t *testing.T) {
	logs := &fakeLogs{respond: func(_ string, w http.ResponseWriter) { w.WriteHeader(http.StatusInternalServerError) }}
	scanner := logs.scanner(t)
	now := time.Now()
	containers := []securityContainer{{testContainerA, "web"}}
	scanner.scan(now, containers, 0)
	logs.respond = func(_ string, w http.ResponseWriter) {}
	scanner.scan(now.Add(time.Minute), containers, 0)

	queries := logs.queries[testContainerA]
	require.Len(t, queries, 2)
	assert.Less(t, queries[1].Get("since"), queries[0].Get("until"), "the failed period must be read again")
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

func TestSecurityScanJournal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\necho \"$@\" > " + dir + "/args\n" +
		"for i in 1 2 3 4 5; do echo 'Failed password for root from 203.0.113.5 port 22 ssh2'; done\n" +
		"echo 'Accepted password for root from 203.0.113.5 port 22 ssh2'\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "journalctl"), []byte(script), 0o755))
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	scanner := &securityScanner{journal: true}
	report := scanner.scan(time.Now(), nil, 0)
	require.Len(t, report.Findings, 1)
	assert.Equal(t, securityEntity.RuleSSHLoginAfterFailures, report.Findings[0].Rule)

	args, err := os.ReadFile(filepath.Join(dir, "args"))
	require.NoError(t, err)
	assert.Contains(t, string(args), "--identifier=sshd ")
	assert.Contains(t, string(args), "--lines=2000")
}

func TestSecurityScannerGet(t *testing.T) {
	scanner := &securityScanner{}
	now := time.Now()
	assert.Nil(t, scanner.get(now, nil, 0), "nothing is known before the first scan finishes")
	require.Eventually(t, func() bool { return scanner.get(now, nil, 0) != nil }, time.Second, time.Millisecond)
	assert.Empty(t, scanner.get(now, nil, 0).Findings)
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

	agent.cache = NewSystemDataCache()
	agent.gatherStats(common.DataRequestOptions{CacheTimeMs: defaultDataCacheTimeMs, SecurityScan: true})
	assert.False(t, agent.securityScanner.scannedAt.IsZero())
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

func TestForEachLine(t *testing.T) {
	var got []string
	input := "one\r\n\n" + strings.Repeat("a", 40) + "\nlast"
	require.NoError(t, forEachLine(bufio.NewReaderSize(bytes.NewBufferString(input), 16), func(line []byte) {
		got = append(got, string(line))
	}))
	assert.Equal(t, []string{"one", strings.Repeat("a", 16), "last"}, got)
}
