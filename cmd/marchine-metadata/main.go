// A development-only pack generator. Normal builds never call a network.
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	gm "github.com/magik23/marchine/internal/gamemetadata"
)

func main() {
	input := flag.String("input", "", "local normalized JSONL or Wikidata fact CSV (game,field,value)")
	output := flag.String("out", "", "destination catalogue.jsonl.gz")
	source := flag.String("source", "", "source and snapshot date/revision")
	status := flag.String("status", "pilot", "pilot or qualified (only after independent qualification)")
	flag.Parse()
	if *input == "" || *output == "" || *source == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*input, *output, *source, *status); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(input, output, source, status string) error {
	f, err := os.Open(input)
	if err != nil {
		return err
	}
	defer f.Close()
	var records []gm.Record
	if strings.EqualFold(filepath.Ext(input), ".csv") {
		records, err = readFacts(f)
	} else {
		records, err = readJSONL(f)
	}
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(output), ".catalog-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = gm.WritePack(tmp, gm.Header{Source: source, Status: status}, records)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(tmp.Name(), output); err != nil {
		return err
	}
	st, err := os.Stat(output)
	if err != nil {
		return err
	}
	fmt.Printf("Generated %d records, %d bytes (%s)\n", len(records), st.Size(), status)
	return nil
}
func readJSONL(r io.Reader) ([]gm.Record, error) {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 4096), gm.MaxLine)
	var out []gm.Record
	for s.Scan() {
		var rec gm.Record
		if err := json.Unmarshal(s.Bytes(), &rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
		if len(out) > gm.MaxRecords {
			return nil, fmt.Errorf("too many records")
		}
	}
	return out, s.Err()
}
func appendUnique(a []string, v string) []string {
	for _, x := range a {
		if x == v {
			return a
		}
	}
	return append(a, v)
}

// A small display taxonomy, not ARCADE categories. Unknown/theme-only
// values are intentionally omitted. Source QID rules can expand when qualified.
var genres = map[string]string{
	"beat 'em up": "Beat 'em up", "platform game": "Platformer", "run and gun video game": "Run & gun",
	"shoot 'em up": "Shmup", "fighting game": "Fighting", "first-person shooter": "FPS",
	"third-person shooter": "Third-person shooter", "action role-playing game": "Action RPG",
	"role-playing video game": "RPG", "graphic adventure game": "Adventure", "point-and-click adventure": "Point-and-click adventure",
	"puzzle video game": "Puzzle", "visual novel": "Visual novel", "racing video game": "Racing",
	"business simulation game": "Business simulation", "simulation video game": "Simulation", "real-time strategy": "RTS",
	"turn-based strategy video game": "Turn-based strategy", "action game": "Action", "action-adventure game": "Action-adventure",
	"sports video game": "Sports", "stealth game": "Stealth", "rhythm game": "Rhythm", "psychological horror video game": "Psychological horror",
}

func readFacts(input io.Reader) ([]gm.Record, error) {
	r := csv.NewReader(input)
	r.FieldsPerRecord = 3
	h, err := r.Read()
	if err != nil {
		return nil, err
	}
	if strings.TrimPrefix(h[0], "\ufeff") != "game" || h[1] != "field" || h[2] != "value" {
		return nil, fmt.Errorf("expected game,field,value CSV")
	}
	byID := map[string]*gm.Record{}
	for n := 0; ; n++ {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if n >= 5000000 {
			return nil, fmt.Errorf("too many fact rows")
		}
		id := strings.TrimPrefix(row[0], "http://www.wikidata.org/entity/")
		id = strings.TrimPrefix(id, "https://www.wikidata.org/entity/")
		if !gm.ValidRef("wikidata:" + id) {
			return nil, fmt.Errorf("invalid item ID %q", id)
		}
		rec := byID[id]
		if rec == nil {
			if len(byID) >= gm.MaxRecords {
				return nil, fmt.Errorf("too many records")
			}
			rec = &gm.Record{ID: id}
			byID[id] = rec
		}
		value := strings.TrimSpace(row[2])
		if value == "" {
			continue
		}
		switch row[1] {
		case "title":
			if rec.Title != "" && rec.Title != value {
				return nil, fmt.Errorf("conflicting titles for %s", id)
			}
			rec.Title = value
		case "alias":
			rec.Aliases = appendUnique(rec.Aliases, value)
		case "steam":
			rec.Steam = appendUnique(rec.Steam, value)
		case "gog":
			rec.GOG = appendUnique(rec.GOG, value)
		case "gog-slug":
			if strings.HasPrefix(value, "game/") {
				rec.GOGSlugs = appendUnique(rec.GOGSlugs, value)
			}
		case "itch":
			rec.Itch = appendUnique(rec.Itch, value)
		case "year":
			y, e := strconv.Atoi(value)
			if e == nil && y >= 1950 && y <= 2100 && (rec.Year == 0 || y < rec.Year) {
				rec.Year = y
			}
		case "developer":
			rec.Developers = appendUnique(rec.Developers, value)
		case "genre":
			if v := genres[strings.ToLower(value)]; v != "" {
				rec.Genres = appendUnique(rec.Genres, v)
			}
		case "mode":
			switch value {
			case "single-player video game":
				rec.Modes = appendUnique(rec.Modes, "single")
			case "multiplayer video game":
				rec.Modes = appendUnique(rec.Modes, "multiplayer")
			}
		default:
			return nil, fmt.Errorf("unknown fact field %q", row[1])
		}
	}
	out := make([]gm.Record, 0, len(byID))
	for _, p := range byID {
		if p.Title == "" {
			continue
		}
		for _, v := range [][]string{p.Aliases, p.Steam, p.GOG, p.GOGSlugs, p.Itch, p.Developers, p.Genres, p.Modes} {
			sort.Strings(v)
		}
		// Refuse oversized identifier/alias records instead of silently losing
		// collision evidence. Data corrections must be reviewed and applied upstream.
		if len(p.Genres) > 4 {
			p.Genres = p.Genres[:4]
		}
		if len(p.Developers) > 8 {
			p.Developers = p.Developers[:8]
		}
		out = append(out, *p)
	}
	return out, nil
}
