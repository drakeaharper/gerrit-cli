package cmd

import (
	"fmt"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/spf13/cobra"
)

var (
	authStore         string
	authPasswordStdin bool
	authCheck         bool
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Show, store, or move the Gerrit HTTP credential",
	Long: `gerry looks for the HTTP password or token in this order:
  1. GERRIT_HTTP_PASSWORD or GERRIT_TOKEN
  2. http_password in the config file (plaintext, kept for old configs)
  3. macOS keychain, service "gerry", account "<user>@<host>"
  4. ~/.netrc (or $NETRC), "machine <host> login <user> password ..."
No command prints the secret itself.`,
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show which source supplies the credential",
	Long: `Show the server, user, and where the credential comes from. With --check,
also call Gerrit to confirm it works.

Examples:
  gerry auth status
  gerry auth status --check --json`,
	Args: cobra.NoArgs,
	RunE: runAuthStatus,
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Store a new HTTP credential",
	Long: `Prompt for (or read from stdin) an HTTP password or token, check it against
Gerrit, and store it in the keychain, ~/.netrc, or the config file.

Examples:
  gerry auth login
  pbpaste | gerry auth login --password-stdin --store netrc`,
	Args: cobra.NoArgs,
	RunE: runAuthLogin,
}

var authMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Move a plaintext config-file password into the keychain or ~/.netrc",
	Args:  cobra.NoArgs,
	RunE:  runAuthMigrate,
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove the stored credential from the keychain and config file",
	Long: `Remove gerry's keychain item and any plaintext password in the config
file. Entries in ~/.netrc and environment variables are left alone; remove
those by hand.`,
	Args: cobra.NoArgs,
	RunE: runAuthLogout,
}

func init() {
	authStatusCmd.Flags().BoolVar(&authCheck, "check", false, "call Gerrit to confirm the credential works")
	for _, c := range []*cobra.Command{authLoginCmd, authMigrateCmd} {
		c.Flags().StringVar(&authStore, "store", "", "keychain, netrc, or file (default keychain on macOS, else netrc)")
	}
	authLoginCmd.Flags().BoolVar(&authPasswordStdin, "password-stdin", false, "read the credential from stdin")
	authCmd.AddCommand(authStatusCmd, authLoginCmd, authMigrateCmd, authLogoutCmd)
	rootCmd.AddCommand(authCmd)
}

type authStatus struct {
	Server     string `json:"server"`
	URL        string `json:"url"`
	User       string `json:"user"`
	Source     string `json:"source"`
	Detail     string `json:"detail,omitempty"`
	ConfigPath string `json:"config_path"`
	Checked    bool   `json:"checked"`
	Valid      *bool  `json:"valid,omitempty"`
	Account    string `json:"account,omitempty"`
	Warning    string `json:"warning,omitempty"`
}

func runAuthStatus(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	cred := cfg.ResolveCredential()
	path, _ := config.GetConfigPath()
	st := authStatus{Server: cfg.Host(), URL: cfg.BaseURL(), User: cfg.User, Source: string(cred.Source), Detail: cred.Detail, ConfigPath: path}
	if cred.Source == config.SourceFile {
		st.Warning = "the credential is stored in plaintext; run 'gerry auth migrate'"
	}
	if authCheck && cred.Source != config.SourceNone {
		st.Checked = true
		client, err := newClient(cfg)
		if err != nil {
			return err
		}
		self, err := gerrit.WrapClient(client, cmd.Context()).GetSelf()
		ok := err == nil
		st.Valid = &ok
		if ok {
			st.Account = self.DisplayName()
		} else if apperr.KindOf(err) != apperr.KindAuth {
			return err
		}
	}
	if jsonOutput {
		if err := printJSON(st); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(stdout, "Server:     %s\nUser:       %s\nCredential: %s\nConfig:     %s\n", st.URL, st.User, cred, st.ConfigPath)
		if st.Valid != nil {
			if *st.Valid {
				fmt.Fprintf(stdout, "Check:      OK, signed in as %s\n", st.Account)
			} else {
				fmt.Fprintln(stdout, "Check:      FAILED, Gerrit rejected the credential")
			}
		}
		if st.Warning != "" {
			fmt.Fprintf(stderr, "warning: %s\n", st.Warning)
		}
	}
	if cred.Source == config.SourceNone {
		return apperr.Config("no credential found; run 'gerry auth login'")
	}
	if st.Valid != nil && !*st.Valid {
		return apperr.New(apperr.KindAuth, "Gerrit rejected the credential from %s", cred)
	}
	return nil
}

func runAuthLogin(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	secret, err := readSecret(authPasswordStdin, "HTTP password or token:")
	if err != nil {
		return err
	}
	if secret == "" {
		return apperr.Usage("empty credential")
	}
	client, err := gerrit.NewClient(cfg.BaseURL(), cfg.User, secret)
	if err != nil {
		return err
	}
	if err := gerrit.WrapClient(client, cmd.Context()).TestConnectionAuthenticated(); err != nil {
		return err
	}
	return saveCredential(cfg, secret)
}

func saveCredential(cfg *config.Config, secret string) error {
	store := authStore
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
	return done(map[string]string{"credential": where}, "Credential stored in %s", where)
}

func runAuthMigrate(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if cfg.HTTPPassword == "" {
		return done(map[string]string{"credential": "unchanged"}, "No plaintext password in the config file; nothing to migrate")
	}
	if authStore == "file" {
		return apperr.Usage("--store file would leave the password in plaintext")
	}
	return saveCredential(cfg, cfg.HTTPPassword)
}

func runAuthLogout(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	removed := []string{}
	if err := cfg.DeleteKeychain(); err == nil && config.KeychainAvailable() {
		removed = append(removed, "keychain")
	}
	if cfg.HTTPPassword != "" {
		cfg.HTTPPassword = ""
		if err := config.Save(cfg); err != nil {
			return err
		}
		removed = append(removed, "config file")
	}
	if len(removed) == 0 {
		return done(map[string]any{"removed": removed}, "Nothing to remove")
	}
	return done(map[string]any{"removed": removed}, "Removed the credential from %v", removed)
}
