package main

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

type sourcePin struct {
	Commit string `json:"commit"`
	Target string `json:"target"`
}

var projects = farivalidate.FarisitePinProjectsList()

func validatePins(d *collectionDoc) error {
	in := make([]farivalidate.PinInF5, 0, len(d.Qualification))
	for name, pin := range d.Qualification {
		in = append(in, farivalidate.PinInF5{Name: name, CommitSha: pin.Commit, Target: pin.Target})
	}
	chk, err := farivalidate.TryFarisiteValidatePins(in, int64(len(d.Qualification)), d.Meta.NexumVersion)
	if err != nil {
		return err
	}
	if !chk.Ok {
		return errors.New(chk.ErrorMsg)
	}
	return nil
}

// A missing sibling checkout must not silently resolve a tag in its parent.
func (p sourcePin) check(repo string) error {
	ref, rerr := farivalidate.TryFarisitePinGitRef(p.Commit, p.Target)
	if rerr != nil {
		return rerr
	}
	raw, err := exec.Command("git", "--no-replace-objects", "-C", repo, "rev-parse", "--show-prefix", "--verify", "--end-of-options", ref+"^{commit}").Output()
	if err != nil {
		return fmt.Errorf("cannot resolve %s in %s: %w", ref, repo, err)
	}
	chk, ferr := farivalidate.TryFarisiteCheckPinGitOutput(p.Commit, string(raw), repo)
	if ferr != nil {
		return ferr
	}
	if !chk.Ok {
		return errors.New(chk.ErrorMsg)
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
			if err := p.check(filepath.Join(args[0], name)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		if _, err := fmt.Fprintln(out, name, p.Commit); err != nil {
			return err
		}
	}
	return nil
}
