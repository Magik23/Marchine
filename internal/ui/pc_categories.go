package ui

import (
	"slices"
	"strings"

	gm "github.com/magik23/marchine/internal/gamemetadata"
	"github.com/magik23/marchine/internal/library"
)

const uncategorized = "UNCATEGORIZED"

var pcCategories = []string{"ACTION", "ADVENTURE", "BALL & PADDLE", "BEAT'EM UP", "FIGHTING", "HORROR", "METROIDVANIA", "PLATFORM", "PUZZLE", "RACING", "RHYTHM", "RPG", "RUN&GUN", "SHMUPS", "SHOOTER", "SIMULATION", "SPORTS", "STRATEGY", "PINBALL", uncategorized}

// Empty is automatic; UNCATEGORIZED explicitly disables automatic classification.
func parsePCCategory(value string) (string, bool) {
	name := strings.ToUpper(strings.TrimSpace(value))
	return name, name == "" || slices.Contains(pcCategories, name)
}

// Existing comma-separated manual overrides remain readable. The first
// explicitly chosen category wins; an invalid legacy list fails closed.
// Opening/saving that game normalizes it, not an unsolicited config rewrite.
func storedPCCategory(value string) (string, bool) {
	if name, ok := parsePCCategory(value); ok {
		return name, true
	}
	var first string
	for _, part := range strings.Split(value, ",") {
		name, ok := parsePCCategory(part)
		if !ok || name == "" || name == uncategorized {
			return uncategorized, false
		}
		if first == "" {
			first = name
		}
	}
	return first, true
}

var pcCategoryAliases = map[string]string{
	"action": "ACTION", "adventure": "ADVENTURE", "point-and-click adventure": "ADVENTURE", "action-adventure": "ADVENTURE",
	"ball & paddle": "BALL & PADDLE", "breakout": "BALL & PADDLE",
	"beat em up": "BEAT'EM UP", "beat 'em up": "BEAT'EM UP", "fighting": "FIGHTING", "2d fighter": "FIGHTING", "3d fighter": "FIGHTING", "traditional fighter": "FIGHTING",
	"horror": "HORROR", "psychological horror": "HORROR", "metroidvania": "METROIDVANIA", "platformer": "PLATFORM", "precision platformer": "PLATFORM",
	"puzzle": "PUZZLE", "racing": "RACING", "rhythm": "RHYTHM", "rpg": "RPG", "action rpg": "RPG", "jrpg": "RPG", "crpg": "RPG",
	"run and gun": "RUN&GUN", "run & gun": "RUN&GUN", "run-and-gun": "RUN&GUN", "shoot em up": "SHMUPS", "shoot 'em up": "SHMUPS", "shmup": "SHMUPS",
	"shooter": "SHOOTER", "fps": "SHOOTER", "twin stick shooter": "SHOOTER", "twin-stick shooter": "SHOOTER", "top-down shooter": "SHOOTER", "third-person shooter": "SHOOTER",
	"simulation": "SIMULATION", "sports": "SPORTS", "strategy": "STRATEGY", "turn-based strategy": "STRATEGY", "rts": "STRATEGY", "tower defense": "STRATEGY", "pinball": "PINBALL",
}

var categoryPunctuation = strings.NewReplacer("’", "'", "‘", "'", "–", "-", "—", "-", "‑", "-")

// Reviewed exact catalogue identities, not title heuristics. These are
// gameplay decisions independent of storefront tags, which can conflate
// run-and-gun, scrolling shooters and platforming. See docs/GAMES-METADATA.md.
var pcPrimaryOverrides = map[string]string{
	"steam:2235020": "RUN&GUN",       // Contra: Operation Galuga
	"steam:2400350": "RUN&GUN",       // its separately identified demo
	"steam:598550":  "RUN&GUN",       // Huntdown
	"steam:2022920": "RUN&GUN",       // Out Zone
	"steam:1718460": "RUN&GUN",       // Terminator 2D: NO FATE
	"steam:268910":  "RUN&GUN",       // Cuphead (boss-focused run-and-gun)
	"steam:1342240": "BALL & PADDLE", // Gunbarich
	"steam:1375400": "PLATFORM",      // Ghosts 'n Goblins Resurrection
	"steam:2328760": "PINBALL",       // Pinball FX
	"steam:865940":  "ACTION",        // SNK 40th Anniversary Collection (mixed genres)
}

// Deliberate specificity, not alphabetical ordering or arbitrary tag order.
// Mechanical subgenres win over umbrella genres and thematic tags. Outside
// the distinctive mechanics tier, structured genres take precedence over tags.
func classifyPC(r gm.Record) string {
	if c := pcPrimaryOverrides[r.ID]; c != "" {
		return c
	}
	genres, tags := map[string]bool{}, map[string]bool{}
	add := func(dst map[string]bool, value string) {
		key := strings.ToLower(strings.Join(strings.Fields(categoryPunctuation.Replace(value)), " "))
		if c := pcCategoryAliases[key]; c != "" {
			dst[c] = true
		}
	}
	for _, v := range r.Genres {
		add(genres, v)
	}
	for _, v := range r.Tags {
		add(tags, v)
	}
	// Never infer shmups from Bullet Hell alone, including old summaries.
	// Read only the recognized legacy prefix, never arbitrary prose.
	if len(r.Tags) == 0 {
		if summary, ok := strings.CutPrefix(r.Description, "Gameplay and themes: "); ok {
			for _, v := range strings.Split(strings.TrimSuffix(summary, "."), ",") {
				add(tags, v)
			}
		}
	}
	// These distinguishing mechanics beat broad Action/Shooter/Simulation
	// or incidental themes (e.g. horror in Angel at Dusk, fighting in brawlers).
	for _, c := range []string{"PINBALL", "BALL & PADDLE", "RUN&GUN", "BEAT'EM UP", "SHMUPS", "FIGHTING", "METROIDVANIA", "RHYTHM", "RACING", "SPORTS", "PUZZLE"} {
		if genres[c] || tags[c] {
			return c
		}
	}
	for _, candidates := range []map[string]bool{genres, tags} {
		for _, c := range []string{"RPG", "STRATEGY", "PLATFORM", "SHOOTER", "SIMULATION", "HORROR"} {
			if candidates[c] {
				return c
			}
		}
	}
	for _, c := range []string{"ADVENTURE", "ACTION"} {
		if genres[c] || tags[c] {
			return c
		}
	}
	return ""
}

// Older cached arcade rows may still say UNCLASSIFIED. Missing classifications
// are filterable but are not presented as if they were real genre metadata.
func primaryCategory(g library.Game) string {
	if g.Category == "" || g.Category == "UNCLASSIFIED" {
		return uncategorized
	}
	return g.Category
}

func displayCategory(g library.Game) string {
	if c := primaryCategory(g); c != uncategorized {
		return c
	}
	return ""
}

func matchesPCFilter(g library.Game, filter string) bool {
	return filter == "" || filter == filterAll || primaryCategory(g) == filter
}

func (m Model) pcCategoryCounts() map[string]int {
	counts := map[string]int{filterAll: len(m.games)}
	for _, g := range m.games {
		counts[primaryCategory(g)]++
	}
	return counts
}
