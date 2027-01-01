package ui

import (
	"os"
	"strings"
	"testing"

	"github.com/magik23/marchine/internal/config"
	gm "github.com/magik23/marchine/internal/gamemetadata"
)

// Opt-in real-library acceptance check. Read-only, no launch, paths or durable
// game IDs in the output. Runs the same request builder and embedded resolver
// as the application, then the same detail-text transformation.
func TestDevGameMetadataLibrary(t *testing.T) {
	path := os.Getenv("MARCHINE_METADATA_AUDIT_CONFIG")
	if path == "" {
		t.Skip("set MARCHINE_METADATA_AUDIT_CONFIG to audit a real library")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("cannot open selected configuration: ", err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	requests := make([]gm.Request, 0, len(cfg.Games))
	names := map[string]string{}
	for _, g := range cfg.Games {
		if strings.TrimSpace(g.Name) == "" || strings.TrimSpace(g.Command) == "" {
			continue
		}
		req := gameMetadataRequest(g)
		requests = append(requests, req)
		names[req.Key] = g.Name
	}
	records, err := gm.ResolveEmbedded(requests)
	if err != nil {
		t.Fatal(err)
	}
	type counts struct{ total, matched, withDetails int }
	byKind := map[string]*counts{}
	missingDetails := 0
	for _, req := range requests {
		kind := "title/standalone"
		switch {
		case strings.HasPrefix(req.Ref, "steam:"):
			kind = "steam"
		case strings.HasPrefix(req.Ref, "gog:") || req.Ref == "ambiguous-gog":
			kind = "gog-manifest"
		case req.Ref != "":
			kind = "explicit/opt-out"
		}
		if byKind[kind] == nil {
			byKind[kind] = &counts{}
		}
		c := byKind[kind]
		c.total++
		r, ok := records[req.Key]
		if !ok {
			if req.Ref != "none" {
				missingDetails++
			}
			t.Logf("UNMATCHED %q ref=%q title=%q folder=%q", names[req.Key], req.Ref, req.Title, req.FallbackTitle)
			continue
		}
		c.matched++
		detail := metadataDescription(r) != ""
		if detail {
			c.withDetails++
		} else {
			missingDetails++
			t.Logf("NO TAGS/SUMMARY %q -> %s %q", names[req.Key], r.ID, r.Title)
		}
		t.Logf("MATCH %q -> %s %q ref=%q title=%q folder=%q year=%d tags=%d summary=%t",
			names[req.Key], r.ID, r.Title, req.Ref, req.Title, req.FallbackTitle, r.Year, len(r.Tags), detail)
	}
	for _, kind := range []string{"steam", "gog-manifest", "title/standalone", "explicit/opt-out"} {
		if c := byKind[kind]; c != nil {
			t.Logf("%s: %d/%d matched; %d with description/tag summary", kind, c.matched, c.total, c.withDetails)
		}
	}
	t.Logf("TOTAL: %d/%d matched", len(records), len(requests))
	if os.Getenv("MARCHINE_METADATA_AUDIT_REQUIRE_COMPLETE") == "1" && missingDetails > 0 {
		t.Errorf("strict library benchmark: %d entries lack a match or description/tag summary", missingDetails)
	}
}
