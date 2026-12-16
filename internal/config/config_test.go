package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
)

var envVars = []string{"GERRIT_SERVER", "GERRIT_URL", "GERRIT_PORT", "GERRIT_USER", "GERRIT_HTTP_PASSWORD", "GERRIT_TOKEN", "GERRIT_PROJECT", "GERRY_CONFIG", "NETRC"}

func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	for _, v := range envVars {
		t.Setenv(v, "")
	}
	SetPath("")
	t.Cleanup(func() { SetPath("") })
	keychain := keychainSupported
	runner := SecurityRunner
	keychainSupported = false
	t.Cleanup(func() { keychainSupported, SecurityRunner = keychain, runner })
	return dir
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	isolate(t)
	_, err := Load()
	if apperr.KindOf(err) != apperr.KindConfig || !strings.Contains(err.Error(), "gerry init") {
		t.Errorf("err = %v", err)
	}
}

func TestLoadFromEnvOnly(t *testing.T) {
	isolate(t)
	t.Setenv("GERRIT_URL", "https://review.example.org/r")
	t.Setenv("GERRIT_USER", "pat.example")
	t.Setenv("GERRIT_TOKEN", "tok")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server != "review.example.org" || cfg.BaseURL() != "https://review.example.org/r" || cfg.Port != DefaultSSHPort {
		t.Errorf("cfg = %+v", cfg)
	}
	cred := cfg.ResolveCredential()
	if cred.Source != SourceEnv || cred.Secret != "tok" || cred.String() != "env (GERRIT_TOKEN)" {
		t.Errorf("cred = %v", cred)
	}
	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}
}

func TestLoadPathOverridesAndEnv(t *testing.T) {
	dir := isolate(t)
	path := filepath.Join(dir, "alt.json")
	writeFile(t, path, `{"server":"gerrit.example.org","user":"pat.example","http_password":"file-secret","project":"demo"}`)
	t.Setenv("GERRY_CONFIG", path)
	t.Setenv("GERRIT_PORT", "2222")
	t.Setenv("GERRIT_PROJECT", "other")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 2222 || cfg.Project != "other" {
		t.Errorf("env overrides not applied: %+v", cfg)
	}
	if cred := cfg.ResolveCredential(); cred.Source != SourceFile || cred.Secret != "file-secret" || !strings.Contains(cred.String(), path) {
		t.Errorf("cred = %v", cred)
	}
	t.Setenv("GERRIT_HTTP_PASSWORD", "env-secret")
	cfg, _ = Load()
	if cred := cfg.ResolveCredential(); cred.Secret != "env-secret" {
		t.Errorf("env should win over file, got %v", cred.Source)
	}

	SetPath(filepath.Join(dir, "missing.json"))
	if _, err := Load(); err == nil {
		t.Error("SetPath ignored")
	}
}

func TestLoadBadJSON(t *testing.T) {
	dir := isolate(t)
	writeFile(t, filepath.Join(dir, ".gerry", "config.json"), "{")
	if _, err := Load(); apperr.KindOf(err) != apperr.KindConfig {
		t.Errorf("err = %v", err)
	}
}

func TestSaveDoesNotPersistEnvSecret(t *testing.T) {
	dir := isolate(t)
	t.Setenv("GERRIT_HTTP_PASSWORD", "env-secret")
	writeFile(t, filepath.Join(dir, ".gerry", "config.json"), `{"server":"gerrit.example.org","user":"pat.example"}`)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".gerry", "config.json"))
	if strings.Contains(string(data), "env-secret") {
		t.Errorf("env secret written to disk:\n%s", data)
	}
	info, _ := os.Stat(filepath.Join(dir, ".gerry", "config.json"))
	if info.Mode().Perm() != 0600 {
		t.Errorf("mode %v", info.Mode().Perm())
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		cfg Config
		ok  bool
	}{
		{Config{Server: "gerrit.example.org", User: "pat", Port: 29418}, true},
		{Config{URL: "https://review.example.org", User: "pat", Port: 29418}, true},
		{Config{URL: "ftp://review.example.org", User: "pat", Port: 29418}, false},
		{Config{Server: "", User: "pat", Port: 29418}, false},
		{Config{Server: "gerrit.example.org", User: "", Port: 29418}, false},
		{Config{Server: "gerrit.example.org", User: "pat", Port: 0}, false},
		{Config{Server: "gerrit.example.org", User: "pat", Port: 29418, HTTPPort: 70000}, false},
	}
	for i, tt := range tests {
		if err := tt.cfg.Validate(); (err == nil) != tt.ok {
			t.Errorf("%d: Validate() = %v, want ok=%v", i, err, tt.ok)
		}
	}
}

func TestBaseURLs(t *testing.T) {
	tests := []struct {
		cfg  Config
		base string
		rest string
	}{
		{Config{Server: "g.example.org", Port: 29418}, "https://g.example.org", "https://g.example.org/a/changes/"},
		{Config{Server: "g.example.org", Port: 29418, HTTPPort: 8080}, "http://g.example.org:8080", "http://g.example.org:8080/a/changes/"},
		{Config{Server: "g.example.org", Port: 29418, HTTPPort: 8443}, "https://g.example.org:8443", "https://g.example.org:8443/a/changes/"},
		{Config{Server: "g.example.org", Port: 80, HTTPPort: 80}, "http://g.example.org", "http://g.example.org/a/changes/"},
		{Config{Server: "g.example.org", Port: 9000}, "https://g.example.org:9000", "https://g.example.org:9000/a/changes/"},
		{Config{URL: "http://127.0.0.1:5555/"}, "http://127.0.0.1:5555", "http://127.0.0.1:5555/a/changes/"},
	}
	for _, tt := range tests {
		if got := tt.cfg.BaseURL(); got != tt.base {
			t.Errorf("BaseURL(%+v) = %s, want %s", tt.cfg, got, tt.base)
		}
		if got := tt.cfg.GetRESTURL("changes/"); got != tt.rest {
			t.Errorf("GetRESTURL(%+v) = %s, want %s", tt.cfg, got, tt.rest)
		}
	}
	if (&Config{URL: "::"}).Host() != "" {
		t.Error("bad URL host")
	}
}

func TestReviewabilityRules(t *testing.T) {
	cfg := &Config{}
	block, labels := cfg.ReviewabilityRules()
	if !block || labels["Code-Review"] != -1 {
		t.Errorf("defaults = %v %v", block, labels)
	}
	no := false
	cfg.Reviewability = Reviewability{BlockMergeConflict: &no, BlockingLabels: map[string]int{"Verified": -1}}
	block, labels = cfg.ReviewabilityRules()
	if block || labels["Verified"] != -1 || len(labels) != 1 {
		t.Errorf("custom = %v %v", block, labels)
	}
}

func TestKeychain(t *testing.T) {
	isolate(t)
	keychainSupported = true
	var calls [][]string
	SecurityRunner = func(args ...string) ([]byte, error) {
		calls = append(calls, args)
		if args[0] == "find-generic-password" {
			return []byte("kc-secret\n"), nil
		}
		return nil, nil
	}
	cfg := &Config{Server: "gerrit.example.org", User: "pat.example"}
	cred := cfg.ResolveCredential()
	if cred.Source != SourceKeychain || cred.Secret != "kc-secret" || strings.Contains(cred.String(), "kc-secret") {
		t.Errorf("cred = %v", cred)
	}
	if err := cfg.StoreKeychain("new"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.DeleteKeychain(); err != nil {
		t.Fatal(err)
	}
	want := []string{"find-generic-password", "add-generic-password", "delete-generic-password"}
	for i, w := range want {
		if calls[i][0] != w || !contains(calls[i], "pat.example@gerrit.example.org") {
			t.Errorf("call %d = %v", i, calls[i])
		}
	}

	SecurityRunner = func(args ...string) ([]byte, error) { return nil, errors.New("item not found") }
	if cred := cfg.ResolveCredential(); cred.Source != SourceNone {
		t.Errorf("cred = %v", cred)
	}
	if err := cfg.StoreKeychain("x"); apperr.KindOf(err) != apperr.KindConfig {
		t.Errorf("err = %v", err)
	}

	keychainSupported = false
	if _, err := cfg.KeychainSecret(); err == nil {
		t.Error("keychain used off macOS")
	}
	if err := cfg.StoreKeychain("x"); err == nil {
		t.Error("store allowed off macOS")
	}
	if err := cfg.DeleteKeychain(); err != nil {
		t.Error(err)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func TestNetrc(t *testing.T) {
	dir := isolate(t)
	path := filepath.Join(dir, "netrc")
	t.Setenv("NETRC", path)
	writeFile(t, path, `# comment
machine other.example.org login someone password other
macdef init
  cd /tmp

machine gerrit.example.org
  login pat.example
  password netrc-secret
  account ignored
default login anon password fallback
`)
	cfg := &Config{Server: "gerrit.example.org", User: "pat.example"}
	cred := cfg.ResolveCredential()
	if cred.Source != SourceNetrc || cred.Secret != "netrc-secret" || cred.Detail != path {
		t.Errorf("cred = %+v", cred)
	}
	other := &Config{Server: "unknown.example.org", User: "anon"}
	if cred := other.ResolveCredential(); cred.Secret != "fallback" {
		t.Errorf("default entry not used: %v", cred)
	}
	wrongUser := &Config{Server: "gerrit.example.org", User: "someone.else"}
	if cred := wrongUser.ResolveCredential(); cred.Source != SourceNone {
		t.Errorf("netrc login mismatch accepted: %v", cred)
	}
	if _, err := cfg.StoreNetrc("x"); err == nil {
		t.Error("overwrote an existing netrc entry")
	}
	fresh := &Config{Server: "new.example.org", User: "pat.example"}
	if _, err := fresh.StoreNetrc("fresh-secret"); err != nil {
		t.Fatal(err)
	}
	if _, login, pw, err := NetrcLookup("new.example.org"); err != nil || login != "pat.example" || pw != "fresh-secret" {
		t.Errorf("lookup after store: %s %s %v", login, pw, err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Errorf("netrc mode %v", info.Mode().Perm())
	}
}

func TestNetrcMissing(t *testing.T) {
	dir := isolate(t)
	if _, _, _, err := NetrcLookup("gerrit.example.org"); err == nil {
		t.Error("missing netrc should error")
	}
	writeFile(t, filepath.Join(dir, ".netrc"), "machine a.example.org login x password y")
	if _, _, _, err := NetrcLookup("b.example.org"); err == nil {
		t.Error("no match should error")
	}
	cfg := &Config{Server: "b.example.org", User: "x"}
	if _, err := cfg.StoreNetrc("z"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".netrc"))
	if !strings.Contains(string(data), "y\nmachine b.example.org") {
		t.Errorf("netrc = %q", data)
	}
}
