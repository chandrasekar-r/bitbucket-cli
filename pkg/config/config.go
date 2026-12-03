package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

const (
	appName = "bb"

	KeyDefaultWorkspace = "default_workspace"
	KeyAPIBaseURL       = "api_base_url"
	KeyGitProtocol      = "git_protocol"
	KeyAliases          = "aliases"

	// repoConfigName is the per-repository override file, looked up in the
	// current working directory.
	repoConfigName = ".bb"

	// defaultAPIBaseURL is the Bitbucket Cloud REST API root.
	defaultAPIBaseURL = "https://api.bitbucket.org/2.0"
)

// KnownKeys are config keys managed by `bb config`.
var KnownKeys = []string{
	KeyDefaultWorkspace,
	KeyAPIBaseURL,
	KeyGitProtocol,
}

// repoOverrideKeys are the settings a repository-local `.bb.yaml` may change.
//
// KeyAPIBaseURL is deliberately excluded: it names a network host, so
// honouring it from a file that merely happens to sit in the working
// directory would let a cloned repository redirect the user's access token
// to a host of its choosing.
var repoOverrideKeys = []string{
	KeyDefaultWorkspace,
	KeyGitProtocol,
}

// Config wraps Viper for bb-specific configuration.
type Config struct {
	v *viper.Viper

	// file holds the settings that were explicitly present in the config
	// file. It is the source of truth for what gets written back, so that
	// persisting a change never captures a value that was resolved from the
	// environment or from a built-in default.
	file map[string]any

	// aliases holds the command aliases with their original case. They are
	// kept out of viper because viper lower-cases nested map keys, which
	// would silently rename an alias between runs.
	aliases map[string]string
}

// Load reads the config file and binds environment variables.
// Safe to call even if no config file exists — defaults are used.
func Load() (*Config, error) {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(ConfigDir())
	// The working directory is deliberately NOT added as a config path.
	// Searching it for "config.*" would pick up an unrelated config.yaml
	// from whatever repository the user happens to be standing in.

	// Environment variable bindings
	v.SetEnvPrefix("BB")
	v.AutomaticEnv()
	if err := v.BindEnv(KeyDefaultWorkspace, "BITBUCKET_WORKSPACE"); err != nil {
		return nil, fmt.Errorf("binding env var: %w", err)
	}

	// Defaults
	v.SetDefault(KeyAPIBaseURL, defaultAPIBaseURL)
	v.SetDefault(KeyGitProtocol, "https")

	c := &Config{
		v:       v,
		file:    map[string]any{},
		aliases: map[string]string{},
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config: %w", err)
		}
		// No config file is fine — continue with defaults and env vars
	} else if err := c.readFile(v.ConfigFileUsed()); err != nil {
		return nil, err
	}

	c.applyRepoOverride()
	return c, nil
}

// readFile parses the config file into c.file and c.aliases.
//
// The file is parsed separately from viper for two reasons: only the values
// the user actually wrote are persisted back (viper would also serialise
// environment and default values), and alias names keep their original case
// (viper lower-cases nested map keys).
func (c *Config) readFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("reading config file: %w", err)
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("parsing config file %s: %w", path, err)
	}
	if raw == nil {
		raw = map[string]any{}
	}
	c.file = raw

	if m, ok := raw[KeyAliases].(map[string]any); ok {
		for k, v := range m {
			if s, ok := v.(string); ok {
				c.aliases[k] = s
			}
		}
		delete(c.file, KeyAliases)
	}
	return nil
}

// applyRepoOverride applies a repository-local `.bb.yaml`, if one exists.
//
// Only repoOverrideKeys are honoured, so a repository cannot change where bb
// sends API traffic.
func (c *Config) applyRepoOverride() {
	rv := viper.New()
	rv.SetConfigName(repoConfigName)
	rv.SetConfigType("yaml")
	rv.AddConfigPath(".")
	if err := rv.ReadInConfig(); err != nil {
		return // no repository override — fine
	}
	for _, key := range repoOverrideKeys {
		if rv.IsSet(key) {
			c.v.Set(key, rv.GetString(key))
		}
	}
}

// Get returns a config value by key.
func (c *Config) Get(key string) string {
	return c.v.GetString(key)
}

// Set writes a config value and persists it to disk.
func (c *Config) Set(key, value string) error {
	c.v.Set(key, value)
	c.file[key] = value
	return c.writeConfig()
}

// DefaultWorkspace returns the configured default workspace slug.
// Resolution order: BITBUCKET_WORKSPACE env → config file → empty string.
func (c *Config) DefaultWorkspace() string {
	return c.v.GetString(KeyDefaultWorkspace)
}

// APIBaseURL returns the Bitbucket API base URL (allows overriding for testing).
func (c *Config) APIBaseURL() string {
	return c.v.GetString(KeyAPIBaseURL)
}

// ListSettings returns all known config key/value pairs.
func (c *Config) ListSettings() map[string]string {
	out := make(map[string]string, len(KnownKeys))
	for _, key := range KnownKeys {
		out[key] = c.v.GetString(key)
	}
	return out
}

// Aliases returns the configured command aliases.
func (c *Config) Aliases() map[string]string {
	out := make(map[string]string, len(c.aliases))
	for k, v := range c.aliases {
		out[k] = v
	}
	return out
}

// SetAlias stores a command alias and persists it to disk.
func (c *Config) SetAlias(name, expansion string) error {
	c.aliases[name] = expansion
	return c.writeConfig()
}

// DeleteAlias removes a command alias and persists the change.
func (c *Config) DeleteAlias(name string) error {
	delete(c.aliases, name)
	return c.writeConfig()
}

// ConfigFilePath returns the path to the config file.
func ConfigFilePath() string {
	return filepath.Join(ConfigDir(), "config.yaml")
}

func (c *Config) writeConfig() error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	out := make(map[string]any, len(c.file)+1)
	for k, v := range c.file {
		out[k] = v
	}
	if len(c.aliases) > 0 {
		out[KeyAliases] = c.aliases
	}

	data, err := yaml.Marshal(out)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	// Write atomically so an interrupted write cannot truncate the file.
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp config file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("writing config: %w", err)
	}
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("setting config file permissions: %w", err)
	}
	tmp.Close()
	if err := os.Rename(tmpName, ConfigFilePath()); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("committing config file: %w", err)
	}
	return nil
}

// ConfigDir returns the OS-appropriate configuration directory for bb.
//   - Unix/macOS: ~/.config/bb/
//   - Windows:    %APPDATA%\bb\
//
// XDG_CONFIG_HOME always takes precedence on every platform so that tests
// and CI jobs can redirect the config path without fighting OS defaults.
func ConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, appName)
	}
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, appName)
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", appName)
}

// TokensFile returns the path to the stored OAuth tokens file.
func TokensFile() string {
	return filepath.Join(ConfigDir(), "tokens.json")
}
