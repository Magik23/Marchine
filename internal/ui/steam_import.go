package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/magik23/marchine/internal/config"
)

// Steam's local text KeyValues files contain quoted strings and nested objects.
// Read only the small subset needed for library paths and app manifests.
type steamKV struct {
	key, value string
	children   []steamKV
}

func readSteamKV(path string) ([]steamKV, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > 8*1024*1024 {
		return nil, fmt.Errorf("invalid Steam metadata: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := strings.TrimPrefix(string(data), "\ufeff")
	var tokens []string
	for i := 0; i < len(s); {
		switch s[i] {
		case ' ', '\t', '\r', '\n':
			i++
		case '{', '}':
			tokens = append(tokens, s[i:i+1])
			i++
		case '"':
			i++
			var b strings.Builder
			for i < len(s) && s[i] != '"' {
				if s[i] == '\\' && i+1 < len(s) && (s[i+1] == '\\' || s[i+1] == '"') {
					i++
				}
				b.WriteByte(s[i])
				i++
			}
			if i == len(s) {
				return nil, fmt.Errorf("unterminated Steam metadata string")
			}
			i++
			// Prefix quoted tokens so braces inside strings are not structural.
			tokens = append(tokens, "s"+b.String())
		case '/':
			if i+1 >= len(s) || s[i+1] != '/' {
				return nil, fmt.Errorf("invalid Steam metadata")
			}
			for i < len(s) && s[i] != '\n' {
				i++
			}
		default:
			return nil, fmt.Errorf("unsupported Steam metadata syntax")
		}
	}
	pos := 0
	var parse func(int) ([]steamKV, error)
	parse = func(depth int) ([]steamKV, error) {
		if depth > 32 {
			return nil, fmt.Errorf("Steam metadata nesting too deep")
		}
		var out []steamKV
		for pos < len(tokens) {
			k := tokens[pos]
			pos++
			if k == "}" && depth > 0 {
				return out, nil
			}
			if !strings.HasPrefix(k, "s") || pos == len(tokens) {
				return nil, fmt.Errorf("invalid Steam metadata key")
			}
			v := tokens[pos]
			pos++
			node := steamKV{key: k[1:]}
			if v == "{" {
				children, err := parse(depth + 1)
				if err != nil {
					return nil, err
				}
				node.children = children
			} else if strings.HasPrefix(v, "s") {
				node.value = v[1:]
			} else {
				return nil, fmt.Errorf("invalid Steam metadata value")
			}
			out = append(out, node)
		}
		if depth > 0 {
			return nil, fmt.Errorf("unclosed Steam metadata object")
		}
		return out, nil
	}
	return parse(0)
}

func steamField(nodes []steamKV, key string) steamKV {
	for _, n := range nodes {
		if strings.EqualFold(n.key, key) {
			return n
		}
	}
	return steamKV{}
}

func steamAppID(id string) bool {
	n, err := strconv.ParseUint(id, 10, 32)
	return err == nil && n > 0 && strconv.FormatUint(n, 10) == id
}

const steamURIPrefix = "steam://rungameid/"

func steamURI(raw string) (string, bool) {
	for _, prefix := range []string{steamURIPrefix, "steam://run/"} {
		if len(raw) > len(prefix) && strings.EqualFold(raw[:len(prefix)], prefix) && steamAppID(raw[len(prefix):]) {
			return steamURIPrefix + raw[len(prefix):], true
		}
	}
	return "", false
}

func steamLibraryDirs(root string) ([]string, error) {
	dirs := []string{filepath.Join(root, "steamapps")}
	nodes, err := readSteamKV(filepath.Join(dirs[0], "libraryfolders.vdf"))
	if os.IsNotExist(err) {
		return dirs, nil
	}
	if err != nil {
		return nil, err
	}
	for _, n := range steamField(nodes, "libraryfolders").children {
		if _, err := strconv.Atoi(n.key); err != nil {
			continue
		}
		path := n.value // older Steam library files
		if path == "" {
			path = steamField(n.children, "path").value
		}
		if filepath.IsAbs(path) {
			dirs = append(dirs, filepath.Join(path, "steamapps"))
		}
	}
	return dirs, nil
}

func steamManifestCandidate(path string) (importCandidate, bool) {
	nodes, err := readSteamKV(path)
	if err != nil {
		return importCandidate{}, false
	}
	app := steamField(nodes, "AppState").children
	id := steamField(app, "appid").value
	name := strings.TrimSpace(steamField(app, "name").value)
	dir := steamField(app, "installdir").value
	flags, err := strconv.ParseUint(steamField(app, "StateFlags").value, 10, 32)
	if !steamAppID(id) || name == "" || err != nil || flags&4 == 0 ||
		!strings.EqualFold(filepath.Base(path), "appmanifest_"+id+".acf") ||
		dir == "" || dir == "." || dir == ".." || filepath.Base(dir) != dir || strings.ContainsAny(dir, "/\\:") {
		return importCandidate{}, false
	}
	if st, err := os.Stat(filepath.Join(filepath.Dir(path), "common", dir)); err != nil || !st.IsDir() {
		return importCandidate{}, false
	}
	// Steam's shared redistributables are not a playable game.
	if id == "228980" {
		return importCandidate{}, false
	}
	return importCandidate{path: path, kind: "STEAM", game: config.GameConfig{Name: name, Command: steamURIPrefix + id}}, true
}

func discoverSteamCandidates(dirs []string) ([]importCandidate, int, error) {
	var candidates []importCandidate
	skipped := 0
	seen := map[string]bool{}
	readable := false
	for _, dir := range dirs {
		dir, err := filepath.Abs(dir)
		if err != nil {
			skipped++
			continue
		}
		key := importPathKey(dir)
		if seen[key] {
			continue
		}
		seen[key] = true
		entries, err := os.ReadDir(dir)
		if err != nil {
			skipped++
			continue
		}
		readable = true
		for _, ent := range entries {
			name := strings.ToLower(ent.Name())
			if ent.IsDir() || !strings.HasPrefix(name, "appmanifest_") || !strings.HasSuffix(name, ".acf") {
				continue
			}
			if len(candidates)+skipped >= maxImportMatches {
				return nil, skipped, fmt.Errorf("too many Steam manifests")
			}
			c, ok := steamManifestCandidate(filepath.Join(dir, ent.Name()))
			if !ok {
				skipped++
				continue
			}
			candidates = append(candidates, c)
		}
	}
	if !readable {
		return nil, skipped, fmt.Errorf("no readable Steam library folders")
	}
	return candidates, skipped, nil
}
