package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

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
		m.setStatus("READY")
	}
	if !manual {
		return m, nil
	}
	if failure != "" {
		m.setStatus(failure)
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
	previous := m.filters()
	highlighted := previous[min(max(0, m.categoryCursor), len(previous)-1)]
	overrides := make(map[string]string, len(m.cfg.Games))
	for _, g := range m.cfg.Games {
		overrides["game:"+g.ID] = g.Categories
	}
	m.games = append([]library.Game(nil), m.games...)
	for i := range m.games {
		m.games[i].PCMetadata = nil
		category, valid := storedPCCategory(overrides[m.games[i].ID])
		m.games[i].Category = category
		if r, found := msg.records[m.games[i].ID]; found {
			if valid && category == "" {
				m.games[i].Category = classifyPC(r)
			}
			var year string
			if r.Year != 0 {
				year = strconv.Itoa(r.Year)
			}
			m.games[i].PCMetadata = &library.PCMetadata{
				CatalogID: r.ID, Year: year, Developer: strings.Join(r.Developers, " · "), Genre: strings.Join(r.Genres, " · "),
				Mode: metadataMode(r.Modes), Description: metadataDescription(r),
			}
		}
	}
	if m.source == library.SourceGames {
		if m.pcFilter != "" && m.pcFilter != filterAll && m.pcCategoryCounts()[m.pcFilter] == 0 {
			m.pcFilter = filterAll
		}
		m.categoryCursor = 0
		for i, c := range m.filters() {
			if c == highlighted {
				m.categoryCursor = i
				break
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

// A real summary takes precedence. Structured gameplay tags can still provide
// the familiar restrained detail text when no reviewed description is available.
func metadataDescription(r gm.Record) string {
	if r.Description != "" {
		return r.Description
	}
	const prefix = "Gameplay and themes: "
	var tags []string
	for _, tag := range r.Tags {
		if len(tags) == 6 {
			break
		}
		candidate := append(tags, tag)
		if utf8.RuneCountInString(prefix+strings.Join(candidate, ", ")+".") > 220 {
			break
		}
		tags = candidate
	}
	if len(tags) == 0 {
		return ""
	}
	return prefix + strings.Join(tags, ", ") + "."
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
	target := gameMetadataTarget(g)
	if identity := localGOGIdentity(g, target); identity.Ref != "" {
		req.Ref = identity.Ref
		if override == "" && gm.ValidRef(identity.Ref) {
			// The installed product title is stronger evidence than a custom
			// launch label (which may deliberately omit spaces or punctuation).
			title := identity.Title
			if !meaningfulMetadataTitle(title) {
				title = g.Name
			}
			if meaningfulMetadataTitle(title) {
				req.Title = title
				req.AllowMissingRefTitle = true
			}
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
		// A resolved local shortcut can corroborate the spelling of its
		// display title through the actual install folder. This is an exact
		// alternate title, not a catalogue-wide punctuation/fuzzy lookup.
		req.FallbackTitle = metadataFolderTitle(g.Name, target)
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

// metadataTarget is read-only launch evidence. Never change the command used
// by the launcher: a user's custom shortcut may intentionally bypass Galaxy.
type metadataTarget struct {
	path, args string
	shortcut   bool
}

func gameMetadataTarget(g config.GameConfig) metadataTarget {
	if len(g.Args) != 0 || !metadataLocalPath(g.Command) {
		return metadataTarget{}
	}
	path, args := g.Command, ""
	shortcut := strings.EqualFold(filepath.Ext(path), ".lnk")
	if shortcut {
		var ok bool
		path, args, ok = metadataShortcutTarget(path)
		if !ok {
			return metadataTarget{}
		}
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil || !metadataLocalPath(target) {
		return metadataTarget{}
	}
	if st, e := os.Stat(target); e != nil || !st.Mode().IsRegular() {
		return metadataTarget{}
	}
	return metadataTarget{path: target, args: strings.TrimSpace(args), shortcut: shortcut}
}

// This comparison is ONLY for corroborating two pieces of local evidence.
// Preserve all letters, digits, edition words and significant punctuation.
// The catalogue still uses exact normalized titles/aliases and refuses
// collisions; this never becomes a broad fuzzy catalogue search.
func metadataLabelKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsSpace(r), r == '-', r == '–', r == '—', r == ':', r == '_', r == '™', r == '®':
			continue
		case r == '’' || r == '‘':
			b.WriteRune('\'')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func metadataFolderTitle(name string, target metadataTarget) string {
	if !target.shortcut || target.args != "" || !strings.EqualFold(filepath.Ext(target.path), ".exe") {
		return ""
	}
	key := metadataLabelKey(name)
	if key == "" || !meaningfulMetadataTitle(name) {
		return ""
	}
	match := ""
	dir := filepath.Dir(target.path)
	for depth := 0; depth < 3; depth++ {
		title := filepath.Base(dir)
		if meaningfulMetadataTitle(title) && metadataLabelKey(title) == key &&
			gm.NormalizeTitle(title) != gm.NormalizeTitle(name) {
			if match != "" && gm.NormalizeTitle(match) != gm.NormalizeTitle(title) {
				return ""
			}
			match = title
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return match
}

type gogIdentity struct {
	Ref, Title string
}

// Inspect at most five ancestors of a direct, existing local target. Prefer
// the exact primary task (including its stored arguments). For a bypassed
// launcher, require an argument-free EXE inside a single base-product root,
// an existing primary file task there, and a corroborating product title.
func localGOGIdentity(g config.GameConfig, target metadataTarget) gogIdentity {
	if target.path == "" {
		return gogIdentity{}
	}
	dir := filepath.Dir(target.path)
	var match gogIdentity
	for depth := 0; depth < 5; depth++ {
		identity, ambiguous := gogIdentityInDir(dir, target, g.Name)
		if ambiguous {
			return gogIdentity{Ref: "ambiguous-gog"}
		}
		if identity.Ref != "" {
			if match.Ref != "" && (match.Ref != identity.Ref ||
				(match.Title != "" && identity.Title != "" && gm.NormalizeTitle(match.Title) != gm.NormalizeTitle(identity.Title))) {
				return gogIdentity{Ref: "ambiguous-gog"}
			}
			if match.Ref == "" || match.Title == "" {
				match = identity
			}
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
	Name       string `json:"name"`
	PlayTasks  []struct {
		IsPrimary bool   `json:"isPrimary"`
		Path      string `json:"path"`
		Type      string `json:"type"`
		Arguments string `json:"arguments"`
	} `json:"playTasks"`
}

func gogIdentityInDir(dir string, target metadataTarget, label string) (gogIdentity, bool) {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil || !metadataLocalPath(root) {
		return gogIdentity{}, false
	}
	rel, err := filepath.Rel(root, target.path)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return gogIdentity{}, false
	}
	f, err := os.Open(dir)
	if err != nil {
		return gogIdentity{}, false
	}
	defer f.Close()
	entries, err := f.ReadDir(1025)
	if err != nil && err != io.EOF {
		return gogIdentity{}, false
	}
	if len(entries) > 1024 {
		// Do not decide from partial directory results.
		return gogIdentity{}, false
	}
	var match gogIdentity
	productCount := 0
	alternate := false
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
		if json.Unmarshal([]byte(strings.TrimPrefix(string(data), "\ufeff")), &info) != nil || info.GameID != id || info.RootGameID != id {
			continue
		}
		productCount++
		title := strings.TrimSpace(info.Name)
		if utf8.RuneCountInString(title) > 240 || strings.IndexFunc(title, func(r rune) bool {
			return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
		}) >= 0 {
			title = ""
		}
		exact, primaryExists, sameTarget := false, false, false
		for _, task := range info.PlayTasks {
			if !task.IsPrimary || task.Path == "" || !(task.Type == "FileTask" || task.Type == "File") {
				continue
			}
			path := filepath.FromSlash(strings.ReplaceAll(task.Path, "\\", "/"))
			if !filepath.IsLocal(path) {
				continue
			}
			resolved, e := filepath.EvalSymlinks(filepath.Join(root, path))
			if e != nil || !metadataLocalPath(resolved) {
				continue
			}
			rel, e := filepath.Rel(root, resolved)
			if e != nil || !filepath.IsLocal(rel) || rel == "." {
				continue
			}
			if st, e := os.Stat(resolved); e != nil || !st.Mode().IsRegular() {
				continue
			}
			primaryExists = true
			if importPathKey(resolved) == importPathKey(target.path) {
				sameTarget = true
				if strings.TrimSpace(task.Arguments) == target.args {
					exact = true
				}
			}
		}
		// Even inside the right folder, a different launch target is not
		// sufficient alone. Corroborate the user's title with the manifest.
		// Do not infer any product from a mismatched argument-bearing task.
		// An alternate may be the actual game executable rather than its launcher.
		alt := !sameTarget && primaryExists && target.args == "" &&
			strings.EqualFold(filepath.Ext(target.path), ".exe") &&
			meaningfulMetadataTitle(title) && meaningfulMetadataTitle(label) &&
			metadataLabelKey(title) != "" && metadataLabelKey(title) == metadataLabelKey(label)
		if !exact && !alt {
			continue
		}
		identity := gogIdentity{Ref: "gog:" + id, Title: title}
		if match.Ref != "" && match.Ref != identity.Ref {
			return gogIdentity{}, true
		}
		match, alternate = identity, alt
	}
	if alternate && productCount != 1 {
		return gogIdentity{}, true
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
func pcMetadataDetailLines(g library.Game, width, budget int) []string {
	if width < 1 || budget < 1 {
		return nil
	}
	p := g.PCMetadata
	if p == nil {
		p = &library.PCMetadata{}
	}
	var lines []string
	for _, pair := range [][]string{{p.Year, p.Developer}, {displayCategory(g), p.Mode}} {
		var parts []string
		for _, v := range pair {
			if v != "" {
				parts = append(parts, v)
			}
		}
		if len(parts) > 0 && len(lines) < budget {
			wrapped := strings.Split(ansi.Wrap(strings.Join(parts, " · "), width, ""), "\n")
			if len(wrapped) > budget-len(lines) {
				// A long developer or genre must not hide the whole line.
				lines = append(lines, trim(strings.Join(parts, " · "), width))
			} else {
				lines = append(lines, wrapped...)
			}
		}
	}
	if p.Description != "" && budget-len(lines) >= 2 {
		desc := strings.Split(ansi.Wrap(p.Description, width, ""), "\n")
		available := budget - len(lines) - 1
		if len(desc) > available {
			// Keep the panel/art geometry; use the remaining rows with
			// an honest truncation marker instead of hiding all of the text.
			desc = desc[:available]
			last := len(desc) - 1
			desc[last] = ansi.Truncate(desc[last], max(0, width-1), "") + "…"
		}
		lines = append(lines, "")
		lines = append(lines, desc...)
	}
	return lines
}
