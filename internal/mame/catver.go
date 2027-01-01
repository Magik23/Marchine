package mame

import (
	"bufio"
	"io"
	"os"
	"strings"
)

// ParseCatVer reads category metadata from a CatVer-style INI file.
//
// CatVer files commonly contain multiple sections:
//
//	[Category]
//	1942=Shooter / Flying Vertical
//
//	[CatVer]
//	1942=0.34b4
//
// The [CatVer] section is NOT category metadata. It records the MAME
// version in which a machine was added. Marchine must therefore never
// merge it into the category map.
//
// Some compatible metadata files use [Genre] instead of [Category].
// Marchine supports that as a fallback, but always prefers [Category]
// when it is present.
func ParseCatVer(path string) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return parseCatVer(f)
}

func parseCatVer(r io.Reader) (map[string]string, error) {
	categories := map[string]string{}
	genres := map[string]string{}

	section := ""

	s := bufio.NewScanner(r)
	buf := make([]byte, 64*1024)
	s.Buffer(buf, 2*1024*1024)

	for s.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(s.Text(), "\ufeff"))

		if line == "" ||
			strings.HasPrefix(line, ";") ||
			strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(
				strings.TrimSpace(strings.Trim(line, "[]")),
			)
			continue
		}

		// IMPORTANT:
		// [CatVer] contains MAME version numbers, not categories.
		if section != "category" && section != "genre" {
			continue
		}

		left, right, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		name := strings.ToLower(strings.TrimSpace(left))
		value := strings.TrimSpace(right)

		if name == "" || value == "" {
			continue
		}

		switch section {
		case "category":
			categories[name] = value

		case "genre":
			genres[name] = value
		}
	}

	if err := s.Err(); err != nil {
		return nil, err
	}

	// Real CatVer [Category] metadata always wins.
	if len(categories) > 0 {
		return categories, nil
	}

	// Support Genre-style metadata files as a fallback.
	return genres, nil
}

// The rules are separate from the ROM index schema. Bump this when the
// meaning of a saved raw classification changes.
const classificationRevision = 1

const unknownCategory = "UNCATEGORIZED"

// CatVer spelling and the optional maturity annotation are input format,
// not separate gameplay genres. Do not change the saved raw source value.
func categoryParts(raw string) (family, subtype string) {
	c := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	c = strings.TrimSpace(strings.TrimSuffix(c, "* mature *"))
	c = strings.TrimSpace(strings.TrimPrefix(c, "ttl *"))
	family, subtype, _ = strings.Cut(c, "/")
	return strings.TrimSpace(family), strings.TrimSpace(subtype)
}

// Narrow identity corrections for fixed-screen wave shooters. Exact identity
// or a MAME clone with the same expected raw category only; an intentionally
// different local classification is not overridden.
var gallerySHMUP = map[string]bool{
	"galaga": true, "galaxian": true, "invaders": true, "phoenix": true,
	"gorf": true, "gaplus": true, "galaga3": true,
}

func classifyArcade(raw, rom, cloneOf, name string) (category string, nonArcade bool) {
	family, sub := categoryParts(raw)
	// Scope is a curated browsing policy, not machine eligibility. BIOS/device
	// and runnable checks remain in the MAME scanner. Unknowns stay accessible.
	nonArcade = excludedArcadeFamily(family, sub, name)
	switch {
	case family == "slot machine" || family == "casino" || family == "gambling":
		return "CASINO / GAMBLING", true
	case family == "medal game" || family == "pachinko" || sub == "pachinko":
		return "MEDAL / PACHINKO", true
	case family == "mahjong" || containsAny(sub, "mahjong"):
		return "MAHJONG", true
	case family == "hanafuda" || containsAny(sub, "hanafuda"):
		return "HANAFUDA / CARD", true
	case family == "utility" || family == "utilities" || family == "electromechanical":
		return "OTHER / UTILITY", true
	case nonArcade:
		// Non-game hardware (e.g. synthesizers) has no invented video genre.
		return unknownCategory, true
	}
	switch family {
	case "shmups", "shmup", "shoot em up", "shoot 'em up":
		return "SHMUPS", false
	case "run&gun", "run & gun", "run and gun", "run-and-gun":
		return "RUN&GUN", false
	case "beat'em up", "beat 'em up", "beat em up":
		return "BEAT'EM UP", false
	case "fighting":
		return "FIGHTING", false
	case "lightgun", "light gun":
		return "LIGHTGUN", false
	case "shooter":
		switch sub {
		case "walking":
			return "RUN&GUN", false
		case "flying", "flying vertical", "flying horizontal", "flying diagonal":
			return "SHMUPS", false
		case "gallery":
			if gallerySHMUP[strings.ToLower(rom)] || gallerySHMUP[strings.ToLower(cloneOf)] {
				return "SHMUPS", false
			}
		case "gun", "light gun", "lightgun", "rifle":
			return "LIGHTGUN", false
		}
		return "SHOOTER", false
	case "fighter":
		switch sub {
		case "versus", "2d", "3d", "versus co-op":
			return "FIGHTING", false
		case "2.5d", "horizontal", "vertical":
			return "BEAT'EM UP", false
		case "compilation":
			return "MINIGAMES", false
		default:
			return "ACTION", false
		}
	case "platform", "platformer":
		if sub == "shooter scrolling" {
			return "RUN&GUN", false
		}
		return "PLATFORM", false
	case "maze":
		return "MAZE", false
	case "puzzle":
		return "PUZZLE", false
	case "driving", "racing":
		// Race and driving gameplay are useful browsing peers; kiddie rides
		// are already rejected above. Do not match arbitrary words with race.
		return "RACING", false
	case "sports":
		return "SPORTS", false
	case "music game", "rhythm", "dance":
		return "RHYTHM", false
	case "ball & paddle", "ball and paddle", "breakout":
		return "BALL & PADDLE", false
	case "quiz":
		return "QUIZ", false
	case "pinball":
		return "PINBALL", false
	case "multigame", "multi-game", "minigames", "mini-games", "multiplay":
		return "MINIGAMES", false
	case "action", "climbing", "whac-a-mole":
		return "ACTION", false
	case "tabletop", "board game", "card games", "card game":
		return "TABLETOP / CARD", false
	}
	// Explicit pinball subtype in Misc. or other established families.
	if sub == "pinball" {
		return "PINBALL", false
	}
	return unknownCategory, false
}

func excludedArcadeFamily(family, sub, name string) bool {
	switch family {
	case "slot machine", "casino", "gambling", "medal game", "pachinko", "mahjong", "hanafuda",
		"utility", "utilities", "electromechanical", "computer", "computer graphic workstation",
		"game console", "game console/computer", "console", "handheld", "system", "calculator",
		"printer", "terminal", "musical instrument", "musical instrument accessory", "music player",
		"telephone", "player", "tablet", "watch", "medical equipment", "digital camera",
		"robot", "road indicator", "radio", "digital simulator", "tv bundle", "non arcade", "luna park":
		return true
	}
	// These are explicit subtype families, not unrestricted title matches.
	if containsAny(sub, "mahjong", "hanafuda", "gambling", "pachinko", "medal game", "slot machine", "video poker", "lottery", "kiddie ride", "chess machine", "factory check server", "educational computer", "fruit machine", "poker machine", "claw machine", "crane machine", "chess console", "credit card terminal", "fortune teller", "strength tester", "physical ability") || (family == "redemption game" && sub == "slot") {
		return true
	}
	// A title is only a weak fallback when upstream classification is absent.
	if family == "" {
		n := strings.ToLower(name)
		return containsAny(n, "mahjong", "video poker", "slot machine", "fruit machine", "pachinko", "hanafuda", "casino", "lottery")
	}
	return false
}

func containsAny(s string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}
