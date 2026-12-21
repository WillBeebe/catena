package main

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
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

func TestCheckLocalReleaseTag(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %q failed: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("commit", "-qm", "first", "--allow-empty")
	first := git("rev-parse", "HEAD")
	git("tag", "v1.0.0")
	git("tag", "-a", "v1.0.1", "-m", "release")
	git("commit", "-qm", "second", "--allow-empty")
	second := git("rev-parse", "HEAD")
	for _, tag := range []string{"", "v1.0.0", "v1.0.1"} {
		if err := (sourcePin{first, tag}).check(dir); err != nil {
			t.Fatalf("tag %q: %v", tag, err)
		}
	}
	for _, pin := range []sourcePin{{second, "v1.0.0"}, {first, "v2.0.0"}, {strings.Repeat("0", len(first)), ""}} {
		if err := pin.check(dir); err == nil {
			t.Fatalf("accepted unresolved or moved pin %+v", pin)
		}
	}
	sub := filepath.Join(dir, "empty")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	if err := (sourcePin{first, "v1.0.0"}).check(sub); err == nil {
		t.Fatal("accepted an enclosing repository's tag")
	}
}
