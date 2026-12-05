package population

import (
	"reflect"
	"slices"
	"testing"

	"github.com/altnovatrail/engine"
	"github.com/altnovatrail/sim/internal/invariant"
	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/pack"
	"github.com/altnovatrail/sim/internal/published"
	"github.com/altnovatrail/sim/internal/run"
	"github.com/altnovatrail/sim/internal/seed"
	"github.com/altnovatrail/sim/internal/synthetic"
)

// modulesOf gives the modules of a graph from a map of modules by ID.
func modulesOf(t *testing.T, ms map[string]*pack.Module, ids ...string) []*pack.Module {
	t.Helper()
	var out []*pack.Module
	for _, id := range ids {
		m, ok := ms[id]
		if !ok {
			t.Fatalf("no module %s", id)
		}
		out = append(out, m)
	}
	return out
}

// The populations of the goal: found by name and in no run of all the populations; T-area the
// learners of T-none on both maths with the area set; TD- the learners of their D- twins with the
// area set, of fairness against TD-grade3.
func TestGoals(t *testing.T) {
	want := []struct {
		name, twin, units string
		sets              Item
		watches           []Item
		graphs            [][]string
	}{
		{GoalTwin, "", GoalTwin, "", []Item{AreaItem}, anchored},
		{"T-area", GoalTwin, GoalTwin, AreaItem, []Item{AreaItem}, anchored},
		{"TD-grade1", "D-grade1", Reference, AreaItem, nil, olympiad},
		{GoalReference, Reference, Reference, AreaItem, nil, olympiad},
		{"TD-grade5", "D-grade5", Reference, AreaItem, nil, olympiad},
	}
	if len(Goals) != len(want) {
		t.Fatalf("%d populations of the goal, want %d", len(Goals), len(want))
	}
	for i, w := range want {
		p := Goals[i]
		if p.Name != w.name || p.Twin != w.twin || p.Units() != w.units || p.Sets != w.sets || !slices.Equal(p.Watches, w.watches) || !reflect.DeepEqual(p.Graphs, w.graphs) || p.Limit != run.Maths {
			t.Errorf("population %d: %+v, units of %s", i, p, p.Units())
		}
		if got, ok := Named(p.Name); !ok || got.Name != p.Name {
			t.Errorf("Named(%q) = %v, %v", p.Name, got.Name, ok)
		}
		if slices.ContainsFunc(All(), func(q Population) bool { return q.Name == p.Name }) {
			t.Errorf("All() has %s", p.Name)
		}
		if p.Fair() != (len(p.Graphs[0]) == 1) || p.Fair() && p.Reference != GoalReference {
			t.Errorf("%s: of fairness %v against %q", p.Name, p.Fair(), p.Reference)
		}
	}
	if _, ok := Named("T-skill"); ok {
		t.Error("a population of the goal on a skill")
	}
	// The learners of T-none grow as G2-half's, the levels of the two maths linked as A-linked's; those
	// of TD- are their D- twins'.
	g2, _ := Named("G2-half")
	a := g2.Assumptions(0)
	a.LevelCorrelation = 0.7
	if got := Goals[0].Assumptions(0); got != a {
		t.Errorf("the learner of the goal: %+v", got)
	}
	for _, p := range Goals[2:] {
		twin, _ := Named(p.Twin)
		if p.Assumptions(0) != twin.Assumptions(0) {
			t.Errorf("%s: a learner not of %s", p.Name, p.Twin)
		}
	}
}

// On the published packages the area is numbers, every skill's fallback, on both maths and on each
// alone; on the synthetic sheet and workbook it is numbers, which both hold, and on the essays
// language.
func TestGoalAreas(t *testing.T) {
	pub, err := published.Modules()
	if err != nil {
		t.Fatal(err)
	}
	syn, err := synthetic.Modules()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		mods []*pack.Module
		area string
	}{
		{"both maths", modulesOf(t, pub, Olympiad, Grade3), "numbers"},
		{"olympiad", modulesOf(t, pub, Olympiad), "numbers"},
		{"school", modulesOf(t, pub, Grade3), "numbers"},
		{"synthetic", modulesOf(t, syn, synthetic.Sheet, synthetic.Workbook), "numbers"},
		{"essays", modulesOf(t, syn, synthetic.Essays), "language"},
	}
	for _, c := range cases {
		area, ok := AreaOf(c.mods)
		if !ok || area != c.area {
			t.Errorf("%s: the area %q, %v; want %q", c.name, area, ok, c.area)
		}
	}
	// The area that holds skills in the most modules goes first, though another holds more skills.
	sheet := *syn[synthetic.Sheet]
	sheet.Areas = []engine.SkillArea{{Skill: synthetic.Sheet + "/skill/choosing", Area: "logic"}, {Skill: synthetic.Sheet + "/skill/counting", Area: "logic"}, {Skill: synthetic.Sheet + "/skill/proving", Area: "logic"}, {Skill: synthetic.Sheet + "/skill/on-anchor", Area: "numbers"}}
	wb := *syn[synthetic.Workbook]
	wb.Areas = []engine.SkillArea{{Skill: synthetic.Workbook + "/skill/compare", Area: "numbers"}}
	if area, _ := AreaOf([]*pack.Module{&sheet, &wb}); area != "numbers" {
		t.Errorf("the area %q, want numbers, in both modules", area)
	}
	if area, _ := AreaOf([]*pack.Module{&sheet}); area != "logic" {
		t.Errorf("the area %q, want logic, with three skills", area)
	}
	// No skill with a verdict in an area: no area, and a population of the goal stops there.
	none := *syn[synthetic.Sheet]
	none.Areas = nil
	if area, ok := AreaOf([]*pack.Module{&none}); ok {
		t.Errorf("the area %q of a module with none", area)
	}
	for _, p := range Goals[:2] {
		if _, _, err := p.Goal([]*pack.Module{&none}); err == nil {
			t.Errorf("%s: a goal on a module with no area", p.Name)
		}
	}
	goal, watches, err := Goals[0].Goal(modulesOf(t, pub, Olympiad, Grade3))
	if err != nil || goal != "" || !slices.Equal(watches, []string{"numbers"}) {
		t.Errorf("T-none sets %q and watches %v, %v", goal, watches, err)
	}
	goal, watches, err = Goals[1].Goal(modulesOf(t, pub, Olympiad, Grade3))
	if err != nil || goal != "numbers" || !slices.Equal(watches, []string{"numbers"}) {
		t.Errorf("T-area sets %q and watches %v, %v", goal, watches, err)
	}
	if _, err := GoalArea("skill", nil); err == nil {
		t.Error("a goal of no kind")
	}
}

// Each population of the goal runs on the synthetic modules with the invariants holding: the
// learners who set the area take choices toward it, its input gives the area until the goal ends by
// its result and none after, and every watched area has its time recorded; the twin takes none.
func TestGoalsRun(t *testing.T) {
	syn, err := synthetic.Modules()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range Goals {
		mods := modulesOf(t, syn, synthetic.Sheet, synthetic.Workbook)
		if p.Fair() {
			mods = modulesOf(t, syn, synthetic.Sheet)
		}
		goal, watches, err := p.Goal(mods)
		if err != nil {
			t.Fatal(err)
		}
		toGoal, atOnce := 0, 0
		for n := range 2 {
			l, err := learner.New(seed.Working, p.Units(), n, mods, p.Assumptions(n))
			if err != nil {
				t.Fatal(err)
			}
			r, err := run.New(l, mods, p.Limit)
			if err != nil {
				t.Fatal(err)
			}
			rec, err := r.Aim(goal, watches).All()
			if err != nil {
				t.Fatalf("%s: %v", p.Name, err)
			}
			for _, b := range invariant.Check(rec) {
				t.Errorf("%s: %s", p.Name, b)
			}
			ended := false
			for _, s := range rec.Steps {
				ended = ended || s.Input.Goal != goal
				if want := map[bool]string{false: goal}[ended]; s.Input.Goal != want {
					t.Fatalf("%s: the goal %q in the input, want %q", p.Name, s.Input.Goal, want)
				}
				if s.Choice.Reason == engine.ReasonToGoal {
					toGoal++
				}
			}
			if rec.Ended == 0 {
				atOnce++
			}
			if len(rec.Goal) != len(watches) {
				t.Fatalf("%s: %d areas recorded, want %d", p.Name, len(rec.Goal), len(watches))
			}
			for i, g := range rec.Goal {
				if g.Area != watches[i] || len(g.Skills) == 0 || g.Answers > rec.Answers || (rec.Ended >= 0) != ended {
					t.Errorf("%s: %+v of %d answers, the goal ended %v", p.Name, g, rec.Answers, ended)
				}
			}
		}
		// On the sheet alone a learner of grade 1 has nothing of the area within reach at the first
		// choice: the goal ends at once.
		if grade1 := p.Name == "TD-grade1"; (toGoal > 0) != (p.Sets != "" && !grade1) || (atOnce == 2) != grade1 {
			t.Errorf("%s: %d choices toward the goal, %d goals ended at once", p.Name, toGoal, atOnce)
		}
	}
}
