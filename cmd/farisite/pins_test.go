package main

import (
	"maps"
	"strings"
	"testing"
)

func TestSourcePins(t *testing.T) {
	doc, _, err := loadCollection(realRepoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(map[string]sourcePin){
		"missing":       func(p map[string]sourcePin) { delete(p, "cogitamus") },
		"wrong project": func(p map[string]sourcePin) { delete(p, "memoria"); p["extra"] = p["nexum"] },
		"short eventum": func(p map[string]sourcePin) { p["eventum"] = p["nectere"] },
		"drift":         func(p map[string]sourcePin) { p["nexum"] = sourcePin{p["nexum"].Commit, "v3.5.0"} },
		"candidate":     func(p map[string]sourcePin) { p["fari"] = sourcePin{p["fari"].Commit, "v5.0.0-rc.1"} },
		"partial":       func(p map[string]sourcePin) { p["memoria"] = sourcePin{Commit: strings.Repeat("1", 12)} },
	} {
		t.Run(name, func(t *testing.T) {
			c := *doc
			c.Qualification = maps.Clone(doc.Qualification)
			change(c.Qualification)
			if validatePins(&c) == nil {
				t.Fatal("accepted invalid pins")
			}
		})
	}
}
