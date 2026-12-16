package config

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
)

const KeychainService = "gerry"

type Source string

const (
	SourceNone     Source = "none"
	SourceEnv      Source = "env"
	SourceFile     Source = "file"
	SourceKeychain Source = "keychain"
	SourceNetrc    Source = "netrc"
)

// Credential is a resolved secret plus where it came from. String never
// includes the secret.
type Credential struct {
	Secret string
	Source Source
	Detail string
}

func (c Credential) String() string {
	if c.Detail != "" {
		return fmt.Sprintf("%s (%s)", c.Source, c.Detail)
	}
	return string(c.Source)
}

// SecurityRunner runs /usr/bin/security; tests replace it.
var SecurityRunner = func(args ...string) ([]byte, error) {
	return exec.Command("/usr/bin/security", args...).Output() //nolint:gosec // fixed binary, args built here
}

var KeychainSupported = runtime.GOOS == "darwin"

func (c *Config) Host() string {
	if c.URL != "" {
		if u, err := url.Parse(c.URL); err == nil {
			return u.Hostname()
		}
	}
	return c.Server
}

func (c *Config) KeychainAccount() string { return c.User + "@" + c.Host() }

// ResolveCredential looks for the HTTP password or token in order: environment,
// config file, macOS keychain, ~/.netrc.
func (c *Config) ResolveCredential() Credential {
	if c.envPassword != "" {
		return Credential{Secret: c.envPassword, Source: SourceEnv, Detail: c.envPasswordVar}
	}
	if c.HTTPPassword != "" {
		path, _ := GetConfigPath()
		return Credential{Secret: c.HTTPPassword, Source: SourceFile, Detail: path}
	}
	if secret, err := c.KeychainSecret(); err == nil && secret != "" {
		return Credential{Secret: secret, Source: SourceKeychain, Detail: KeychainService + "/" + c.KeychainAccount()}
	}
	if path, login, secret, err := NetrcLookup(c.Host()); err == nil && secret != "" && (login == "" || login == c.User) {
		return Credential{Secret: secret, Source: SourceNetrc, Detail: path}
	}
	return Credential{Source: SourceNone}
}

func (c *Config) KeychainSecret() (string, error) {
	if !KeychainSupported {
		return "", errors.New("keychain is only supported on macOS")
	}
	out, err := SecurityRunner("find-generic-password", "-s", KeychainService, "-a", c.KeychainAccount(), "-w")
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}

func (c *Config) StoreKeychain(secret string) error {
	if !KeychainSupported {
		return apperr.Config("the keychain is only supported on macOS; use --store netrc")
	}
	if _, err := SecurityRunner("add-generic-password", "-U", "-s", KeychainService, "-a", c.KeychainAccount(), "-l", "gerry Gerrit credential", "-w", secret); err != nil {
		return apperr.Wrap(apperr.KindConfig, err, "store credential in keychain")
	}
	return nil
}

func (c *Config) DeleteKeychain() error {
	if !KeychainSupported {
		return nil
	}
	_, err := SecurityRunner("delete-generic-password", "-s", KeychainService, "-a", c.KeychainAccount())
	return err
}

func NetrcPath() (string, error) {
	if p := os.Getenv("NETRC"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".netrc"), nil
}

type netrcEntry struct {
	machine, login, password string
}

func parseNetrc(data []byte) []netrcEntry {
	var entries []netrcEntry
	var cur *netrcEntry
	scanner := bufio.NewScanner(bytes.NewReader(data))
	inMacro := false
	var tokens []string
	for scanner.Scan() {
		line := scanner.Text()
		if inMacro {
			if strings.TrimSpace(line) == "" {
				inMacro = false
			}
			continue
		}
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		for i := 0; i < len(fields); i++ {
			if fields[i] == "macdef" {
				inMacro = true
				break
			}
			tokens = append(tokens, fields[i])
		}
	}
	for i := 0; i < len(tokens); i++ {
		next := func() string {
			if i+1 < len(tokens) {
				i++
				return tokens[i]
			}
			return ""
		}
		switch tokens[i] {
		case "machine":
			entries = append(entries, netrcEntry{machine: next()})
			cur = &entries[len(entries)-1]
		case "default":
			entries = append(entries, netrcEntry{machine: ""})
			cur = &entries[len(entries)-1]
		case "login":
			if v := next(); cur != nil {
				cur.login = v
			}
		case "password":
			if v := next(); cur != nil {
				cur.password = v
			}
		case "account":
			next()
		}
	}
	return entries
}

func NetrcLookup(host string) (path, login, password string, err error) {
	path, err = NetrcPath()
	if err != nil {
		return "", "", "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return path, "", "", err
	}
	var fallback *netrcEntry
	entries := parseNetrc(data)
	for i, e := range entries {
		if e.machine == host {
			return path, e.login, e.password, nil
		}
		if e.machine == "" && fallback == nil {
			fallback = &entries[i]
		}
	}
	if fallback != nil {
		return path, fallback.login, fallback.password, nil
	}
	return path, "", "", errors.New("no netrc entry for " + host)
}

func (c *Config) StoreNetrc(secret string) (string, error) {
	path, err := NetrcPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return path, err
	}
	for _, e := range parseNetrc(data) {
		if e.machine == c.Host() {
			return path, apperr.Config("%s already has an entry for %s; edit it by hand", path, c.Host())
		}
	}
	if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
		data = append(data, '\n')
	}
	data = append(data, fmt.Sprintf("machine %s login %s password %s\n", c.Host(), c.User, secret)...)
	if err := os.WriteFile(path, data, 0600); err != nil {
		return path, err
	}
	return path, nil
}

func KeychainAvailable() bool { return KeychainSupported }
