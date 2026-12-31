package main

import (
	gm "github.com/magik23/marchine/internal/gamemetadata"
	"strings"
	"testing"
)

func TestFacts(t *testing.T) {
	input := "game,field,value\nhttp://www.wikidata.org/entity/Q1,title,Example\nQ1,gog,4294967296\nQ1,steam,123\nQ1,year,2020\nQ1,year,2022\nQ1,genre,platform game\nQ1,genre,post-apocalyptic video game\nQ1,mode,multiplayer video game\nQ1,alias,Example Game\n"
	rows, err := readFacts(strings.NewReader(input))
	if err != nil || len(rows) != 1 {
		t.Fatalf("%+v %v", rows, err)
	}
	r := rows[0]
	if r.Year != 2020 || len(r.Genres) != 1 || r.Genres[0] != "Platformer" || len(r.Modes) != 1 || r.Modes[0] != "multiplayer" || gm.ValidateRecord(r) != nil {
		t.Fatalf("%+v", r)
	}
}
