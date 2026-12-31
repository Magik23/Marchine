package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	gm "github.com/magik23/marchine/internal/gamemetadata"
	"github.com/magik23/marchine/internal/library"
)

type gameMetadataLoadedMsg struct {
	generation uint64
	records    map[string]gm.Record
	err        error
}

// Snapshot configuration, resolve off the UI thread, and never query network
// or modify config files. A changed generation invalidates old results.
func (m Model) gameMetadataCmd() tea.Cmd {
	if m.demo || len(m.games) == 0 {
		return nil
	}
	games := append([]config.GameConfig(nil), m.cfg.Games...)
	for i := range games {
		games[i].Args = append([]string(nil), games[i].Args...)
	}
	generation := m.gameMetadataGeneration
	return func() tea.Msg {
		requests := make([]gm.Request, 0, len(games))
		for _, g := range games {
			if strings.TrimSpace(g.Name) != "" && strings.TrimSpace(g.Command) != "" {
				requests = append(requests, gameMetadataRequest(g))
			}
		}
		records, err := gm.ResolveEmbedded(requests)
		return gameMetadataLoadedMsg{generation: generation, records: records, err: err}
	}
}

// Only a current successful lookup can replace displayed metadata. An
// optional catalogue failure must leave already resolved metadata intact.
func (m Model) finishGameMetadata(msg gameMetadataLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.generation != m.gameMetadataGeneration || m.demo {
		return m, nil
	}
	manual := m.gameMetadataRefreshing
	m.gameMetadataLoading = false
	m.gameMetadataRefreshing = false
	failure := ""
	if msg.err != nil {
		failure = "GAMES REFRESH FAILED: " + msg.err.Error()
	} else {
		m.applyGameMetadata(msg)
	}
	if m.playlistRefreshPending&refreshGames != 0 {
		cmd := m.finishPlaylistRefresh(refreshGames, failure)
		return m, cmd
	}
	if m.status == "REFRESHING GAMES METADATA…" || m.status == "GAMES REFRESH ALREADY IN PROGRESS" {
		m.status = "READY"
	}
	if !manual {
		return m, nil
	}
	if failure != "" {
		m.status = failure
		cmd := m.showTemporaryNotice("GAMES REFRESH FAILED")
		return m, cmd
	}
	cmd := m.showTemporaryNotice("GAMES REFRESHED")
	return m, cmd
}

func (m *Model) applyGameMetadata(msg gameMetadataLoadedMsg) {
	if msg.generation != m.gameMetadataGeneration || m.demo || msg.err != nil {
		return
	}
	selected, ok := m.selected()
	m.games = append([]library.Game(nil), m.games...)
	for i := range m.games {
		m.games[i].PCMetadata = nil
		if r, found := msg.records[m.games[i].ID]; found {
			var year string
			if r.Year != 0 {
				year = strconv.Itoa(r.Year)
			}
			m.games[i].PCMetadata = &library.PCMetadata{
				CatalogID: r.ID, Year: year, Developer: strings.Join(r.Developers, " · "), Genre: strings.Join(r.Genres, " · "),
				Mode: metadataMode(r.Modes), Description: r.Description,
			}
		}
	}
	if m.source != library.SourceArcade {
		if ok {
			for i, g := range m.filtered() {
				if g.ID == selected.ID {
					m.cursor = i
					return
				}
			}
		}
		m.normalizeCursor()
	}
}

func metadataMode(modes []string) string {
	var local, online, multi, single string
	for _, v := range modes {
		switch v {
		case "local-coop":
			local = "Local co-op"
		case "local-multiplayer":
			if local == "" {
				local = "Local multiplayer"
			}
		case "online-coop":
			online = "Online co-op"
		case "online-multiplayer":
			if online == "" {
				online = "Online multiplayer"
			}
		case "multiplayer":
			multi = "Multiplayer"
		case "single":
			single = "Single-player"
		}
	}
	if local != "" && online != "" {
		return local + " · " + online
	}
	if local != "" {
		return local
	}
	if online != "" {
		return online
	}
	if multi != "" {
		return multi
	}
	return single
}

func gameMetadataRequest(g config.GameConfig) gm.Request {
	req := gm.Request{Key: "game:" + g.ID}
	override := strings.TrimSpace(g.MetadataRef)
	if override == "none" {
		req.Ref = "none"
		return req
	}
	// Reuse the launch-identity normalization already used by import dedup.
	if key := gameImportKey(g); strings.HasPrefix(key, steamURIPrefix) && steamAppID(strings.TrimPrefix(key, steamURIPrefix)) {
		req.Ref = "steam:" + strings.TrimPrefix(key, steamURIPrefix)
		return req
	}
	if ref := localGOGRef(g); ref != "" {
		req.Ref = ref
		if override == "" && gm.ValidRef(ref) && meaningfulMetadataTitle(g.Name) {
			req.Title = g.Name
			req.AllowMissingRefTitle = true
		}
		return req
	}
	// Explicit invalid/unresolved references fail closed, rather than choosing
	// an unrelated game by title.
	if override != "" {
		req.Ref = override
		return req
	}
	if metadataTitleAllowed(g) {
		req.Title = g.Name
	}
	return req
}

func meaningfulMetadataTitle(title string) bool {
	switch gm.NormalizeTitle(title) {
	case "", "game", "game.exe", "start", "start.sh", "launch", "launcher", "run", "play", "setup", "config", "steam", "unknown":
		return false
	}
	return true
}

func metadataTitleAllowed(g config.GameConfig) bool {
	if !meaningfulMetadataTitle(g.Name) {
		return false
	}
	name := gm.NormalizeTitle(g.Name)
	if isDesktopGameLaunch(g.Command, g.Args) {
		return true
	}
	if len(g.Args) != 0 || strings.Contains(g.Command, "://") {
		return false
	}
	if strings.EqualFold(filepath.Ext(g.Command), ".lnk") {
		return true
	}
	// A user-supplied name distinct from the executable basename is title
	// evidence. A bare filename alone is not; require the containing folder
	// to corroborate it. Arbitrary custom arguments are never title-matched.
	file := filepath.Base(g.Command)
	stem := strings.TrimSuffix(file, filepath.Ext(file))
	if name != gm.NormalizeTitle(stem) && name != gm.NormalizeTitle(file) {
		return true
	}
	if filepath.IsAbs(g.Command) && name == gm.NormalizeTitle(filepath.Base(filepath.Dir(g.Command))) {
		return true
	}
	return false
}

// GOG Windows manifest identity, not an importer or a launcher. Inspect
// at most three ancestors of a direct absolute target, and only accept a
// single base product whose primary file task resolves to that exact target.
func localGOGRef(g config.GameConfig) string {
	if !filepath.IsAbs(g.Command) || len(g.Args) != 0 {
		return ""
	}
	target, err := filepath.EvalSymlinks(g.Command)
	if err != nil {
		return ""
	}
	if st, e := os.Stat(target); e != nil || !st.Mode().IsRegular() {
		return ""
	}
	dir := filepath.Dir(g.Command)
	match := ""
	for depth := 0; depth < 3; depth++ {
		ref, ambiguous := gogRefInDir(dir, target)
		if ambiguous {
			// Conflicting verified manifests must not turn into a title match.
			return "ambiguous-gog"
		}
		if ref != "" {
			if match != "" && match != ref {
				return "ambiguous-gog"
			}
			match = ref
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return match
}

type gogInfo struct {
	GameID     string `json:"gameId"`
	RootGameID string `json:"rootGameId"`
	PlayTasks  []struct {
		IsPrimary bool   `json:"isPrimary"`
		Path      string `json:"path"`
		Type      string `json:"type"`
	} `json:"playTasks"`
}

func gogRefInDir(dir, target string) (string, bool) {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", false
	}
	f, err := os.Open(dir)
	if err != nil {
		return "", false
	}
	defer f.Close()
	entries, err := f.ReadDir(1025)
	if err != nil && err != io.EOF {
		return "", false
	}
	if len(entries) > 1024 {
		// A busy directory is outside the bounded discovery scope, not
		// evidence of conflicting GOG product identities. Do not match
		// any partial results from this directory.
		return "", false
	}
	match := ""
	for _, entry := range entries {
		filename := entry.Name()
		if !strings.HasPrefix(filename, "goggame-") || !strings.HasSuffix(filename, ".info") || !entry.Type().IsRegular() {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(filename, "goggame-"), ".info")
		if !gm.ValidRef("gog:" + id) {
			continue
		}
		st, e := entry.Info()
		if e != nil || st.Size() > 256*1024 {
			continue
		}
		manifest, e := os.Open(filepath.Join(dir, filename))
		if e != nil {
			continue
		}
		data, e := io.ReadAll(io.LimitReader(manifest, 256*1024+1))
		manifest.Close()
		if e != nil || len(data) > 256*1024 {
			continue
		}
		var info gogInfo
		if json.Unmarshal(data, &info) != nil || info.GameID != id || info.RootGameID != id {
			continue
		}
		for _, task := range info.PlayTasks {
			if !task.IsPrimary || task.Path == "" || !(task.Type == "FileTask" || task.Type == "File") {
				continue
			}
			path := filepath.FromSlash(strings.ReplaceAll(task.Path, "\\", "/"))
			if !filepath.IsLocal(path) {
				continue
			}
			resolved, e := filepath.EvalSymlinks(filepath.Join(root, path))
			if e != nil {
				continue
			}
			rel, e := filepath.Rel(root, resolved)
			if e != nil || !filepath.IsLocal(rel) || importPathKey(resolved) != importPathKey(target) {
				continue
			}
			ref := "gog:" + id
			if match != "" && match != ref {
				return "", true
			}
			match = ref
		}
	}
	return match, false
}

func pcMetadataSearch(g library.Game) string {
	if g.Source != library.SourceGames || g.PCMetadata == nil {
		return ""
	}
	p := g.PCMetadata
	return fmt.Sprintf(" %s %s %s %s", p.Year, p.Developer, p.Genre, p.Mode)
}

// Metadata uses only spare cells; it never participates in the main art
// width/height decision. The title/status and full original art win.
func pcMetadataDetailLines(p *library.PCMetadata, width, budget int) []string {
	if p == nil || width < 1 || budget < 1 {
		return nil
	}
	var lines []string
	for _, pair := range [][]string{{p.Year, p.Developer}, {p.Genre, p.Mode}} {
		var parts []string
		for _, v := range pair {
			if v != "" {
				parts = append(parts, v)
			}
		}
		if len(parts) > 0 && len(lines) < budget {
			wrapped := strings.Split(ansi.Wrap(strings.Join(parts, " · "), width, ""), "\n")
			if len(wrapped) <= budget-len(lines) {
				lines = append(lines, wrapped...)
			}
		}
	}
	if p.Description != "" && budget-len(lines) >= 2 {
		desc := strings.Split(ansi.Wrap(p.Description, width, ""), "\n")
		if len(desc)+1 <= budget-len(lines) {
			lines = append(lines, "")
			lines = append(lines, desc...)
		}
	}
	return lines
}
