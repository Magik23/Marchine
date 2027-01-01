package mame

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/magik23/marchine/internal/library"
)

const bundledCatVerSource = "embedded: CatVer 0.289"

type categorySnapshot struct {
	labels                                  map[string]string
	external                                map[string]string
	source, warning, bundleSHA, externalSHA string
}

func loadCategoryMetadata(path string) (categorySnapshot, error) {
	s := categorySnapshot{labels: map[string]string{}}
	if len(bundledCatVer) != 0 {
		categories, err := parseCatVer(bytes.NewReader(bundledCatVer))
		if err != nil {
			return s, err
		}
		if len(categories) == 0 {
			return s, fmt.Errorf("bundled CatVer contains no categories")
		}
		s.labels, s.source = categories, bundledCatVerSource
		s.bundleSHA = fmt.Sprintf("%x", sha256.Sum256(bundledCatVer))
	}
	if path == "" {
		return s, nil
	}
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		hash := sha256.New()
		var external map[string]string
		external, err = parseCatVer(io.TeeReader(f, hash))
		if err == nil && len(external) > 0 {
			s.external, s.source = external, path
			s.externalSHA = fmt.Sprintf("%x", hash.Sum(nil))
			return s, nil
		}
	}
	s.warning = "EXTERNAL CATVER INVALID — ARCADE FILTERS LIMITED"
	if s.source != "" {
		s.warning = "EXTERNAL CATVER INVALID — USING BUNDLED METADATA"
	}
	return s, nil
}

func (s categorySnapshot) lookup(rom string) (raw, source string) {
	if raw := s.external[rom]; raw != "" {
		return raw, "external"
	}
	if raw := s.labels[rom]; raw != "" {
		return raw, "bundled"
	}
	return "", ""
}

// Enrich saved libraries without probing MAME, external metadata or ROM
// drives. Preserve existing raw classifications, including local overrides.
// Policy-only upgrades are in-memory, and persisted by the next fresh scan;
// never overwrite a concurrently refreshed index on a cache-only startup.
func reclassifyCachedCategories(games []library.Game, revision int) bool {
	if revision == classificationRevision {
		return false
	}
	var bundled categorySnapshot
	loaded, enriched := false, false
	for i := range games {
		g := &games[i]
		if strings.TrimSpace(g.RawCategory) == "" {
			if !loaded {
				bundled, _ = loadCategoryMetadata("")
				loaded = true
			}
			if raw, source := bundled.lookup(strings.ToLower(g.ROM)); raw != "" {
				g.RawCategory, g.RawCategorySource = raw, source
				enriched = true
			}
		}
		g.Category, g.NonArcade = classifyArcade(g.RawCategory, g.ROM, g.CloneOf, g.Name)
	}
	return enriched
}

type CategoryCoverage struct {
	Bundled, External, Legacy, Missing, Uncategorized int
}

func (r Result) CategoryCoverage() CategoryCoverage {
	var c CategoryCoverage
	for _, g := range r.Games {
		switch {
		case g.RawCategory == "":
			c.Missing++
		case g.RawCategorySource == "bundled":
			c.Bundled++
		case g.RawCategorySource == "external":
			c.External++
		default:
			c.Legacy++ // pre-provenance caches: don't claim origin
		}
		if g.Category == "" || g.Category == unknownCategory || g.Category == "UNCLASSIFIED" {
			c.Uncategorized++
		}
	}
	return c
}
