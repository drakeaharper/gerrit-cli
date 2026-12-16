package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
)

type Config struct {
	Server        string            `json:"server"`
	Port          int               `json:"port"`
	HTTPPort      int               `json:"http_port,omitempty"`
	URL           string            `json:"url,omitempty"`
	User          string            `json:"user"`
	HTTPPassword  string            `json:"http_password,omitempty"`
	Project       string            `json:"project,omitempty"`
	Reviewability Reviewability     `json:"reviewability,omitempty"`
	SavedSearches map[string]string `json:"saved_searches,omitempty"`

	envPassword    string
	envPasswordVar string
}

// Reviewability controls which conditions mark a change as not reviewable in the
// list/team split. All fields are optional; unset fields fall back to defaults
// that reproduce the built-in behavior.
type Reviewability struct {
	// BlockMergeConflict, when set, controls whether a merge conflict makes a
	// change not reviewable. Defaults to true when nil.
	BlockMergeConflict *bool `json:"block_merge_conflict,omitempty"`
	// BlockingLabels maps a label name to the vote threshold at or below which
	// the change is not reviewable (a change blocks when its lowest vote for the
	// label is <= the threshold). Nil falls back to DefaultBlockingLabels.
	BlockingLabels map[string]int `json:"blocking_labels,omitempty"`
}

// DefaultBlockingLabels reproduces the built-in reviewability rules: Code-Review
// and QA-Review block at -1 or below, Lint-Review only at -2.
var DefaultBlockingLabels = map[string]int{
	"Code-Review": -1,
	"QA-Review":   -1,
	"Lint-Review": -2,
}

// ReviewabilityRules returns the effective reviewability settings with defaults
// applied for any unset field. The returned map is safe to read but must not be
// mutated by callers.
func (c *Config) ReviewabilityRules() (blockMergeConflict bool, blockingLabels map[string]int) {
	blockMergeConflict = true
	if c.Reviewability.BlockMergeConflict != nil {
		blockMergeConflict = *c.Reviewability.BlockMergeConflict
	}
	blockingLabels = c.Reviewability.BlockingLabels
	if blockingLabels == nil {
		blockingLabels = DefaultBlockingLabels
	}
	return blockMergeConflict, blockingLabels
}

const (
	configDirName  = ".gerry"
	configFileName = "config.json"
	DefaultSSHPort = 29418
)

var pathOverride string

// SetPath points Load and Save at a config file other than the default.
func SetPath(path string) { pathOverride = path }

func GetConfigDir() (string, error) {
	path, err := GetConfigPath()
	if err != nil {
		return "", err
	}
	return filepath.Dir(path), nil
}

func GetConfigPath() (string, error) {
	if pathOverride != "" {
		return pathOverride, nil
	}
	if env := os.Getenv("GERRY_CONFIG"); env != "" {
		return env, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, configDirName, configFileName), nil
}

// Load reads the config file and applies environment overrides. With no file,
// GERRIT_URL or GERRIT_SERVER plus GERRIT_USER are enough.
func Load() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	config := &Config{}
	data, err := os.ReadFile(configPath)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, config); err != nil {
			return nil, apperr.Config("failed to parse config file %s: %v", configPath, err)
		}
	case os.IsNotExist(err):
		if (os.Getenv("GERRIT_SERVER") == "" && os.Getenv("GERRIT_URL") == "") || os.Getenv("GERRIT_USER") == "" {
			return nil, apperr.Config("config file not found at %s, run 'gerry init' to create one", configPath)
		}
	default:
		return nil, apperr.Config("failed to read config file: %v", err)
	}

	if config.Port == 0 {
		config.Port = DefaultSSHPort
	}
	config.applyEnv()
	return config, nil
}

func (c *Config) applyEnv() {
	if server := os.Getenv("GERRIT_SERVER"); server != "" {
		c.Server = server
	}
	if u := os.Getenv("GERRIT_URL"); u != "" {
		c.URL = u
		if c.Server == "" {
			if parsed, err := url.Parse(u); err == nil {
				c.Server = parsed.Hostname()
			}
		}
	}
	if port := os.Getenv("GERRIT_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			c.Port = p
		}
	}
	if user := os.Getenv("GERRIT_USER"); user != "" {
		c.User = user
	}
	for _, name := range []string{"GERRIT_HTTP_PASSWORD", "GERRIT_TOKEN"} {
		if v := os.Getenv(name); v != "" {
			c.envPassword, c.envPasswordVar = v, name
			break
		}
	}
	if project := os.Getenv("GERRIT_PROJECT"); project != "" {
		c.Project = project
	}
}

func Save(config *Config) error {
	// Validate configuration before saving
	if err := config.Validate(); err != nil {
		return err
	}

	configDir, err := GetConfigDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if config.HTTPPassword != "" {
		fmt.Fprintf(os.Stderr, "Warning: HTTP password will be stored in plain text at %s\n", configPath)
		fmt.Fprintf(os.Stderr, "Run 'gerry auth migrate' to move it into the keychain or ~/.netrc\n")
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func (c *Config) Validate() error {
	if c.URL != "" {
		u, err := url.Parse(c.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return apperr.Config("invalid url %q: want http(s)://host[/path]", c.URL)
		}
	} else if err := utils.ValidateServerURL(c.Server); err != nil {
		return fmt.Errorf("invalid server: %w", err)
	}

	if err := utils.ValidateUsername(c.User); err != nil {
		return fmt.Errorf("invalid user: %w", err)
	}

	if err := utils.ValidatePort(c.Port); err != nil {
		return fmt.Errorf("invalid port: %w", err)
	}

	if c.HTTPPort != 0 {
		if err := utils.ValidatePort(c.HTTPPort); err != nil {
			return fmt.Errorf("invalid HTTP port: %w", err)
		}
	}

	return nil
}

func (c *Config) GetSSHCommand() string {
	return fmt.Sprintf("ssh -p %d %s@%s gerrit", c.Port, c.User, c.Server)
}

// GetHTTPBaseURL returns the browser-facing base URL for the Gerrit server
// (no /a/ API prefix, no auth), e.g. for linking to the settings page.
func (c *Config) GetHTTPBaseURL() string {
	protocol := "https"
	port := c.HTTPPort

	if port == 0 {
		if c.Port == 29418 {
			port = 443
		} else {
			port = c.Port
		}
	}

	switch port {
	case 80, 8080:
		protocol = "http"
	case 443, 8443:
		protocol = "https"
	default:
		protocol = "https"
	}

	if (protocol == "https" && port == 443) || (protocol == "http" && port == 80) {
		return fmt.Sprintf("%s://%s", protocol, c.Server)
	}

	return fmt.Sprintf("%s://%s:%d", protocol, c.Server, port)
}

// BaseURL is the root of the Gerrit web UI and REST API, without /a/.
func (c *Config) BaseURL() string {
	if c.URL != "" {
		return strings.TrimRight(c.URL, "/")
	}
	return c.GetHTTPBaseURL()
}

func (c *Config) GetRESTURL(path string) string {
	if c.URL != "" {
		return c.BaseURL() + "/a/" + path
	}
	protocol := "https"
	port := c.HTTPPort

	// If no HTTP port specified, try to determine it
	if port == 0 {
		if c.Port == 29418 {
			// Common Gerrit setup: SSH on 29418, HTTPS on 443 or HTTP on 8080
			port = 443
			protocol = "https"
		} else {
			// Use the same port for HTTP
			port = c.Port
		}
	}

	// Determine protocol based on port
	switch port {
	case 80, 8080:
		protocol = "http"
	case 443, 8443:
		protocol = "https"
	default:
		// Default to HTTPS for other ports
		protocol = "https"
	}

	// Don't include port in URL for standard ports
	if (protocol == "https" && port == 443) || (protocol == "http" && port == 80) {
		return fmt.Sprintf("%s://%s/a/%s", protocol, c.Server, path)
	}

	return fmt.Sprintf("%s://%s:%d/a/%s", protocol, c.Server, port, path)
}
