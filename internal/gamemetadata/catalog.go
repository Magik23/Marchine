// Package gamemetadata resolves optional PC game information from a read-only
// catalogue. It knows nothing about launching, configuration, or UI.
package gamemetadata

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const Schema = 1
const MaxRecords = 300000
const MaxUncompressed = 128 << 20
const MaxLine = 16384

//go:embed catalog.jsonl.gz
var embedded []byte

type Header struct {
	Schema  int    `json:"schema"`
	Source  string `json:"source"`
	Status  string `json:"status"`
	Records int    `json:"records"`
}

type Record struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Aliases     []string `json:"aliases,omitempty"`
	Steam       []string `json:"steam,omitempty"`
	GOG         []string `json:"gog,omitempty"`
	GOGSlugs    []string `json:"gog_slugs,omitempty"`
	Itch        []string `json:"itch,omitempty"`
	Year        int      `json:"year,omitempty"`
	Developers  []string `json:"developers,omitempty"`
	Genres      []string `json:"genres,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Modes       []string `json:"modes,omitempty"`
	Description string   `json:"description,omitempty"`
}

type Request struct {
	// Key is the existing durable launch identity, not the catalogue identity.
	Key   string
	Ref   string // verified/explicit namespaced ID
	Title string // only when title evidence is appropriate
	// FallbackTitle is a second exact title corroborated by local evidence.
	// A ref or ambiguous primary title never enables it.
	FallbackTitle string
	// AllowMissingRefTitle is reserved for automatically discovered identities.
	// Invalid or ambiguous IDs never fall back. Explicit references remain strict.
	AllowMissingRefTitle bool
}

var qid = regexp.MustCompile(`^Q[1-9][0-9]{0,15}$`)
var slug = regexp.MustCompile(`^game/[a-z0-9_]{1,128}$`)

func NormalizeTitle(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func numericID(s string, bits int) bool {
	n, e := strconv.ParseUint(s, 10, bits)
	return e == nil && n > 0 && strconv.FormatUint(n, 10) == s
}

func ValidRef(ref string) bool {
	ns, id, ok := strings.Cut(ref, ":")
	if !ok {
		return false
	}
	switch ns {
	case "wikidata":
		return qid.MatchString(id)
	case "steam":
		return numericID(id, 32)
	case "gog", "itch":
		return numericID(id, 64)
	case "gog-slug":
		return slug.MatchString(id)
	}
	return false
}

func safeText(s string, max int) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > max || strings.TrimSpace(s) == "" {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

func ValidateRecord(r Record) error {
	if !(qid.MatchString(r.ID) || (strings.HasPrefix(r.ID, "steam:") && ValidRef(r.ID))) || !safeText(r.Title, 240) || (r.Year != 0 && (r.Year < 1950 || r.Year > 2100)) {
		return fmt.Errorf("invalid game record %q", r.ID)
	}
	for _, set := range []struct {
		v      []string
		n, lim int
	}{{r.Aliases, 24, 240}, {r.Developers, 8, 120}, {r.Genres, 4, 80}, {r.Tags, 96, 80}} {
		if len(set.v) > set.n {
			return fmt.Errorf("too many fields for %s", r.ID)
		}
		for _, v := range set.v {
			if !safeText(v, set.lim) {
				return fmt.Errorf("invalid text for %s", r.ID)
			}
		}
	}
	for ns, ids := range map[string][]string{"steam": r.Steam, "gog": r.GOG, "gog-slug": r.GOGSlugs, "itch": r.Itch} {
		if len(ids) > 24 {
			return fmt.Errorf("too many identifiers for %s", r.ID)
		}
		for _, id := range ids {
			if !ValidRef(ns + ":" + id) {
				return fmt.Errorf("invalid %s identifier for %s", ns, r.ID)
			}
		}
	}
	if len(r.Modes) > 6 {
		return fmt.Errorf("too many modes for %s", r.ID)
	}
	for _, mode := range r.Modes {
		switch mode {
		case "single", "multiplayer", "local-coop", "online-coop", "local-multiplayer", "online-multiplayer":
		default:
			return fmt.Errorf("invalid mode for %s", r.ID)
		}
	}
	if r.Description != "" && !safeText(r.Description, 220) {
		return fmt.Errorf("invalid description for %s", r.ID)
	}
	return nil
}

func keys(r Record) []string {
	out := []string{"title:" + NormalizeTitle(r.Title)}
	if qid.MatchString(r.ID) {
		out = append(out, "wikidata:"+r.ID)
	} else {
		out = append(out, r.ID)
	}
	for _, a := range r.Aliases {
		out = append(out, "title:"+NormalizeTitle(a))
	}
	for ns, ids := range map[string][]string{"steam": r.Steam, "gog": r.GOG, "gog-slug": r.GOGSlugs, "itch": r.Itch} {
		for _, id := range ids {
			out = append(out, ns+":"+id)
		}
	}
	return out
}

type candidate struct {
	record    Record
	ambiguous bool
}

// ResolveEmbedded performs one streaming pass, retaining only requested
// candidates. Duplicate keys across distinct works fail closed.
func ResolveEmbedded(requests []Request) (map[string]Record, error) {
	return Resolve(bytes.NewReader(embedded), requests)
}

func Resolve(input io.Reader, requests []Request) (map[string]Record, error) {
	wanted := map[string]candidate{}
	type requestKeys struct{ primary, fallback string }
	byRequest := map[string]requestKeys{}
	for _, r := range requests {
		if r.Key == "" {
			continue
		}
		var key string
		if r.Ref != "" {
			if !ValidRef(r.Ref) {
				continue
			}
			key = r.Ref
		} else if title := NormalizeTitle(r.Title); title != "" {
			key = "title:" + title
		}
		if key != "" {
			wanted[key] = candidate{}
			choice := requestKeys{primary: key}
			if r.Ref != "" && r.AllowMissingRefTitle {
				if title := NormalizeTitle(r.Title); title != "" {
					choice.fallback = "title:" + title
					wanted[choice.fallback] = candidate{}
				}
			} else if r.Ref == "" {
				if title := NormalizeTitle(r.FallbackTitle); title != "" && "title:"+title != key {
					choice.fallback = "title:" + title
					wanted[choice.fallback] = candidate{}
				}
			}
			byRequest[r.Key] = choice
		}
	}
	result := map[string]Record{}
	if len(wanted) == 0 {
		return result, nil
	}
	zr, err := gzip.NewReader(input)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	lim := &io.LimitedReader{R: zr, N: MaxUncompressed}
	scanner := bufio.NewScanner(lim)
	scanner.Buffer(make([]byte, 4096), MaxLine)
	if !scanner.Scan() {
		return nil, errors.New("missing catalogue header")
	}
	var h Header
	if json.Unmarshal(scanner.Bytes(), &h) != nil || h.Schema != Schema || h.Records < 1 || h.Records > MaxRecords || h.Source == "" || (h.Status != "pilot" && h.Status != "qualified") {
		return nil, errors.New("invalid catalogue header")
	}
	last := ""
	count := 0
	for scanner.Scan() {
		var record Record
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return nil, err
		}
		if err := ValidateRecord(record); err != nil {
			return nil, err
		}
		if record.ID <= last {
			return nil, errors.New("catalogue IDs not sorted and unique")
		}
		last = record.ID
		count++
		if count > h.Records {
			return nil, errors.New("unexpected catalogue records")
		}
		for _, key := range keys(record) {
			if c, ok := wanted[key]; ok && !c.ambiguous {
				if c.record.ID != "" && c.record.ID != record.ID {
					wanted[key] = candidate{ambiguous: true}
				} else {
					wanted[key] = candidate{record: record}
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if lim.N == 0 || count != h.Records {
		return nil, errors.New("truncated or oversized catalogue")
	}
	for id, choice := range byRequest {
		c := wanted[choice.primary]
		if c.ambiguous {
			continue
		}
		if c.record.ID == "" && choice.fallback != "" {
			c = wanted[choice.fallback]
		}
		if !c.ambiguous && c.record.ID != "" {
			result[id] = c.record
		}
	}
	return result, nil
}

// WritePack validates and writes a deterministic gzip JSONL pack. All keys
// are retained on conflicting records so runtime matching can refuse them.
func WritePack(w io.Writer, h Header, records []Record) error {
	if h.Source == "" || (h.Status != "pilot" && h.Status != "qualified") || len(records) == 0 || len(records) > MaxRecords {
		return errors.New("invalid pack parameters")
	}
	records = append([]Record(nil), records...)
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	for i, r := range records {
		if err := ValidateRecord(r); err != nil {
			return err
		}
		if i > 0 && r.ID == records[i-1].ID {
			return fmt.Errorf("duplicate catalogue record %s", r.ID)
		}
	}
	h.Schema = Schema
	h.Records = len(records)
	z := gzip.NewWriter(w)
	total := 0
	writeLine := func(v any) error {
		var line bytes.Buffer
		enc := json.NewEncoder(&line)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(v); err != nil {
			return err
		}
		total += line.Len()
		if line.Len() >= MaxLine || total >= MaxUncompressed {
			return errors.New("pack exceeds runtime size limits")
		}
		_, err := z.Write(line.Bytes())
		return err
	}
	if err := writeLine(h); err != nil {
		z.Close()
		return err
	}
	for _, r := range records {
		if err := writeLine(r); err != nil {
			z.Close()
			return err
		}
	}
	return z.Close()
}
