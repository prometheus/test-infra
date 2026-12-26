// Copyright 2026 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testConfig = `prefixes:
- prefix: /test
  commands:
  - name: run
    event_type: test_run
`

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadConfigAndSecrets(t *testing.T) {
	dir := t.TempDir()
	cfg := writeFile(t, dir, "config.yml", testConfig)
	secret := writeFile(t, dir, "whsecret", "s3cret")
	missing := filepath.Join(dir, "does-not-exist")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	for _, tcase := range []struct {
		name      string
		cfgFile   string
		secret    string
		token     string
		expectErr string
	}{
		{name: "missing config", cfgFile: missing, secret: secret, token: "t", expectErr: "failed to read config file"},
		{name: "missing webhook secret", cfgFile: cfg, secret: missing, token: "t", expectErr: "no such file"},
		{name: "missing token", cfgFile: cfg, secret: secret, token: "", expectErr: "GITHUB_TOKEN"},
		{name: "all present", cfgFile: cfg, secret: secret, token: "t"},
	} {
		t.Run(tcase.name, func(t *testing.T) {
			t.Setenv("GITHUB_TOKEN", tcase.token)
			d := newDispatcher(logger, tcase.cfgFile, tcase.secret)

			c, whSecret, token, err := d.readConfigAndSecrets()
			if tcase.expectErr != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !strings.Contains(err.Error(), tcase.expectErr) {
					t.Fatalf("expected error containing %q, got %q", tcase.expectErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c == nil || string(whSecret) != "s3cret" || token != "t" {
				t.Fatalf("unexpected result: cfg=%v secret=%q token=%q", c, whSecret, token)
			}
		})
	}
}

func TestHandleIssue_BadConfigOrSecrets(t *testing.T) {
	dir := t.TempDir()
	cfg := writeFile(t, dir, "config.yml", testConfig)
	secret := writeFile(t, dir, "whsecret", "s3cret")
	missing := filepath.Join(dir, "does-not-exist")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	for _, tcase := range []struct {
		name    string
		cfgFile string
		secret  string
		token   string
	}{
		{name: "missing config", cfgFile: missing, secret: secret, token: "t"},
		{name: "missing webhook secret", cfgFile: cfg, secret: missing, token: "t"},
		{name: "missing token", cfgFile: cfg, secret: secret},
	} {
		t.Run(tcase.name, func(t *testing.T) {
			t.Setenv("GITHUB_TOKEN", tcase.token)
			d := newDispatcher(logger, tcase.cfgFile, tcase.secret)

			srv := httptest.NewServer(http.HandlerFunc(d.HandleIssue))
			defer srv.Close()

			resp, err := http.Post(srv.URL, "application/json", strings.NewReader("{}"))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusInternalServerError {
				t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, resp.StatusCode)
			}
		})
	}
}
