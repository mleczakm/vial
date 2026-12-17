//go:build testing

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsUpdateCmd(t *testing.T) {
	rootCmd := getBaseApp().RootCmd

	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"update", []string{"update"}, true},
		{"update with flag", []string{"update", "--china-mirrors"}, true},
		{"update with global flag first", []string{"--dir", "/tmp/x", "update"}, true},
		{"update help", []string{"update", "--help"}, true},
		{"serve", []string{"serve"}, false},
		{"health", []string{"health", "--url", "http://localhost"}, false},
		{"no args", []string{}, false},
		{"unknown", []string{"nope"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isUpdateCmd(rootCmd, tt.args))
		})
	}
}

func TestHealthURLFromArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantURL string
		wantOK  bool
	}{
		{"no args uses the default", nil, defaultHealthURL, true},
		{"url flag", []string{"--url", "http://localhost:9000"}, "http://localhost:9000", true},
		{"url flag with equals", []string{"--url=http://localhost:9000"}, "http://localhost:9000", true},
		{"url flag without value", []string{"--url"}, "", false},
		{"help is left to cobra", []string{"--help"}, "", false},
		{"unknown flag is left to cobra", []string{"--url", "http://x", "--nope"}, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, ok := healthURLFromArgs(tt.args)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.wantURL, url)
		})
	}
}

func TestCheckHealth(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(status)
	}))
	defer srv.Close()

	require.NoError(t, checkHealth(srv.URL))
	assert.NoError(t, checkHealth(srv.URL+"/"), "trailing slash must not break the path")

	status = http.StatusServiceUnavailable
	assert.Error(t, checkHealth(srv.URL))

	srv.Close()
	assert.Error(t, checkHealth(srv.URL), "unreachable hub is unhealthy")
}
