package gamemetadata

import (
	"bytes"
	"strings"
	"testing"
)

func TestPilotExactAndNoGuess(t *testing.T) {
	got, err := ResolveEmbedded([]Request{
		{Key: "s", Ref: "steam:1361510"}, {Key: "g", Ref: "gog:1452686647"}, {Key: "t", Title: "  JAZZ Jackrabbit 2 "},
		{Key: "i", Ref: "itch:106599"}, {Key: "a", Title: "DDLC"}, {Key: "unknown", Ref: "steam:123", Title: "Cyberpunk 2077"},
		{Key: "edition", Title: "Cyberpunk 2077 Ultimate Edition"}, {Key: "invalid", Ref: "steam:012", Title: "OpenTTD"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for key, id := range map[string]string{"s": "Q105909744", "g": "Q16267625", "t": "Q2002026", "i": "Q42266827", "a": "Q42266827"} {
		if got[key].ID != id {
			t.Errorf("%s = %+v", key, got[key])
		}
	}
	if len(got) != 5 {
		t.Fatalf("unexpected match: %+v", got)
	}
}
func TestAmbiguityAndCorruption(t *testing.T) {
	r := []Record{{ID: "Q1", Title: "Same", Steam: []string{"123"}}, {ID: "Q2", Title: "Same", Steam: []string{"123"}}}
	var b bytes.Buffer
	if err := WritePack(&b, Header{Source: "test", Status: "pilot"}, r); err != nil {
		t.Fatal(err)
	}
	req := []Request{{Key: "a", Title: "Same"}, {Key: "b", Ref: "steam:123"}, {Key: "c", Ref: "wikidata:Q1"}}
	got, err := Resolve(bytes.NewReader(b.Bytes()), req)
	if err != nil || len(got) != 1 || got["c"].ID != "Q1" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := Resolve(bytes.NewReader(b.Bytes()[:b.Len()-5]), req); err == nil {
		t.Fatal("truncated gzip accepted")
	}
	r[0].Description = "bad\x1b[31m"
	if WritePack(&bytes.Buffer{}, Header{Source: "test", Status: "pilot"}, r) == nil {
		t.Fatal("unsafe terminal data accepted")
	}
	r[0].Description = strings.Repeat("a", 221)
	if ValidateRecord(r[0]) == nil {
		t.Fatal("oversize description accepted")
	}
}

func TestWriterRejectsOversizedLine(t *testing.T) {
	record := Record{ID: "Q1", Title: "Large"}
	for range 24 {
		record.Aliases = append(record.Aliases, strings.Repeat("𐀀", 240))
	}
	err := WritePack(&bytes.Buffer{}, Header{Source: "test", Status: "pilot"}, []Record{record})
	if err == nil {
		t.Fatal("writer produced a line too large for the reader")
	}
}

func TestSteamRecordIdentity(t *testing.T) {
	var b bytes.Buffer
	r := Record{ID: "steam:12345", Title: "Example", Steam: []string{"12345"}}
	if err := WritePack(&b, Header{Source: "test", Status: "pilot"}, []Record{r}); err != nil {
		t.Fatal(err)
	}
	got, err := Resolve(bytes.NewReader(b.Bytes()), []Request{{Key: "id", Ref: "steam:12345"}, {Key: "title", Title: "Example"}})
	if err != nil || len(got) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestStructuredTagsRoundTrip(t *testing.T) {
	record := Record{
		ID: "steam:12345", Title: "Example",
		Tags: []string{"Shoot 'Em Up", "Run and Gun"},
		Description: "An original summary.",
	}
	var pack bytes.Buffer
	if err := WritePack(&pack, Header{Source: "test", Status: "pilot"}, []Record{record}); err != nil {
		t.Fatal(err)
	}
	got, err := Resolve(bytes.NewReader(pack.Bytes()), []Request{{Key: "id", Ref: "steam:12345"}})
	if err != nil || len(got["id"].Tags) != 2 || got["id"].Description != record.Description {
		t.Fatalf("tags did not survive round trip: %+v %v", got, err)
	}
	record.Tags = []string{"bad\x1b[31m"}
	if ValidateRecord(record) == nil {
		t.Fatal("unsafe tag accepted")
	}
	record.Tags = make([]string, 97)
	for i := range record.Tags {
		record.Tags[i] = "Tag"
	}
	if ValidateRecord(record) == nil {
		t.Fatal("oversized tag list accepted")
	}
}

func TestCorroboratedFolderTitleFallback(t *testing.T) {
	var pack bytes.Buffer
	records := []Record{
		{ID: "steam:1", Title: "Out Zone"},
		{ID: "steam:2", Title: "Conflict"},
		{ID: "steam:3", Title: "Conflict"},
		{ID: "steam:4", Title: "Exact"},
	}
	if err := WritePack(&pack, Header{Source: "fixture", Status: "pilot"}, records); err != nil {
		t.Fatal(err)
	}
	got, err := Resolve(bytes.NewReader(pack.Bytes()), []Request{
		{Key: "folder", Title: "OutZone", FallbackTitle: "Out Zone"},
		{Key: "ambiguous", Title: "Conflict", FallbackTitle: "Out Zone"},
		{Key: "exact", Title: "Exact", FallbackTitle: "Out Zone"},
		{Key: "strict", Ref: "steam:999", Title: "OutZone", FallbackTitle: "Out Zone"},
		{Key: "none", Ref: "none", Title: "OutZone", FallbackTitle: "Out Zone"},
	})
	if err != nil || len(got) != 2 || got["folder"].ID != "steam:1" || got["exact"].ID != "steam:4" {
		t.Fatalf("unexpected matches: %+v %v", got, err)
	}
}
