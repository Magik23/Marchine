package gamemetadata

import (
	"bytes"
	"testing"
)

func TestAuditAutomaticMissingGOGFallback(t *testing.T) {
	var pack bytes.Buffer
	records := []Record{
		{ID: "Q1", Title: "Game", Aliases: []string{"Known Alias"}, GOG: []string{"123"}},
		{ID: "Q2", Title: "Ambiguous", GOG: []string{"456"}},
		{ID: "Q3", Title: "Ambiguous", GOG: []string{"456"}},
	}
	if err := WritePack(&pack, Header{Source: "fixture", Status: "pilot"}, records); err != nil {
		t.Fatal(err)
	}
	requests := []Request{
		{Key: "unique", Ref: "gog:999", Title: "Game", AllowMissingRefTitle: true},
		{Key: "alias", Ref: "gog:999", Title: "Known Alias", AllowMissingRefTitle: true},
		{Key: "id", Ref: "gog:123", Title: "Ambiguous", AllowMissingRefTitle: true},
		{Key: "strict", Ref: "gog:999", Title: "Game"},
		{Key: "ambiguous-title", Ref: "gog:999", Title: "Ambiguous", AllowMissingRefTitle: true},
		{Key: "ambiguous-id", Ref: "gog:456", Title: "Game", AllowMissingRefTitle: true},
		{Key: "invalid", Ref: "gog:00", Title: "Game", AllowMissingRefTitle: true},
		{Key: "optout", Ref: "none", Title: "Game", AllowMissingRefTitle: true},
	}
	got, err := Resolve(bytes.NewReader(pack.Bytes()), requests)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got["unique"].ID != "Q1" || got["alias"].ID != "Q1" || got["id"].ID != "Q1" {
		t.Fatalf("unexpected matches: %+v", got)
	}
}
