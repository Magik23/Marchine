package ui

import (
	"github.com/magik23/marchine/internal/config"
	gm "github.com/magik23/marchine/internal/gamemetadata"
	"github.com/magik23/marchine/internal/library"
	"slices"
	"testing"
)

func TestPCCategoryClassification(t *testing.T) {
	got := classifyPC(gm.Record{Genres: []string{"Action", "RPG"}, Description: "Gameplay and themes: FPS, Horror, Pixel Graphics."})
	for _, c := range []string{"ACTION", "RPG", "SHOOTER", "HORROR"} {
		if !slices.Contains(got, c) {
			t.Fatalf("missing %s: %v", c, got)
		}
	}
	if len(got) != 4 {
		t.Fatal(got)
	}
	if len(classifyPC(gm.Record{Description: "A horror shooter"})) != 0 {
		t.Fatal("classified arbitrary prose")
	}
	for _, v := range []string{"ALL", "ACTION, UNCATEGORIZED", "unknown", "ACTION,"} {
		if _, ok := parsePCCategories(v); ok {
			t.Fatalf("accepted %q", v)
		}
	}
	if c, ok := parsePCCategories(" action, RPG, action "); !ok || !slices.Equal(c, []string{"ACTION", "RPG"}) {
		t.Fatal(c, ok)
	}
}
func TestPCCategoryFilteringAndRefresh(t *testing.T) {
	m := Model{source: library.SourceGames, cfg: config.Default()}
	m.cfg.Games = []config.GameConfig{{ID: "a", Categories: "PINBALL"}, {ID: "b"}, {ID: "c"}}
	m.games = []library.Game{{ID: "game:a", Name: "A", PCCategories: []string{"PINBALL"}}, {ID: "game:b", Name: "B"}, {ID: "game:c", Name: "C"}}
	m.applyGameMetadata(gameMetadataLoadedMsg{records: map[string]gm.Record{"game:a": {Genres: []string{"Action"}}, "game:b": {Genres: []string{"Action", "RPG"}}}})
	if !slices.Equal(m.games[0].PCCategories, []string{"PINBALL"}) {
		t.Fatal("override lost")
	}
	counts := m.pcCategoryCounts()
	if counts[filterAll] != 3 || counts["ACTION"] != 1 || counts[uncategorized] != 1 {
		t.Fatal(counts)
	}
	m.filter = filterArcade
	m.pcFilter = "ACTION"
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

func TestPCStructuredTagsIndependentOfDescription(t *testing.T) {
	record := gm.Record{
		Genres: []string{"Action"},
		Tags: []string{"2D", "Pixel Graphics", "Arcade", "Fantasy", "Space", "Retro",
			"Shoot ’Em Up", "Run and Gun", "Beat 'em up", "2D Fighter"},
		Description: "An original description without any genre names.",
	}
	got := classifyPC(record)
	for _, category := range []string{"ACTION", "SHMUPS", "RUN&GUN", "BEAT'EM UP", "FIGHTING"} {
		if !slices.Contains(got, category) {
			t.Fatalf("missing %s: %v", category, got)
		}
	}
	if slices.Contains(classifyPC(gm.Record{Tags: []string{"Bullet Hell", "Bullet Heaven"}}), "SHMUPS") {
		t.Fatal("bullet hell/heaven alone classified as shmup")
	}
	if !slices.Contains(classifyPC(gm.Record{Genres: []string{"Shmup"}}), "SHMUPS") {
		t.Fatal("Wikidata Shmup genre omitted")
	}
	if !slices.Contains(classifyPC(gm.Record{Description: "Gameplay and themes: Bullet Hell."}), "SHMUPS") {
		t.Fatal("legacy catalogue changed")
	}
	if got := classifyPC(gm.Record{Tags: []string{"Arcade"}, Description: "Gameplay and themes: Pinball."}); len(got) != 0 {
		t.Fatalf("structured tags must not parse display text: %v", got)
	}
}
