package ui

import (
	"slices"
	"strings"

	gm "github.com/magik23/marchine/internal/gamemetadata"
	"github.com/magik23/marchine/internal/library"
)

const uncategorized = "UNCATEGORIZED"

var pcCategories = []string{"ACTION", "ADVENTURE", "BEAT'EM UP", "FIGHTING", "HORROR", "METROIDVANIA", "PLATFORM", "PUZZLE", "RACING", "RHYTHM", "RPG", "RUN&GUN", "SHMUPS", "SHOOTER", "SIMULATION", "SPORTS", "STRATEGY", "PINBALL", uncategorized}

// Empty override means automatic; explicit UNCATEGORIZED suppresses automatic classification.
func parsePCCategories(value string) ([]string, bool) {
	if strings.TrimSpace(value) == "" {
		return nil, true
	}
	var out []string
	for _, part := range strings.Split(value, ",") {
		name := strings.ToUpper(strings.TrimSpace(part))
		if !slices.Contains(pcCategories, name) {
			return nil, false
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	if slices.Contains(out, uncategorized) && len(out) > 1 {
		return nil, false
	}
	return out, true
}

func classifyPC(r gm.Record) []string {
	mapping := map[string]string{
		"action": "ACTION", "adventure": "ADVENTURE", "point-and-click adventure": "ADVENTURE", "action-adventure": "ADVENTURE", "beat em up": "BEAT'EM UP", "beat 'em up": "BEAT'EM UP", "fighting": "FIGHTING", "2d fighter": "FIGHTING", "3d fighter": "FIGHTING", "traditional fighter": "FIGHTING", "horror": "HORROR", "psychological horror": "HORROR", "metroidvania": "METROIDVANIA", "platformer": "PLATFORM", "precision platformer": "PLATFORM", "puzzle": "PUZZLE", "racing": "RACING", "rhythm": "RHYTHM", "rpg": "RPG", "action rpg": "RPG", "jrpg": "RPG", "crpg": "RPG", "run and gun": "RUN&GUN", "run & gun": "RUN&GUN", "run-and-gun": "RUN&GUN", "shoot em up": "SHMUPS", "shoot 'em up": "SHMUPS", "shmup": "SHMUPS", "shooter": "SHOOTER", "fps": "SHOOTER", "twin stick shooter": "SHOOTER", "twin-stick shooter": "SHOOTER", "top-down shooter": "SHOOTER", "third-person shooter": "SHOOTER", "simulation": "SIMULATION", "sports": "SPORTS", "strategy": "STRATEGY", "turn-based strategy": "STRATEGY", "rts": "STRATEGY", "tower defense": "STRATEGY", "pinball": "PINBALL",
	}
	seen := map[string]bool{}
	punctuation := strings.NewReplacer("’", "'", "‘", "'", "–", "-", "—", "-", "‑", "-")
	add := func(s string) {
		normalized := punctuation.Replace(s)
		if c := mapping[strings.ToLower(strings.Join(strings.Fields(normalized), " "))]; c != "" {
			seen[c] = true
		}
	}
	for _, genre := range r.Genres {
		add(genre)
	}
	// Structured tags are independent from display text. Bullet Hell alone
	// is not reliable evidence of a shoot 'em up (e.g. survival games).
	for _, tag := range r.Tags {
		add(tag)
	}
	// Schema 1 packs generated before structured tags remain readable.
	// Preserve their previous Bullet Hell classification until rebuilt.
	if len(r.Tags) == 0 {
		if tags, ok := strings.CutPrefix(r.Description, "Gameplay and themes: "); ok {
			for _, tag := range strings.Split(strings.TrimSuffix(tags, "."), ",") {
				if strings.EqualFold(strings.TrimSpace(tag), "Bullet Hell") {
					seen["SHMUPS"] = true
				} else {
					add(tag)
				}
			}
		}
	}
	var out []string
	for _, c := range pcCategories {
		if seen[c] {
			out = append(out, c)
		}
	}
	return out
}

func matchesPCFilter(g library.Game, filter string) bool {
	switch filter {
	case "", filterAll:
		return true
	case uncategorized:
		return len(g.PCCategories) == 0 || slices.Contains(g.PCCategories, uncategorized)
	default:
		return slices.Contains(g.PCCategories, filter)
	}
}
func (m Model) pcCategoryCounts() map[string]int {
	counts := map[string]int{filterAll: len(m.games)}
	for _, g := range m.games {
		if len(g.PCCategories) == 0 {
			counts[uncategorized]++
			continue
		}
		for _, c := range g.PCCategories {
			counts[c]++
		}
	}
	return counts
}
