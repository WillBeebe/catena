package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublicSiteAuditChecks(t *testing.T) {
	check := func(t *testing.T, root, source string) []string {
		t.Helper()
		p := filepath.Join(root, "engineering.html")
		if err := os.WriteFile(p, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		issues, err := checkPage(root, p)
		if err != nil {
			t.Fatal(err)
		}
		return issues
	}

	t.Run("links", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "sheet.css"), []byte("body{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := check(t, root, `<link href="./sheet.css?v=1"><a href="#a"></a><i id="a"></i>`); len(got) != 0 {
			t.Fatalf("unexpected issues: %v", got)
		}
		for _, link := range []string{"missing.js", "../missing.css", "#missing"} {
			if got := check(t, root, `<a href="`+link+`"></a>`); len(got) == 0 {
				t.Fatalf("expected issue for broken link %s", link)
			}
		}
	})

	t.Run("public_copy_and_ids", func(t *testing.T) {
		root := t.TempDir()
		if got := check(t, root, `<g data-bp-id="x"><i id="x">64&#8309;</i></g>`); len(got) != 0 {
			t.Fatalf("unexpected issues: %v", got)
		}
		for _, markup := range []string{`<g id="x"><i id="x">`, `64&sup5;`, `~/repos/example`, `DESIGN_SYSTEM.md`} {
			if got := check(t, root, markup); len(got) == 0 {
				t.Fatalf("expected issue for %q", markup)
			}
		}
	})

	t.Run("guide_alias_does_not_exempt_editorial_page", func(t *testing.T) {
		root := t.TempDir()
		data := `<script id="guides-data" type="application/json">{"alias":"luna"}</script>`
		if got := check(t, root, data); len(got) != 0 {
			t.Fatalf("unexpected issues for guides-data alias: %v", got)
		}
		if got := check(t, root, data+`<p>Luna</p>`); len(got) == 0 {
			t.Fatal("expected issue for editorial Luna")
		}
		if got := check(t, root, strings.ReplaceAll(data, "luna", "~/repos/example")); len(got) == 0 {
			t.Fatal("expected issue for ~/repos/ inside guides-data")
		}
	})

	t.Run("svg_banner_safety", func(t *testing.T) {
		root := t.TempDir()
		p := filepath.Join(root, "plate.svg")
		for _, tc := range []struct {
			body    string
			wantErr bool
		}{
			{`<script/>`, true},
			{`<g onclick="x"/>`, true},
			{`<image href="https://example.org"/>`, true},
			{`<path/>`, false},
		} {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 840 176">` + tc.body + `</svg>`
			if err := os.WriteFile(p, []byte(svg), 0o644); err != nil {
				t.Fatal(err)
			}
			issues, err := checkBanner(p)
			if err != nil {
				t.Fatal(err)
			}
			if (len(issues) > 0) != tc.wantErr {
				t.Errorf("checkBanner(%s) issues=%v, wantErr=%v", tc.body, issues, tc.wantErr)
			}
		}
	})

	t.Run("live_site_check_cli", func(t *testing.T) {
		repo := realRepoRoot(t)
		var out bytes.Buffer
		if err := run([]string{"-check", "-repo", repo}, &out); err != nil {
			t.Fatalf("farisite -check failed: %v", err)
		}
		if !strings.Contains(out.String(), "OK (") {
			t.Fatalf("unexpected -check output: %q", out.String())
		}
	})
}

func TestManifestGenerateAndVerify(t *testing.T) {
	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "a.txt", "b.txt")

	n, err := writeManifest(dir)
	if err != nil || n != 2 {
		t.Fatalf("writeManifest: n=%d err=%v", n, err)
	}
	if got, err := checkManifest(dir); err != nil || got != 2 {
		t.Fatalf("checkManifest: got=%d err=%v", got, err)
	}

	// Mutating a tracked file must fail verification.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := checkManifest(dir); err == nil || !strings.Contains(err.Error(), "mismatch: a.txt") {
		t.Fatalf("expected mismatch error, got %v", err)
	}
}

func TestLiveSourceManifestVerified(t *testing.T) {
	repo := realRepoRoot(t)
	var out bytes.Buffer
	if err := run([]string{"manifest", "-check", "-repo", repo}, &out); err != nil {
		t.Fatalf("farisite manifest -check failed: %v", err)
	}
	if !strings.Contains(out.String(), "Verified ") {
		t.Fatalf("unexpected manifest output: %q", out.String())
	}
}

func TestTierPolicyFariParityWhenFaricAvailable(t *testing.T) {
	repo := realRepoRoot(t)
	faricBin, err := locateFaric("", repo)
	if err != nil {
		t.Skipf("faric not installed: %v", err)
	}
	for _, tc := range []struct {
		args     []string
		srcRel   string
		wantRel  string
		outName  string
	}{
		{
			args:    []string{"go", "-package", "tierpolicy"},
			srcRel:  filepath.Join("cmd", "farisite", "tierpolicy", "tierpolicy.fari"),
			wantRel: filepath.Join("cmd", "farisite", "tierpolicy", "tierpolicy_fari.go"),
			outName: "tierpolicy_fari.go",
		},
		{
			args:    []string{"go", "-html", "-package", "atlassurface"},
			srcRel:  filepath.Join("cmd", "farisite", "atlassurface", "atlassurface.fari"),
			wantRel: filepath.Join("cmd", "farisite", "atlassurface", "atlassurface_fari.go"),
			outName: "atlassurface_fari.go",
		},
	} {
		src := filepath.Join(repo, tc.srcRel)
		wantFile := filepath.Join(repo, tc.wantRel)
		tmpOut := filepath.Join(t.TempDir(), tc.outName)
		args := append(append([]string{}, tc.args...), "-o", tmpOut, src)
		cmd := exec.Command(faricBin, args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("faric %v failed: %v\n%s", tc.args, err, out)
		}
		got, err := os.ReadFile(tmpOut)
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(wantFile)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%s is out of date with %s", tc.wantRel, tc.srcRel)
		}
	}
}

func TestSyncBlueprintsGuardsFariCSS(t *testing.T) {
	repo := realRepoRoot(t)
	target := t.TempDir()
	if err := os.WriteFile(filepath.Join(target, "engineering.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "tokens.fari"), []byte("fari 4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"sync-blueprints", "-write", "-repo", repo, target}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "faric css") {
		t.Fatalf("expected refusal to overwrite Fari-backed CSS, got %v", err)
	}
	if err := os.Remove(filepath.Join(target, "tokens.fari")); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"sync-blueprints", "-write", "-repo", repo, target}, &out); err != nil {
		t.Fatalf("sync-blueprints -write failed: %v", err)
	}
	if err := run([]string{"sync-blueprints", "-repo", repo, target}, &out); err != nil {
		t.Fatalf("sync-blueprints check after write failed: %v", err)
	}
}
