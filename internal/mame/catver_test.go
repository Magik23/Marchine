package mame

import (
	"strings"
	"testing"
)

func TestArcadePrimaryClassification(t *testing.T) {
	for _, tc := range []struct {
		raw, rom, parent, name, want string
		excluded                     bool
	}{
		{"Shooter / Flying Vertical", "1942", "", "", "SHMUPS", false},
		{"Shooter / Flying Horizontal", "rtype", "", "", "SHMUPS", false},
		{"Shooter / Gallery", "galaga", "", "", "SHMUPS", false},
		{"Shooter / Gallery", "galagao", "galaga", "", "SHMUPS", false},
		{"Shooter / Gallery", "centiped", "", "", "SHOOTER", false},
		{"Shooter / Flying 1st Person", "starwars", "", "", "SHOOTER", false},
		{"Platform / Shooter Scrolling", "contra", "", "", "RUN&GUN", false},
		{"Platform / Shooter Scrolling", "mslug", "", "", "RUN&GUN", false},
		{"Platform / Fighter Scrolling", "strider", "", "", "PLATFORM", false},
		{"Shooter / Walking", "shocktro", "", "", "RUN&GUN", false},
		{"Fighter / Versus", "sf2", "", "", "FIGHTING", false},
		{"Fighter / 2.5D", "ffight", "", "", "BEAT'EM UP", false},
		{"Driving / Race", "", "", "", "RACING", false},
		{"Puzzle / Drop", "", "", "", "PUZZLE", false},
		{"Platform / Run Jump", "", "", "", "PLATFORM", false},
		{"Sports / Baseball", "", "", "", "SPORTS", false},
		{"Maze / Collect", "", "", "", "MAZE", false},
		{"Casino / Cards", "", "", "", "CASINO / GAMBLING", true},
		{"Mahjong / Tiles", "", "", "", "MAHJONG", true},
		{"Utilities / Test", "", "", "", "OTHER / UTILITY", true},
		{"Musical Instrument / Synthesizer", "dx7", "", "", unknownCategory, true},
		{"Musical Instrument Accessory / Sound Module", "", "", "", unknownCategory, true},
		{"Music Player / Karaoke Machine", "", "", "", unknownCategory, true},
		{"Music Game / Dance", "ddr2m", "", "", "RHYTHM", false},
		{"Game Console / Home Videogame", "", "", "", unknownCategory, true},
		{"Handheld / Electronic", "", "", "", unknownCategory, true},
		{"System / Device", "", "", "", unknownCategory, true},
		{"Arcade / Pinball * Mature *", "", "", "", "PINBALL", false},
		{"TTL * Ball & Paddle / Breakout", "", "", "", "BALL & PADDLE", false},
		{"Driving / Kiddie Ride", "", "", "", unknownCategory, true},
		{"Redemption Game / Claw Machine", "", "", "", unknownCategory, true},
		{"SHMUPS", "", "", "", "SHMUPS", false},
		{"", "", "", "Super Mahjong 2000", unknownCategory, true},
		{"Sports / Soccer", "galaga", "", "Casino Cup", "SPORTS", false},
		{"New upstream family", "", "", "", unknownCategory, false},
		{"", "", "", "Unknown game", unknownCategory, false},
	} {
		got, exclude := classifyArcade(tc.raw, tc.rom, tc.parent, tc.name)
		if got != tc.want || exclude != tc.excluded {
			t.Errorf("%q (%s): %q, %t, want %q, %t", tc.raw, tc.rom, got, exclude, tc.want, tc.excluded)
		}
	}
}

func TestCategoryParserPrefersCategoryAndIgnoresVersions(t *testing.T) {
	data := "\ufeff[Genre]\n1942=wrong\n[Category]\n1942=Shooter / Flying Vertical\n[VerAdded]\n1942=0.34\n[CatVer]\n1942=0.35\n"
	got, err := parseCatVer(strings.NewReader(data))
	if err != nil || len(got) != 1 || got["1942"] != "Shooter / Flying Vertical" {
		t.Fatal(got, err)
	}
}
