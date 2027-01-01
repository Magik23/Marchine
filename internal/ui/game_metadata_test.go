package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	gm "github.com/magik23/marchine/internal/gamemetadata"
	"github.com/magik23/marchine/internal/library"
)

func TestGameMetadataAsyncAndPlaylist(t *testing.T) {
	cfg := config.Default()
	cfg.Arcade.Enabled = false
	cfg.StartupSource = "games"
	cfg.Games = []config.GameConfig{{ID: "a", Name: "My custom name", Command: "steam://rungameid/1091500"}, {ID: "b", Name: "No metadata", Command: "steam://rungameid/999999"}, {ID: "c", Name: "Opt out", Command: "steam://rungameid/1091500", MetadataRef: "none"}}
	cfg.Playlists = []config.PlaylistConfig{{Name: "P", Items: []config.PlaylistItem{{ID: "game:a", Name: "My custom name"}}}}
	m := NewModel(cfg, t.TempDir()+"/config.toml", false, false)
	before := m.games[0].PCMetadata
	if before != nil {
		t.Fatal("metadata synchronously loaded")
	}
	msg := m.gameMetadataCmd()().(gameMetadataLoadedMsg)
	n, _ := m.Update(msg)
	m = n.(Model)
	var a library.Game
	for _, g := range m.games {
		if g.ID == "game:a" {
			a = g
		} else if g.PCMetadata != nil {
			t.Fatalf("unexpected metadata %+v", g)
		}
	}
	if a.Name != "My custom name" || a.Command != "steam://rungameid/1091500" || a.PCMetadata == nil || a.PCMetadata.Year != "2020" {
		t.Fatalf("bad match %+v", a)
	}
	m.search = "action rpg"
	if got := m.filtered(); len(got) != 1 || got[0].ID != "game:a" {
		t.Fatalf("search %+v", got)
	}
	m.search = ""
	m.source = library.SourcePlaylists
	m.playlistIndex = 0
	if g := m.playlistGames(); len(g) != 1 || g[0].PCMetadata == nil {
		t.Fatal("playlist missing metadata")
	}
	m.reloadGames()
	m.applyGameMetadata(msg)
	for _, g := range m.games {
		if g.PCMetadata != nil {
			t.Fatal("stale generation applied")
		}
	}
}
func TestGameMetadataGOGPrimaryTask(t *testing.T) {
	// All five scanned ancestors stay inside the fixture.
	dir := filepath.Join(t.TempDir(), "a", "b", "c", "install", "bin")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "game.exe")
	if err := os.WriteFile(target, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(dir, "goggame-1452686647.info")
	write := func(root, task string) {
		var obj = map[string]any{"gameId": "1452686647", "rootGameId": root, "playTasks": []map[string]any{{"isPrimary": true, "type": "FileTask", "path": task}}}
		b, _ := json.Marshal(obj)
		if err := os.WriteFile(manifest, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	g := config.GameConfig{ID: "a", Name: "Unrelated display name", Command: target}
	write("1452686647", "game.exe")
	if req := gameMetadataRequest(g); req.Ref != "gog:1452686647" {
		t.Fatalf("got %+v", req)
	}
	write("123", "game.exe")
	if ref := localGOGIdentity(g, gameMetadataTarget(g)).Ref; ref != "" {
		t.Fatalf("unexpected reference for DLC: %q", ref)
	}
	write("1452686647", "../game.exe")
	if ref := localGOGIdentity(g, gameMetadataTarget(g)).Ref; ref != "" {
		t.Fatalf("unexpected reference for traversal: %q", ref)
	}
}

func TestGameMetadataGOGCrowdedAncestor(t *testing.T) {
	root := t.TempDir()
	parent := filepath.Join(root, "crowded")
	dir := filepath.Join(parent, "install")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	// Model a busy Windows shared parent directory without depending on the host.
	for i := range 1025 {
		if err := os.WriteFile(filepath.Join(parent, fmt.Sprintf("file-%04d", i)), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(dir, "game.exe")
	if err := os.WriteFile(target, nil, 0600); err != nil {
		t.Fatal(err)
	}
	game := config.GameConfig{ID: "a", Name: "Samorost 3", Command: target}
	if req := gameMetadataRequest(game); req.Ref != "" || req.Title != "Samorost 3" {
		t.Fatalf("oversized unrelated ancestor blocked ordinary title evidence: %+v", req)
	}
	write := func(id string) {
		t.Helper()
		data, err := json.Marshal(map[string]any{"gameId": id, "rootGameId": id,
			"playTasks": []map[string]any{{"isPrimary": true, "type": "FileTask", "path": "game.exe"}}})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "goggame-"+id+".info"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("1452686647")
	if req := gameMetadataRequest(game); req.Ref != "gog:1452686647" || req.Title != "Samorost 3" || !req.AllowMissingRefTitle {
		t.Fatalf("verified local manifest not recognized: %+v", req)
	}
	write("123456789")
	if req := gameMetadataRequest(game); req.Ref != "ambiguous-gog" || req.Title != "" {
		t.Fatalf("conflicting verified IDs did not fail closed: %+v", req)
	}
}

func TestGameMetadataConservativeRequest(t *testing.T) {
	for _, g := range []config.GameConfig{
		{Name: "game", Command: "game.exe"},
		{Name: "Celeste", Command: "Celeste.exe"},
		{Name: "Jazz Jackrabbit 2", Command: "emulator", Args: []string{"file.rom"}},
		{Name: "Cyberpunk 2077", Command: "steam://rungameid/99999"},
	} {
		req := gameMetadataRequest(g)
		if req.Title != "" {
			t.Fatalf("unsafe fallback %+v", req)
		}
	}
	g := config.GameConfig{Name: "Different title", Command: "exe", MetadataRef: "wikidata:Q16267625"}
	if req := gameMetadataRequest(g); req.Ref != "wikidata:Q16267625" {
		t.Fatalf("%+v", req)
	}
}
func TestPCMetadataResponsiveArtwork(t *testing.T) {
	cfg := config.Default()
	cfg.Arcade.Enabled = false
	cfg.StartupSource = "games"
	m := NewModel(cfg, "", false, true)
	m.source = library.SourceGames
	base := library.Game{ID: "game:x", Name: "Cyberpunk 2077", Source: library.SourceGames, Command: "steam://rungameid/1091500"}
	enhanced := base
	enhanced.PCMetadata = &library.PCMetadata{CatalogID: "Q3182559", Year: "2020", Developer: "CD Projekt RED", Genre: "Action RPG", Mode: "Multiplayer", Description: strings.Repeat("Explore the city. ", 10)}
	artCount := func(s string) int {
		rows := 0
		for _, line := range strings.Split(ansi.Strip(s), "\n") {
			for _, a := range fightstickPlainLines() {
				if strings.Contains(line, a) {
					rows++
					break
				}
			}
		}
		return rows
	}
	for _, w := range []int{80, 124, 150, 237} {
		for h := 34; h <= 79; h++ {
			m.width, m.height = w, h
			m.games = []library.Game{base}
			s := m.viewWithTopGutter(0).Content
			m.games = []library.Game{enhanced}
			v := m.viewWithTopGutter(0).Content
			if lipgloss.Width(v) != w || lipgloss.Height(v) != h || artCount(s) != artCount(v) {
				t.Fatalf("%dx%d unstable art or layout %d/%d", w, h, artCount(s), artCount(v))
			}
		}
	}
	m.width, m.height = 150, 79
	if v := ansi.Strip(m.viewWithTopGutter(0).Content); !strings.Contains(v, "2020 · CD Projekt RED") || !strings.Contains(v, "Explore the city.") {
		t.Fatalf("metadata missing: %s", v)
	}
}
func TestMetadataModeDoesNotInventLocal(t *testing.T) {
	if v := metadataMode([]string{"multiplayer", "single"}); v != "Multiplayer" {
		t.Fatal(v)
	}
	if v := metadataMode([]string{"local-coop", "local-multiplayer"}); v != "Local co-op" {
		t.Fatal(v)
	}
	m := Model{gameMetadataGeneration: 2}
	m.applyGameMetadata(gameMetadataLoadedMsg{generation: 1, records: map[string]gm.Record{"a": {ID: "Q1"}}})
}

func TestMetadataReferenceSurvivesNameEditButNotTargetEdit(t *testing.T) {
	cfg := config.Default()
	cfg.Arcade.Enabled = false
	cfg.Games = []config.GameConfig{{ID: "a", Name: "Original", Command: "original.exe", MetadataRef: "wikidata:Q16267625"}, {ID: "b", Name: "Opt out", Command: "other.exe", MetadataRef: "none"}}
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	m := NewModel(cfg, path, false, false)
	edit := func(index int, name, target, want string) {
		t.Helper()
		m.gameIndex = index
		m.gameDraft = m.cfg.Games[index]
		m.gameDraft.Name = name
		m.gameDraft.Command = target
		if m.saveConfiguredGame() == nil {
			t.Fatal(m.status)
		}
		got, err := config.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if got.Games[index].MetadataRef != want || got.Games[index].ID != cfg.Games[index].ID || got.Games[index].Command != target {
			t.Fatalf("unexpected configuration %+v", got.Games[index])
		}
	}
	edit(0, "Renamed", "original.exe", "wikidata:Q16267625")
	edit(0, "Renamed", "different.exe", "")
	edit(1, "Opt out renamed", "different2.exe", "none")
}

func TestMetadataDescriptionPrefersEditorialText(t *testing.T) {
	record := gm.Record{Tags: []string{"2D", "Arcade", "Shooter", "Pixel Graphics", "Fantasy", "Space", "Fighting"}}
	want := "Gameplay and themes: 2D, Arcade, Shooter, Pixel Graphics, Fantasy, Space."
	if got := metadataDescription(record); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	record.Description = "An original synopsis."
	if got := metadataDescription(record); got != record.Description {
		t.Fatalf("editorial description ignored: %q", got)
	}
	if got := metadataDescription(gm.Record{}); got != "" {
		t.Fatalf("unexpected empty-record text: %q", got)
	}
}

func TestGameMetadataGOGManifestCanonicalTitleAndBypass(t *testing.T) {
	root := filepath.Join(t.TempDir(), "a", "b", "c", "Fire Shark")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	launcher, game := filepath.Join(root, "launcher.exe"), filepath.Join(root, "actual.exe")
	for _, file := range []string{launcher, game} {
		if err := os.WriteFile(file, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	manifest := func(id, name, args string) {
		t.Helper()
		data, _ := json.Marshal(map[string]any{"gameId": id, "rootGameId": id, "name": name,
			"playTasks": []map[string]any{{"type": "FileTask", "isPrimary": true, "path": "launcher.exe", "arguments": args}}})
		if err := os.WriteFile(filepath.Join(root, "goggame-"+id+".info"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	manifest("100", "Fire Shark", "")
	g := config.GameConfig{ID: "a", Name: "FireShark", Command: game}
	if req := gameMetadataRequest(g); req.Ref != "gog:100" || req.Title != "Fire Shark" || !req.AllowMissingRefTitle {
		t.Fatalf("launcher bypass not recognized: %+v", req)
	}
	g.Name = "Fire Shark 2"
	if req := gameMetadataRequest(g); req.Ref != "" {
		t.Fatalf("wrong sequel associated: %+v", req)
	}
	g.Command = launcher
	if req := gameMetadataRequest(g); req.Ref != "gog:100" || req.Title != "Fire Shark" {
		t.Fatalf("primary task not recognized: %+v", req)
	}
	manifest("100", "Fire Shark", "-different")
	g.Name = "FireShark"
	if req := gameMetadataRequest(g); req.Ref != "" {
		t.Fatalf("mismatched primary-task arguments accepted: %+v", req)
	}
	manifest("100", "Fire Shark", "")
	manifest("200", "Another Game", "")
	g.Command = game
	if req := gameMetadataRequest(g); req.Ref != "ambiguous-gog" || req.Title != "" {
		t.Fatalf("multi-product alternate accepted: %+v", req)
	}
}

func TestMetadataFolderCorroboration(t *testing.T) {
	target := metadataTarget{path: filepath.Join(t.TempDir(), "Out Zone", "bin", "game.exe"), shortcut: true}
	if got := metadataFolderTitle("OutZone", target); got != "Out Zone" {
		t.Fatalf("could not recover exact folder title: %q", got)
	}
	if got := metadataFolderTitle("OutZone 2", target); got != "" {
		t.Fatalf("wrong edition: %q", got)
	}
	target.args = "--unrelated"
	if got := metadataFolderTitle("OutZone", target); got != "" {
		t.Fatalf("argument-bearing shortcut used: %q", got)
	}
}

func TestPCMetadataTruncatedDescription(t *testing.T) {
	p := &library.PCMetadata{Year: "2024", Description: strings.Repeat("Explore the city. ", 20)}
	lines := pcMetadataDetailLines(library.Game{PCMetadata: p}, 24, 4)
	if len(lines) != 4 || lines[0] != "2024" || lines[1] != "" || !strings.HasSuffix(lines[3], "…") {
		t.Fatalf("unexpected lines: %q", lines)
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > 24 {
			t.Fatalf("over-wide line %q", line)
		}
	}
}
