package main

import (
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type sourcePin struct {
	Commit string `json:"commit"`
	Target string `json:"target"`
}

var projects = []string{"comlink", "nexum", "fari", "nectere", "cogitamus", "memoria", "eventum"}
var commitRE = regexp.MustCompile("^[0-9a-f]{40}$")
var targetRE = regexp.MustCompile("^v[0-9]+[.][0-9]+[.][0-9]+$")

func validatePins(d *collectionDoc) error {
	if len(d.Qualification) != len(projects) {
		return fmt.Errorf("expected %d qualification pins", len(projects))
	}
	for _, name := range projects {
		pin := d.Qualification[name]
		valid := commitRE
		// Eventum uses SHA-256 Git objects.
		if name == "eventum" {
			valid = hex64RE
		}
		if !valid.MatchString(pin.Commit) {
			return fmt.Errorf("invalid %s revision", name)
		}
		if pin.Target == "" && (name == "memoria" || name == "cogitamus") {
			continue
		}
		if !targetRE.MatchString(pin.Target) {
			return fmt.Errorf("invalid %s target", name)
		}
	}
	if d.Meta.NexumVersion != d.Qualification["nexum"].Target {
		return fmt.Errorf("Nexum version differs from the qualification target")
	}
	return nil
}

// Read committed objects only. A developer's checkout may contain unrelated edits.
func runPins(args []string, out io.Writer) error {
	if len(args) > 1 {
		return fmt.Errorf("usage: farisite pins [repository-parent]")
	}
	root, err := resolveRepoRoot("")
	if err != nil {
		return err
	}
	d, _, err := loadCollection(root)
	if err != nil {
		return err
	}
	for _, name := range projects {
		p := d.Qualification[name]
		if len(args) == 1 {
			repo := filepath.Join(args[0], name)
			ref := p.Commit
			if p.Target != "" {
				ref = "refs/tags/" + p.Target
			}
			got, err := exec.Command("git", "-C", repo, "rev-parse", "--verify", ref+"^{commit}").CombinedOutput()
			if err != nil {
				return fmt.Errorf("%s: %w (%s)", name, err, strings.TrimSpace(string(got)))
			}
			if strings.TrimSpace(string(got)) != p.Commit {
				return fmt.Errorf("%s: %s does not match %s", name, ref, p.Commit)
			}
		}
		fmt.Fprintln(out, name, p.Commit)
	}
	return nil
}
