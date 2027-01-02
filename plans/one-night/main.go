// Command one-night reads a work packet and an optional conductor snapshot.
// It never claims tasks, runs their commands or contacts another service.
package main

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

//go:embed orders/*.md pins.txt contracts.md
var packet embed.FS

type Order struct {
	ID, Title, File, Repo, Base, Tier string
	Needs, Locks                      []string
	Build, Accept, Return             string
}

type Plan struct {
	Digest string
	Pins   map[string]string
	Orders []Order
}

var (
	tiers      = []string{"core", "parallel", "stretch", "gated"}
	idRE       = regexp.MustCompile("^[A-Z][A-Z0-9]+$")
	nameRE     = regexp.MustCompile("^[a-z][a-z0-9-]+$")
	revisionRE = regexp.MustCompile("^([0-9a-f]{40}|[0-9a-f]{64})$")
	digestRE   = regexp.MustCompile("^[0-9a-f]{64}$")
)

func list(s string, re *regexp.Regexp) ([]string, error) {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if !re.MatchString(v) || slices.Contains(out, v) {
			return nil, fmt.Errorf("bad or repeated value %q", v)
		}
		out = append(out, v)
	}
	return out, nil
}

func parseCard(file, raw string, pins map[string]string) (Order, error) {
	var c Order
	c.File = file
	parts := strings.Split(strings.TrimSpace(raw), "\n\n")
	head, meta, _ := strings.Cut(parts[0], "\n")
	c.ID, c.Title, _ = strings.Cut(head, " ")
	fields := strings.Split(meta, " | ")
	if len(parts) != 4 || len(fields) != 4 || !idRE.MatchString(c.ID) || c.Title == "" {
		return c, fmt.Errorf("malformed order %q", head)
	}
	c.Repo, c.Tier = fields[0], fields[1]
	c.Base = pins[c.Repo]
	if c.Base == "" || !slices.Contains(tiers, c.Tier) {
		return c, fmt.Errorf("unknown repo or tier")
	}
	var err error
	if fields[2] != "-" {
		if c.Needs, err = list(fields[2], idRE); err != nil {
			return c, err
		}
	}
	if c.Locks, err = list(fields[3], nameRE); err != nil {
		return c, err
	}
	for i, dst := range []*string{&c.Build, &c.Accept, &c.Return} {
		label := []string{"**Build** ", "**Accept** ", "**Return** "}[i]
		content, ok := strings.CutPrefix(parts[i+1], label)
		if !ok || strings.TrimSpace(content) == "" {
			return c, fmt.Errorf("missing %s", label)
		}
		*dst = content
	}
	return c, nil
}

func loadPlan() (*Plan, error) {
	p := &Plan{Pins: map[string]string{}}
	h := sha256.New()
	files, err := packet.ReadDir("orders")
	if err != nil {
		return nil, err
	}
	paths := []string{"pins.txt", "contracts.md"}
	for _, f := range files {
		paths = append(paths, "orders/"+f.Name())
	}
	for _, path := range paths {
		data, err := packet.ReadFile(path)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(h, "%s %d\n%s", path, len(data), data)
		switch path {
		case "pins.txt":
			for line := range strings.Lines(string(data)) {
				k, v, _ := strings.Cut(strings.TrimSpace(line), " ")
				if !nameRE.MatchString(k) || !revisionRE.MatchString(v) || p.Pins[k] != "" {
					return nil, fmt.Errorf("invalid or duplicate pin %q", k)
				}
				p.Pins[k] = v
			}
		case "contracts.md":
			continue
		default:
			blocks := strings.Split(string(data), "\n## ")
			if len(blocks) < 2 {
				return nil, fmt.Errorf("%s has no cards", path)
			}
			for _, block := range blocks[1:] {
				c, err := parseCard(path, block, p.Pins)
				if err != nil {
					return nil, fmt.Errorf("%s %s: %w", path, c.ID, err)
				}
				p.Orders = append(p.Orders, c)
			}
		}
	}
	p.Digest = fmt.Sprintf("%x", h.Sum(nil))
	slices.SortFunc(p.Orders, func(a, b Order) int {
		if a.Tier != b.Tier {
			return slices.Index(tiers, a.Tier) - slices.Index(tiers, b.Tier)
		}
		return strings.Compare(a.ID, b.ID)
	})
	return p, validate(p.Orders)
}

func validate(cards []Order) error {
	index := map[string]Order{}
	for _, c := range cards {
		if _, exists := index[c.ID]; exists {
			return fmt.Errorf("duplicate %s", c.ID)
		}
		if (len(c.Needs) == 0) != (c.ID == "LOCK") {
			return fmt.Errorf("only LOCK may start without prerequisites: %s", c.ID)
		}
		index[c.ID] = c
	}
	if index["LOCK"].Tier != "core" {
		return fmt.Errorf("missing core LOCK")
	}
	visiting, visited := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("cycle at %s", id)
		}
		if visited[id] {
			return nil
		}
		visiting[id] = true
		for _, d := range index[id].Needs {
			upstream, ok := index[d]
			if !ok || slices.Index(tiers, upstream.Tier) > slices.Index(tiers, index[id].Tier) {
				return fmt.Errorf("missing or lower-priority dependency %s -> %s", id, d)
			}
			if err := visit(d); err != nil {
				return err
			}
		}
		visiting[id], visited[id] = false, true
		return nil
	}
	for _, c := range cards {
		if err := visit(c.ID); err != nil {
			return err
		}
	}
	return nil
}

type entry struct{ status, ref string }
type state map[string]entry

func (p *Plan) readState(data string) (state, error) {
	header, body, _ := strings.Cut(data, "\n")
	if strings.TrimSpace(header) != "packet "+p.Digest {
		return nil, fmt.Errorf("missing or mismatched packet digest")
	}
	s := state{}
	for line := range strings.Lines(body) {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 3 || s[f[0]].status != "" || !slices.Contains([]string{"active", "held", "accepted"}, f[1]) ||
			(f[1] == "accepted" && !digestRE.MatchString(f[2])) {
			return nil, fmt.Errorf("invalid or repeated state row %q", line)
		}
		s[f[0]] = entry{f[1], f[2]}
	}
	seen := 0
	busy := map[string]string{}
	for _, c := range p.Orders {
		e, ok := s[c.ID]
		if !ok {
			continue
		}
		seen++
		if e.status == "held" {
			continue
		}
		if c.Tier == "gated" {
			return nil, fmt.Errorf("%s belongs to a separate authorization record", c.ID)
		}
		for _, d := range c.Needs {
			if s[d].status != "accepted" {
				return nil, fmt.Errorf("%s missing acceptance for %s", c.ID, d)
			}
		}
		if e.status == "active" {
			for _, k := range c.Locks {
				if busy[k] != "" {
					return nil, fmt.Errorf("active collision on %s between %s and %s", k, busy[k], c.ID)
				}
				busy[k] = c.ID
			}
		}
	}
	if seen != len(s) {
		return nil, fmt.Errorf("unknown order in state")
	}
	return s, nil
}

// Pick a deterministic compatible subset. A single conductor owns actual claims.
func (p *Plan) ready(s state, stretch bool) []Order {
	busy := map[string]bool{}
	reserve := func(c Order) {
		for _, k := range c.Locks {
			busy[k] = true
		}
	}
	for _, c := range p.Orders {
		if s[c.ID].status == "active" {
			reserve(c)
		}
	}
	out := []Order{}
	for _, c := range p.Orders {
		if s[c.ID].status != "" || c.Tier == "gated" || (c.Tier == "stretch" && !stretch) {
			continue
		}
		if slices.ContainsFunc(c.Needs, func(d string) bool { return s[d].status != "accepted" }) ||
			slices.ContainsFunc(c.Locks, func(k string) bool { return busy[k] }) {
			continue
		}
		reserve(c)
		out = append(out, c)
	}
	return out
}

func (p *Plan) board() string {
	var b strings.Builder
	fmt.Fprintln(&b, "# Dispatch board\n\nGenerated with `go run ./plans/one-night board`. Use [the conductor instructions](README.md) for live readiness. Each set assumes every earlier result was accepted. The Needs column alone gives hard prerequisites. Keep each listed lock exclusive through review. The final two sections are outside the default run.")
	render := func(title string, orders []Order) {
		fmt.Fprintf(&b, "\n## %s\n\n| Order | Repository | Tier | Needs | Exclusive locks | Work |\n|---|---|---|---|---|---|\n", title)
		for _, c := range orders {
			slug := strings.NewReplacer(" ", "-", "'", "", "’", "").Replace(strings.ToLower(c.ID + " " + c.Title))
			deps := strings.Join(c.Needs, ", ")
			if deps == "" {
				deps = "—"
			}
			fmt.Fprintf(&b, "| [%s](%s#%s) | %s | %s | %s | %s | %s |\n", c.ID, c.File, slug, c.Repo, c.Tier, deps, strings.Join(c.Locks, ", "), c.Title)
		}
	}
	s := state{}
	for n := 0; ; n++ {
		next := p.ready(s, false)
		if len(next) == 0 {
			break
		}
		unit := "orders"
		if len(next) == 1 {
			unit = "order"
		}
		render(fmt.Sprintf("Set %d · %d %s", n, len(next), unit), next)
		for _, c := range next {
			s[c.ID] = entry{status: "accepted"}
		}
	}
	for _, tier := range []string{"stretch", "gated"} {
		var rows []Order
		for _, c := range p.Orders {
			if c.Tier == tier {
				rows = append(rows, c)
			}
		}
		render(map[string]string{"stretch": "Optional backlog", "gated": "Separate authorization"}[tier], rows)
	}
	return b.String()
}

func (p *Plan) brief(c Order, s state) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\nImplement only this order in WillBeebe/%s. Read plans/one-night/README.md and contracts.md at the supplied Catena handoff commit. Check the target AGENTS.md. Start from the conductor's clean integration base containing the accepted changes.\n\n", c.ID, c.Title, c.Repo)
	fmt.Fprintf(&b, "- Packet SHA-256 `%s`\n- Original %s base `%s`\n- Exclusive locks `%s`\n", p.Digest, c.Repo, c.Base, strings.Join(c.Locks, ", "))
	for _, d := range c.Needs {
		fmt.Fprintf(&b, "- Verify %s handback SHA-256 `%s`\n", d, s[d].ref)
	}
	fmt.Fprintf(&b, "\n**Build** %s\n\n**Accept** %s\n\n**Return** %s\n", c.Build, c.Accept, c.Return)
	fmt.Fprintln(&b, "\nUse only granted paths, synthetic inputs and approved execution boundaries. Keep defaults off. Leave user worktrees, live data, publication, external spending and releases untouched. Return the contracts.md handback with evidence and an independent witness. If a gate fails, stop this order and report the first counterexample and the smallest missing input.")
	return b.String()
}

func run() error {
	path := flag.String("state", "", "conductor snapshot")
	stretch := flag.Bool("stretch", false, "include optional work")
	flag.Parse()
	if (flag.Arg(0) == "brief" && flag.NArg() != 2) || (flag.Arg(0) != "brief" && flag.NArg() != 1) {
		return fmt.Errorf("usage: [-state file] [-stretch] check|init|board|json|ready|brief ID")
	}
	p, err := loadPlan()
	if err != nil {
		return err
	}
	s := state{}
	if *path != "" {
		data, err := os.ReadFile(*path)
		if err != nil {
			return err
		}
		s, err = p.readState(string(data))
		if err != nil {
			return err
		}
	}
	switch flag.Arg(0) {
	case "init":
		fmt.Println("packet", p.Digest)
	case "check":
		fmt.Printf("%d orders, %d pinned repositories, %d state rows, packet %s\n", len(p.Orders), len(p.Pins), len(s), p.Digest)
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(p)
	case "board":
		fmt.Print(p.board())
	case "ready":
		for _, c := range p.ready(s, *stretch) {
			fmt.Printf("%s\t%s\t%s\t%s\t%s\n", c.ID, c.Repo, c.Tier, strings.Join(c.Locks, ","), c.Title)
		}
	case "brief":
		for _, c := range p.ready(s, *stretch) {
			if c.ID == flag.Arg(1) {
				fmt.Print(p.brief(c, s))
				return nil
			}
		}
		return fmt.Errorf("%q is outside the current ready set", flag.Arg(1))
	default:
		return fmt.Errorf("unknown command %q", flag.Arg(0))
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
