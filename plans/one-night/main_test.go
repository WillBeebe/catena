package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func packetFor(t *testing.T) *Plan {
	t.Helper()
	p, err := loadPlan()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBoardAndDispatch(t *testing.T) {
	p := packetFor(t)
	board, err := os.ReadFile("BOARD.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(board) != p.board() {
		t.Fatal("regenerate BOARD.md from the hub root with go run ./plans/one-night board > plans/one-night/BOARD.md")
	}
	if len(p.Pins) != 17 || len(p.Orders) != 64 {
		t.Fatal("reconcile runbook counts")
	}
	for _, stretch := range []bool{false, true} {
		s := state{}
		for round := 0; ; round++ {
			next := p.ready(s, stretch)
			if round == 0 && (len(next) != 1 || next[0].ID != "LOCK") {
				t.Fatal("only LOCK starts a run")
			}
			if round == 1 && !stretch && len(next) != 21 {
				t.Fatalf("initial width %d differs from runbook", len(next))
			}
			if len(next) == 0 {
				break
			}
			locks := map[string]bool{}
			for _, c := range next {
				if c.Tier == "gated" || (c.Tier == "stretch" && !stretch) {
					t.Fatal(c.ID)
				}
				for _, d := range c.Needs {
					if s[d].status != "accepted" {
						t.Fatalf("early %s", c.ID)
					}
				}
				for _, k := range c.Locks {
					if locks[k] {
						t.Fatalf("conflicting %s", k)
					}
					locks[k] = true
				}
				brief := p.brief(c, s)
				for _, v := range []string{c.ID, c.Repo, c.Base, c.Build, c.Accept, c.Return, p.Digest} {
					if !strings.Contains(brief, v) {
						t.Fatalf("missing brief field in %s", c.ID)
					}
				}
			}
			for _, c := range next {
				s[c.ID] = entry{"accepted", strings.Repeat("a", 64)}
			}
		}
		want := 55
		if stretch {
			want = 63
		}
		if len(s) != want || s["FINAL"].status != "accepted" {
			t.Fatalf("stalled after %d orders", len(s))
		}
	}
}

func TestStateAndLocks(t *testing.T) {
	p := packetFor(t)
	header := "packet " + p.Digest + "\n"
	accepted := "LOCK accepted " + strings.Repeat("b", 64) + "\n"
	s, err := p.readState(header + accepted + "CASE held fixture\nOBS02 active swarm-4\n")
	if err != nil {
		t.Fatal(err)
	}
	var ready []string
	for _, c := range p.ready(s, false) {
		ready = append(ready, c.ID)
	}
	for _, id := range []string{"LOCK", "CASE", "OBS02", "OBS03", "POL01", "PERF02", "STUDY05"} {
		if slices.Contains(ready, id) {
			t.Errorf("%s leaked into next dispatch", id)
		}
	}
	if !slices.Contains(ready, "ORACLE") {
		t.Error("unrelated work stopped")
	}
	for _, bad := range []string{
		"", "packet stale\n", header + "LOCK accepted unverified\n", header + accepted + accepted,
		header + "OBS02 active sw1\n", header + accepted + "GHOST held reason\n",
		header + accepted + "CASE started sw1\n", header + accepted + "OBS02 active sw1\nPERF02 active sw2\n",
		header + accepted + "STUDY05 active sw1\n", header + "LOCK held pin\nCASE accepted " + strings.Repeat("c", 64),
	} {
		if _, err := p.readState(bad); err == nil {
			t.Errorf("accepted invalid state %q", bad)
		}
	}
}

func TestInvalidGraph(t *testing.T) {
	lock := Order{ID: "LOCK", Tier: "core"}
	a := Order{ID: "A1", Tier: "core", Needs: []string{"B1"}}
	b := Order{ID: "B1", Tier: "core", Needs: []string{"A1"}}
	for _, bad := range [][]Order{{lock, lock}, {lock, a}, {lock, a, b}, {lock, a, {ID: "B1", Tier: "gated", Needs: []string{"LOCK"}}}} {
		if err := validate(bad); err == nil {
			t.Fatalf("accepted invalid graph %v", bad)
		}
	}
	if _, err := parseCard("fixture", "BAD Incomplete\ncatena | core | LOCK | fixture", nil); err == nil {
		t.Fatal("accepted incomplete handoff")
	}
}
