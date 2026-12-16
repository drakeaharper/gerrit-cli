package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

func fakeKeychain(t *testing.T) map[string]string {
	t.Helper()
	items := map[string]string{}
	oldRunner, oldSupported := config.SecurityRunner, config.KeychainSupported
	config.KeychainSupported = true
	config.SecurityRunner = func(args ...string) ([]byte, error) {
		account := ""
		secret := ""
		for i := 0; i < len(args)-1; i++ {
			switch args[i] {
			case "-a":
				account = args[i+1]
			case "-w":
				secret = args[i+1]
			}
		}
		switch args[0] {
		case "find-generic-password":
			if v, ok := items[account]; ok {
				return []byte(v + "\n"), nil
			}
			return nil, os.ErrNotExist
		case "add-generic-password":
			items[account] = secret
		case "delete-generic-password":
			if _, ok := items[account]; !ok {
				return nil, os.ErrNotExist
			}
			delete(items, account)
		}
		return nil, nil
	}
	t.Cleanup(func() { config.SecurityRunner, config.KeychainSupported = oldRunner, oldSupported })
	return items
}

func selfFixture(srv *gerrittest.Server) {
	srv.On("GET", "accounts/self", 200, `{"_account_id":1000001,"name":"Test User","username":"test.user"}`)
	srv.On("GET", "config/server/version", 200, `"3.6.8"`)
	srv.On("GET", "changes/", 200, `[]`)
}

func readConfig(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile(os.Getenv("GERRY_CONFIG"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestAuthStatus(t *testing.T) {
	srv := gerrittest.New(t)
	selfFixture(srv)
	fakeKeychain(t)
	setupEnv(t, srv, nil)

	r := run(t, "", "auth", "status")
	wantOK(t, r)
	if !strings.Contains(r.stdout, "Credential: file") || !strings.Contains(r.stderr, "plaintext") {
		t.Errorf("status = %s / %s", r.stdout, r.stderr)
	}
	noSecrets(t, r)

	r = run(t, "", "--json", "auth", "status", "--check")
	wantOK(t, r)
	var st authStatus
	r.json(t, &st)
	if st.Source != "file" || st.Valid == nil || !*st.Valid || st.Account != "Test User" {
		t.Errorf("status = %+v", st)
	}
	r = run(t, "", "auth", "status", "--check")
	if !strings.Contains(r.stdout, "OK, signed in as Test User") {
		t.Errorf("stdout = %s", r.stdout)
	}

	setupEnv(t, srv, map[string]any{"http_password": "wrong"})
	r = run(t, "", "auth", "status", "--check")
	wantCode(t, r, apperr.KindAuth)
	if !strings.Contains(r.stdout, "FAILED") {
		t.Errorf("stdout = %s", r.stdout)
	}

	setupEnv(t, srv, map[string]any{"http_password": ""})
	wantCode(t, run(t, "", "auth", "status"), apperr.KindConfig)
	wantCode(t, run(t, "", "list"), apperr.KindConfig)

	t.Setenv("GERRIT_TOKEN", gerrittest.Password)
	r = run(t, "", "auth", "status")
	wantOK(t, r)
	if !strings.Contains(r.stdout, "env (GERRIT_TOKEN)") {
		t.Errorf("stdout = %s", r.stdout)
	}
}

func TestAuthLoginAndMigrate(t *testing.T) {
	srv := gerrittest.New(t)
	selfFixture(srv)
	items := fakeKeychain(t)
	home := setupEnv(t, srv, map[string]any{"http_password": ""})
	netrc := filepath.Join(home, "netrc")
	t.Setenv("NETRC", netrc)

	wantCode(t, run(t, "wrong-secret", "auth", "login", "--password-stdin"), apperr.KindAuth)
	wantCode(t, run(t, "", "auth", "login", "--password-stdin"), apperr.KindUsage)
	wantCode(t, run(t, "", "auth", "login"), apperr.KindUsage)

	r := run(t, gerrittest.Password+"\n", "auth", "login", "--password-stdin")
	wantOK(t, r)
	host := strings.TrimPrefix(srv.URL, "http://")
	host = host[:strings.Index(host, ":")]
	if items[gerrittest.User+"@"+host] != gerrittest.Password {
		t.Errorf("keychain = %v", items)
	}
	noSecrets(t, r)
	r = run(t, "", "auth", "status")
	if !strings.Contains(r.stdout, "keychain") {
		t.Errorf("status = %s", r.stdout)
	}

	wantOK(t, run(t, "", "auth", "logout"))
	if len(items) != 0 {
		t.Errorf("keychain after logout = %v", items)
	}
	r = run(t, "", "auth", "logout")
	if !strings.Contains(r.stdout, "Nothing to remove") {
		t.Errorf("stdout = %s", r.stdout)
	}

	setupEnv(t, srv, nil)
	t.Setenv("NETRC", netrc)
	wantCode(t, run(t, "", "auth", "migrate", "--store", "file"), apperr.KindUsage)
	r = run(t, "", "auth", "migrate", "--store", "netrc")
	wantOK(t, r)
	if _, ok := readConfig(t)["http_password"]; ok {
		t.Error("password left in config after migrate")
	}
	data, _ := os.ReadFile(netrc)
	if !strings.Contains(string(data), "login "+gerrittest.User+" password "+gerrittest.Password) {
		t.Errorf("netrc = %s", data)
	}
	r = run(t, "", "auth", "migrate")
	if !strings.Contains(r.stdout, "nothing to migrate") {
		t.Errorf("stdout = %s", r.stdout)
	}
	wantOK(t, run(t, "", "list", "-n", "1"))
	wantCode(t, run(t, gerrittest.Password, "auth", "login", "--password-stdin", "--store", "bogus"), apperr.KindUsage)
}

func TestInitNonInteractive(t *testing.T) {
	srv := gerrittest.New(t)
	selfFixture(srv)
	fakeKeychain(t)
	setupEnv(t, nil, nil)
	if err := os.Remove(os.Getenv("GERRY_CONFIG")); err != nil {
		t.Fatal(err)
	}

	wantCode(t, run(t, "", "init"), apperr.KindUsage)
	wantCode(t, run(t, "bad", "init", "--url", srv.URL, "--user", gerrittest.User, "--password-stdin", "--store", "file"), apperr.KindAuth)
	wantCode(t, run(t, "", "init", "--url", srv.URL, "--user", gerrittest.User, "--password-stdin"), apperr.KindConfig)

	r := run(t, gerrittest.Password, "--json", "init", "--url", srv.URL, "--user", gerrittest.User, "--password-stdin", "--store", "file", "--project", "demo/app")
	wantOK(t, r)
	cfg := readConfig(t)
	if cfg["url"] != srv.URL || cfg["user"] != gerrittest.User || cfg["project"] != "demo/app" || cfg["http_password"] != gerrittest.Password {
		t.Errorf("config = %v", cfg)
	}
	if strings.Contains(r.stdout, gerrittest.Password) {
		t.Error("init printed the secret")
	}

	r = run(t, gerrittest.Password, "init", "--url", srv.URL, "--user", gerrittest.User, "--password-stdin", "--store", "keychain")
	wantOK(t, r)
	if _, ok := readConfig(t)["http_password"]; ok {
		t.Error("plaintext kept after switching to keychain")
	}
}
