package config

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	// New files contain resolved literal invocation tokens. Older files migrate
	// once on the next successful save, not on every save/reload.
	LiteralPaths bool `toml:"literal_paths"`
	revision     configRevision

	WindowsBackground string           `toml:"windows_background,omitempty"`
	Theme             string           `toml:"theme"`
	StartupSource     string           `toml:"startup_source"`
	Arcade            ArcadeConfig     `toml:"arcade"`
	Games             []GameConfig     `toml:"games"`
	Playlists         []PlaylistConfig `toml:"playlists,omitempty"`
}

type ArcadeConfig struct {
	Enabled         bool     `toml:"enabled"`
	MAMECommand     string   `toml:"mame_command"`
	ROMPaths        []string `toml:"rom_paths"`
	CatVerPath      string   `toml:"catver_path"`
	HideClones      bool     `toml:"hide_clones"`
	HidePreliminary bool     `toml:"hide_preliminary"`
	HideJunk        bool     `toml:"hide_junk"`
}

type PlaylistItem struct {
	ID   string `toml:"id"`
	Name string `toml:"name"`
}

type PlaylistConfig struct {
	Name  string         `toml:"name"`
	Items []PlaylistItem `toml:"items,omitempty"`
}

type GameConfig struct {
	ID          string   `toml:"id,omitempty"`
	Name        string   `toml:"name"`
	Command     string   `toml:"command"`
	Args        []string `toml:"args"`
	WorkingDir  string   `toml:"working_dir"`
	Categories  string   `toml:"categories,omitempty"`
	MetadataRef string   `toml:"metadata_ref,omitempty"`
}

func Default() Config {
	return Config{
		LiteralPaths:  true,
		Theme:         "violet",
		StartupSource: "arcade",
		Arcade: ArcadeConfig{
			Enabled:         true,
			MAMECommand:     "mame",
			HideClones:      true,
			HidePreliminary: true,
			HideJunk:        true,
		},
	}
}

func ConfigPath() (string, error) {
	d, err := platformConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.toml"), nil
}

func CacheDir() (string, error) {
	d, err := platformCacheDir()
	if err != nil {
		return "", err
	}
	return d, nil
}

func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		var err error
		path, err = ConfigPath()
		if err != nil {
			return cfg, err
		}
	}
	path, err := CanonicalPath(path)
	if err != nil {
		return cfg, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg.revision = configRevision{path: path, tracked: true}
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	cfg.LiteralPaths = false // an absent marker denotes the old format
	if err := toml.Unmarshal(b, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", path, err)
	}
	cfg.Normalize()
	if !cfg.LiteralPaths {
		cfg.expandLegacyPaths()
		cfg.LiteralPaths = true
	}
	cfg.revision = configRevision{path: path, tracked: true, exists: true, hash: sha256.Sum256(b)}
	if err := cfg.EnsureGameIDs(); err != nil {
		return cfg, fmt.Errorf("assign game IDs: %w", err)
	}
	return cfg, nil
}

func (c *Config) Normalize() {
	if c.Theme == "" {
		c.Theme = "violet"
	}
	if c.StartupSource == "" {
		c.StartupSource = "arcade"
	}
	if c.Arcade.MAMECommand == "" {
		c.Arcade.MAMECommand = "mame"
	}
}

func (c *Config) expandLegacyPaths() {
	c.Arcade.MAMECommand = InputPath(c.Arcade.MAMECommand)
	c.Arcade.CatVerPath = InputPath(c.Arcade.CatVerPath)
	for i := range c.Arcade.ROMPaths {
		c.Arcade.ROMPaths[i] = InputPath(c.Arcade.ROMPaths[i])
	}
	for i := range c.Games {
		c.Games[i].Command = InputPath(c.Games[i].Command)
		c.Games[i].WorkingDir = InputPath(c.Games[i].WorkingDir)
		for j := range c.Games[i].Args {
			c.Games[i].Args[j] = ExpandPath(c.Games[i].Args[j])
		}
	}
}

// EnsureGameIDs gives legacy games permanent identities in memory, without
// modifying the file just because an older Marchine installation starts up.
// The next successful config Save persists them atomically. Existing unique IDs
// remain unchanged across edits, imports and removal of other games.
func (c *Config) EnsureGameIDs() error {
	seen := make(map[string]bool, len(c.Games))
	for i := range c.Games {
		id := strings.TrimSpace(c.Games[i].ID)
		if id != "" && !seen[id] {
			c.Games[i].ID = id
			seen[id] = true
			continue
		}
		for {
			var bytes [16]byte
			if _, err := rand.Read(bytes[:]); err != nil {
				return fmt.Errorf("generate ID for game %d: %w", i, err)
			}
			candidate := hex.EncodeToString(bytes[:])
			if !seen[candidate] {
				c.Games[i].ID = candidate
				seen[candidate] = true
				break
			}
		}
	}
	return nil
}

func ExpandPath(s string) string {
	if s == "" {
		return s
	}
	if strings.HasPrefix(s, "~/") || (windowsPaths() && strings.HasPrefix(s, `~\`)) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, s[2:])
		}
	}
	// Do not destroy unknown variable tokens, dollar amounts or literal filenames.
	return pathVariable.ReplaceAllStringFunc(s, func(token string) string {
		name := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(token, "$"), "{"), "}")
		if value, ok := os.LookupEnv(name); ok {
			return value
		}
		return token
	})
}

var pathVariable = regexp.MustCompile(`\$([A-Za-z_][A-Za-z0-9_]*|\{[A-Za-z_][A-Za-z0-9_]*\})`)

// InputPath expands a typed path once; an existing literal path takes precedence.
func InputPath(s string) string {
	if _, err := os.Stat(s); err == nil {
		return s
	}
	return ExpandPath(s)
}

// Clone isolates all mutable fields from a save transaction.
func (c Config) Clone() Config {
	c.Arcade.ROMPaths = slices.Clone(c.Arcade.ROMPaths)
	c.Games = slices.Clone(c.Games)
	for i := range c.Games {
		c.Games[i].Args = slices.Clone(c.Games[i].Args)
	}
	c.Playlists = slices.Clone(c.Playlists)
	for i := range c.Playlists {
		c.Playlists[i].Items = slices.Clone(c.Playlists[i].Items)
	}
	return c
}

// Save writes the complete Marchine configuration atomically. The parent
// directory is created if necessary. Marchine keeps display identity separate
// from launch identity, so saving never renames ROMs, executables, or games.
func Save(path string, cfg Config) error {
	return SaveChecked(path, &cfg)
}

// SaveChecked updates the caller’s snapshot only after a successful commit.
func SaveChecked(path string, cfg *Config) error {
	if path == "" {
		var err error
		path, err = ConfigPath()
		if err != nil {
			return err
		}
	}
	path, err := CanonicalPath(path)
	if err != nil {
		return err
	}
	next := cfg.Clone()
	next.Normalize()
	next.LiteralPaths = true
	if err := next.EnsureGameIDs(); err != nil {
		return err
	}
	b, err := toml.Marshal(next)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	unlock, err := lockConfig(lock)
	if err != nil {
		return fmt.Errorf("config busy; retry: %w", err)
	}
	defer unlock()
	if err := next.revision.check(path); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// Check again immediately before replacement, including an external edit
	// made while the new file was being written.
	if err := next.revision.check(path); err != nil {
		return err
	}
	if err := ReplaceFile(tmpName, path); err != nil {
		return err
	}
	committed = true
	next.revision = configRevision{path: path, tracked: true, exists: true, hash: sha256.Sum256(b)}
	*cfg = next

	// Best-effort directory sync makes the rename durable on filesystems that
	// support it. The successfully renamed config remains valid if this sync is
	// unsupported by the filesystem.
	if d, openErr := os.Open(dir); openErr == nil {
		_ = d.Sync()
		_ = d.Close()
	}

	return nil
}
