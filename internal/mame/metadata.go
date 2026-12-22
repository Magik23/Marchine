package mame

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"

	"github.com/magik23/marchine/internal/library"
)

//go:embed metadata/catver.ini
var bundledCatVer []byte

const bundledCatVerSource = "embedded: CatVer 0.289"

func loadCategoryMetadata(path string) (map[string]string, string, string, error) {
	categories, err := parseCatVer(bytes.NewReader(bundledCatVer))
	if err != nil {
		return nil, bundledCatVerSource, "", err
	}
	if len(categories) == 0 {
		return nil, bundledCatVerSource, "", fmt.Errorf("bundled CatVer contains no categories")
	}
	if path == "" {
		return categories, bundledCatVerSource, "", nil
	}
	overrides, err := ParseCatVer(path)
	if err != nil || len(overrides) == 0 {
		return categories, bundledCatVerSource, "EXTERNAL CATVER INVALID — USING BUNDLED METADATA", nil
	}
	for name, category := range overrides {
		categories[name] = category
	}
	return categories, path, "", nil
}

// Enrich saved libraries without probing MAME or external metadata. Preserve
// existing raw classifications (including external overrides).
func enrichCachedCategories(games []library.Game) bool {
	var categories map[string]string
	changed := false
	for i := range games {
		g := &games[i]
		if strings.TrimSpace(g.RawCategory) != "" {
			continue
		}
		if categories == nil {
			var err error
			categories, _, _, err = loadCategoryMetadata("")
			if err != nil {
				return changed
			}
		}
		raw := categories[strings.ToLower(g.ROM)]
		if raw == "" {
			continue
		}
		g.RawCategory = raw
		g.Category = BrowseCategory(raw, g.Name)
		g.NonArcade = IsNonArcade(raw, g.Name)
		changed = true
	}
	return changed
}
