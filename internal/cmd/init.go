package cmd

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	initServer        string
	initURL           string
	initUser          string
	initHTTPPort      int
	initProject       string
	initStore         string
	initPasswordStdin bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize gerry configuration",
	Long: `Set up the Gerrit connection. Run it with no flags for prompts, or pass
every value as flags to run it without a terminal.

The HTTP credential (password or token from Gerrit Settings > HTTP Credentials)
is stored where --store says: keychain (macOS default), netrc, or file
(plaintext in the config file, the old behavior).

Examples:
  gerry init
  gerry init --server gerrit.example.com --user pat --store keychain
  echo "$TOKEN" | gerry init --url https://review.example.org --user pat --password-stdin --store netrc`,
	RunE: runInit,
}

func init() {
	f := initCmd.Flags()
	f.BoolP("force", "f", false, "overwrite an existing configuration")
	f.StringVar(&initServer, "server", "", "Gerrit hostname")
	f.StringVar(&initURL, "url", "", "full Gerrit base URL, for servers on a path or odd port")
	f.StringVar(&initUser, "user", "", "Gerrit username")
	f.IntVar(&initHTTPPort, "http-port", 0, "HTTP(S) port when not 443")
	f.StringVar(&initProject, "project", "", "default project")
	f.StringVar(&initStore, "store", "", "where to keep the credential: keychain, netrc, or file")
	f.BoolVar(&initPasswordStdin, "password-stdin", false, "read the credential from stdin")
}

func defaultStore() string {
	if config.KeychainAvailable() {
		return "keychain"
	}
	return "netrc"
}

func runInit(cmd *cobra.Command, args []string) error {
	cfg := &config.Config{Port: config.DefaultSSHPort}
	if existing, err := config.Load(); err == nil {
		*cfg = *existing
	}
	if initServer != "" {
		cfg.Server = initServer
	}
	if initURL != "" {
		cfg.URL = initURL
	}
	if initUser != "" {
		cfg.User = initUser
	}
	if initHTTPPort != 0 {
		cfg.HTTPPort = initHTTPPort
	}
	if initProject != "" {
		cfg.Project = initProject
	}

	prompting := (cfg.Server == "" && cfg.URL == "") || cfg.User == "" || (!initPasswordStdin && cmd.Flags().NFlag() == 0)
	if prompting {
		if err := promptInit(cfg); err != nil {
			return err
		}
	}

	secret, err := readSecret(initPasswordStdin, "HTTP password or token (blank keeps the current one):")
	if err != nil {
		return err
	}
	if secret == "" {
		secret = cfg.ResolveCredential().Secret
	}
	if secret == "" {
		return apperr.Config("an HTTP credential is required; generate one at %s/settings/#HTTPCredentials", cfg.BaseURL())
	}

	fmt.Fprint(stderr, "Testing REST API connection... ")
	client, err := gerrit.NewClient(cfg.BaseURL(), cfg.User, secret)
	if err != nil {
		return err
	}
	if timeout > 0 {
		client.Timeout = timeout
	}
	if err := gerrit.WrapClient(client, cmd.Context()).TestConnectionAuthenticated(); err != nil {
		fmt.Fprintln(stderr, color.RedString("FAILED"))
		if apperr.KindOf(err) == apperr.KindAuth {
			fmt.Fprintf(stderr, "Generate an HTTP credential at %s/settings/#HTTPCredentials and try again.\n", cfg.BaseURL())
		} else if cfg.HTTPPort == 0 && cfg.URL == "" {
			fmt.Fprintln(stderr, "If your server uses a non-standard port, pass --http-port or --url.")
		}
		return err
	}
	fmt.Fprintln(stderr, color.GreenString("OK"))

	store := initStore
	if store == "" {
		store = defaultStore()
	}
	where, err := storeCredential(cfg, store, secret)
	if err != nil {
		return err
	}
	if err := config.Save(cfg); err != nil {
		return err
	}
	path, _ := config.GetConfigPath()
	return done(map[string]string{"config": path, "credential": where}, "Configuration saved to %s (credential in %s)", path, where)
}

func promptInit(cfg *config.Config) error {
	if err := needInput("--server/--url and --user"); err != nil {
		return err
	}
	fmt.Fprintln(stderr, color.YellowString("gerry setup"))
	if cfg.URL == "" {
		if err := ask(&survey.Input{Message: "Gerrit server hostname:", Default: cfg.Server, Help: "Example: gerrit.example.com"}, &cfg.Server, "--server", survey.WithValidator(survey.Required)); err != nil {
			return err
		}
	}
	user := cfg.User
	if user == "" {
		user = os.Getenv("USER")
	}
	if err := ask(&survey.Input{Message: "Gerrit username:", Default: user}, &cfg.User, "--user", survey.WithValidator(survey.Required)); err != nil {
		return err
	}
	portDefault := ""
	if cfg.HTTPPort != 0 {
		portDefault = strconv.Itoa(cfg.HTTPPort)
	}
	var port string
	if err := ask(&survey.Input{Message: "HTTP(S) port (blank for 443):", Default: portDefault}, &port, "--http-port"); err != nil {
		return err
	}
	if port != "" {
		p, err := strconv.Atoi(port)
		if err != nil {
			return apperr.Usage("invalid port %q", port)
		}
		cfg.HTTPPort = p
	}
	if initStore == "" {
		initStore = defaultStore()
		if err := ask(&survey.Select{Message: "Store the HTTP credential in:", Options: []string{"keychain", "netrc", "file"}, Default: initStore}, &initStore, "--store"); err != nil {
			return err
		}
	}
	return nil
}

// readSecret reads a credential from stdin or a no-echo prompt.
func readSecret(fromStdin bool, label string) (string, error) {
	if fromStdin {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return "", apperr.Wrap(apperr.KindUsage, err, "read credential from stdin")
		}
		return strings.TrimSpace(string(data)), nil
	}
	if err := needInput("--password-stdin"); err != nil {
		return "", err
	}
	fmt.Fprint(stderr, label+" ")
	data, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(stderr)
	if err != nil {
		return "", apperr.Wrap(apperr.KindUsage, err, "read credential")
	}
	return strings.TrimSpace(string(data)), nil
}

// storeCredential saves secret and clears the plaintext copy unless the
// chosen store is the config file.
func storeCredential(cfg *config.Config, store, secret string) (string, error) {
	switch store {
	case "keychain":
		if err := cfg.StoreKeychain(secret); err != nil {
			return "", err
		}
		cfg.HTTPPassword = ""
		return "macOS keychain", nil
	case "netrc":
		path, err := cfg.StoreNetrc(secret)
		if err != nil {
			if _, login, existing, lerr := config.NetrcLookup(cfg.Host()); lerr == nil && existing == secret && (login == "" || login == cfg.User) {
				cfg.HTTPPassword = ""
				return path, nil
			}
			return "", err
		}
		cfg.HTTPPassword = ""
		return path, nil
	case "file":
		cfg.HTTPPassword = secret
		path, _ := config.GetConfigPath()
		return path + " (plaintext)", nil
	}
	return "", apperr.Usage("--store must be keychain, netrc, or file, not %q", store)
}
