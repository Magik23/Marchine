package ui

import (
	"strings"
	"testing"

	"github.com/magik23/marchine/internal/config"
	gm "github.com/magik23/marchine/internal/gamemetadata"
	"github.com/magik23/marchine/internal/library"
)

func TestPCPrimaryCategory(t *testing.T) {
	for _, tc := range []struct {
		r    gm.Record
		want string
	}{
		{gm.Record{Genres: []string{"Action", "RPG"}, Tags: []string{"FPS", "Horror"}}, "RPG"},
		{gm.Record{Genres: []string{"Action"}, Tags: []string{"Horror", "Shoot ’Em Up", "Shooter"}}, "SHMUPS"},
		{gm.Record{Genres: []string{"Action"}, Tags: []string{"Run and Gun", "Shoot 'Em Up"}}, "RUN&GUN"},
		{gm.Record{Genres: []string{"Action"}, Tags: []string{"Beat 'em up", "2D Fighter", "Fighting"}}, "BEAT'EM UP"},
		{gm.Record{Genres: []string{"Action"}, Tags: []string{"Pinball", "Horror"}}, "PINBALL"},
		{gm.Record{Genres: []string{"Adventure"}, Tags: []string{"Arcade", "Shoot 'Em Up"}}, "SHMUPS"},
		{gm.Record{Tags: []string{"Bullet Hell", "Bullet Heaven"}}, ""},
		{gm.Record{Genres: []string{"Shmup"}}, "SHMUPS"},
		{gm.Record{Description: "Gameplay and themes: Bullet Hell."}, ""},
		{gm.Record{Description: "A horror shooter"}, ""},
		{gm.Record{Tags: []string{"Arcade"}, Description: "Gameplay and themes: Pinball."}, ""},
		{gm.Record{Description: "Gameplay and themes: Shoot 'Em Up, 2D."}, "SHMUPS"},
		{gm.Record{ID: "steam:598550", Tags: []string{"Shoot 'Em Up", "Shooter", "Platformer"}}, "RUN&GUN"},
		{gm.Record{ID: "steam:1342240", Tags: []string{"Shooter", "Pinball"}}, "BALL & PADDLE"},
	} {
		if got := classifyPC(tc.r); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.r, got, tc.want)
		}
	}
}

func TestPCManualCategoryCompatibility(t *testing.T) {
	for _, v := range []string{"ALL", "ACTION, UNCATEGORIZED", "unknown", "ACTION,", "ACTION, RPG"} {
		if _, ok := parsePCCategory(v); ok {
			t.Fatalf("editor accepted %q", v)
		}
	}
	for _, tc := range []struct {
		input, want string
		valid       bool
	}{
		{" action, RPG, action ", "ACTION", true},
		{" RPG, ACTION ", "RPG", true},
		{"ACTION, UNCATEGORIZED", uncategorized, false},
		{"ACTION, typo", uncategorized, false},
		{"", "", true},
		{" uncategorized ", uncategorized, true},
	} {
		if got, ok := storedPCCategory(tc.input); got != tc.want || ok != tc.valid {
			t.Fatalf("%q: %q %t", tc.input, got, ok)
		}
	}
}

func TestPCCategoryFilteringAndRefresh(t *testing.T) {
	m := Model{source: library.SourceGames, cfg: config.Default()}
	m.cfg.Games = []config.GameConfig{{ID: "a", Categories: "PINBALL"}, {ID: "b"}, {ID: "c"}}
	m.games = []library.Game{{ID: "game:a", Name: "A", Category: "PINBALL"}, {ID: "game:b", Name: "B"}, {ID: "game:c", Name: "C"}}
	m.applyGameMetadata(gameMetadataLoadedMsg{records: map[string]gm.Record{"game:a": {Genres: []string{"Action"}}, "game:b": {Genres: []string{"Action", "RPG"}}}})
	if m.games[0].Category != "PINBALL" || m.games[1].Category != "RPG" {
		t.Fatal("override or primary lost")
	}
	counts := m.pcCategoryCounts()
	if counts[filterAll] != 3 || counts["ACTION"] != 0 || counts["RPG"] != 1 || counts[uncategorized] != 1 {
		t.Fatal(counts)
	}
	m.filter = filterArcade
	m.pcFilter = "RPG"
	if len(m.filtered()) != 1 || m.filtered()[0].ID != "game:b" {
		t.Fatal("filter failed")
	}
	m.search = "no-such-game"
	if len(m.filtered()) != 0 {
		t.Fatal("search escaped category")
	}
	m.search = ""
	m.openCategories()
	if m.screen != screenCategories {
		t.Fatal("categories not opened")
	}
	m.categoryCursor = 0
	next, _ := m.updateCategories(actionKey("confirm"))
	m = next.(Model)
	if !m.cfg.Arcade.HideJunk || len(m.filtered()) != 3 {
		t.Fatal("ALL changed arcade scope or failed")
	}
	m.source = library.SourcePlaylists
	m.screen = screenLibrary
	m.openCategories()
	if m.screen != screenLibrary {
		t.Fatal("playlist categories opened")
	}
}

func TestPCPrimaryDetailAndManualOnly(t *testing.T) {
	g := library.Game{Source: library.SourceGames, Category: "SHMUPS", PCMetadata: &library.PCMetadata{Genre: "Action · Horror", Mode: "Single-player", Description: "Gameplay and themes: Bullet Hell, Pixel Graphics."}}
	got := strings.Join(pcMetadataDetailLines(g, 80, 8), "\n")
	if !strings.Contains(got, "SHMUPS · Single-player") || strings.Contains(got, "Action · Horror") || !strings.Contains(got, "Bullet Hell") {
		t.Fatalf("detail disagrees with category: %s", got)
	}
	g.PCMetadata = nil
	if got := strings.Join(pcMetadataDetailLines(g, 80, 8), ""); got != "SHMUPS" {
		t.Fatal("manual category without metadata omitted:", got)
	}
}

// A compact gold set from actual catalogue records, not fabricated tags.
func TestEmbeddedPCPrimaryCategories(t *testing.T) {
	want := map[string]string{
		"steam:1405500": "SHMUPS", "steam:2235020": "RUN&GUN", "steam:2400350": "RUN&GUN",
		"steam:2023180": "RUN&GUN", "steam:2022920": "RUN&GUN", "steam:985890": "BEAT'EM UP",
		"steam:422510": "PINBALL", "steam:871200": "FIGHTING", "steam:1058830": "RHYTHM",
		"steam:1342240": "BALL & PADDLE", "steam:1375400": "PLATFORM", "steam:598550": "RUN&GUN",
		"steam:252010": "PLATFORM", "steam:2542120": "PLATFORM",
	}
	var requests []gm.Request
	for id := range want {
		requests = append(requests, gm.Request{Key: id, Ref: id})
	}
	records, err := gm.ResolveEmbedded(requests)
	if err != nil {
		t.Fatal(err)
	}
	for id, category := range want {
		r, ok := records[id]
		if !ok || classifyPC(r) != category {
			t.Errorf("%s: matched=%t category=%q want %q", id, ok, classifyPC(r), category)
		}
	}
}

func TestArcadeUncategorizedRespectsScope(t *testing.T) {
	m := Model{source: library.SourceArcade, cfg: config.Default()}
	m.arcade = []library.Game{
		{ID: "mame:a", Category: uncategorized, Source: library.SourceArcade},
		{ID: "mame:b", Category: uncategorized, Source: library.SourceArcade, NonArcade: true},
		{ID: "mame:c", Category: "SHMUPS", Source: library.SourceArcade},
	}
	m.filter = uncategorized
	m.cfg.Arcade.HideJunk = true
	if got := m.filtered(); len(got) != 1 || got[0].ID != "mame:a" {
		t.Fatalf("unknown scope mismatch: %+v", got)
	}
	if !strings.Contains(strings.Join(m.filters(), "|"), uncategorized) {
		t.Fatal("unknown filter not reachable")
	}
	m.cfg.Arcade.HideJunk = false
	if got := m.filtered(); len(got) != 2 {
		t.Fatalf("ALL scope lost unknown games: %+v", got)
	}
}
