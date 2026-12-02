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

// The populations of the goal: found by name and in no run of all the populations; T-area and
// T-skill the learners of T-none on both maths with one item set; TD- the learners of their D- twins
// with the far skill set, of fairness against TD-grade3.
func TestGoals(t *testing.T) {
	want := []struct {
		name, twin, units string
		sets, watches     []Item
		graphs            [][]string
	}{
		{GoalTwin, "", GoalTwin, nil, []Item{AreaItem, SkillItem}, anchored},
		{"T-area", GoalTwin, GoalTwin, []Item{AreaItem}, []Item{AreaItem}, anchored},
		{"T-skill", GoalTwin, GoalTwin, []Item{SkillItem}, []Item{SkillItem}, anchored},
		{"TD-grade1", "D-grade1", Reference, []Item{SkillItem}, nil, olympiad},
		{GoalReference, Reference, Reference, []Item{SkillItem}, nil, olympiad},
		{"TD-grade5", "D-grade5", Reference, []Item{SkillItem}, nil, olympiad},
	}
	if len(Goals) != len(want) {
		t.Fatalf("%d populations of the goal, want %d", len(Goals), len(want))
	}
	for i, w := range want {
		p := Goals[i]
		if p.Name != w.name || p.Twin != w.twin || p.Units() != w.units || !slices.Equal(p.Sets, w.sets) || !slices.Equal(p.Watches, w.watches) || !reflect.DeepEqual(p.Graphs, w.graphs) || p.Limit != run.Maths {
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
	// The learners of T-none grow as G2-half's, the levels of the two maths linked as A-linked's; those
	// of TD- are their D- twins'.
	g2, _ := Named("G2-half")
	a := g2.Assumptions(0)
	a.LevelCorrelation = 0.7
	if got := Goals[0].Assumptions(0); got != a {
		t.Errorf("the learner of the goal: %+v", got)
	}
	for _, p := range Goals[3:] {
		twin, _ := Named(p.Twin)
		if p.Assumptions(0) != twin.Assumptions(0) {
			t.Errorf("%s: a learner not of %s", p.Name, p.Twin)
		}
	}
}

// On the published packages the area is numbers, every skill's fallback, and the far skill the one
// of grade 3 with the most prerequisites: comparing fractions on both maths, where it ties with
// weighing and pouring and goes first by its ID, and weighing and pouring on olympiad maths alone.
// On the synthetic sheet and workbook it is numbers, which both hold, and the end of the
// workbook's chain.
func TestGoalItems(t *testing.T) {
	pub, err := published.Modules()
	if err != nil {
		t.Fatal(err)
	}
	syn, err := synthetic.Modules()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name        string
		mods        []*pack.Module
		area, skill string
	}{
		{"both maths", modulesOf(t, pub, Olympiad, Grade3), "numbers", Grade3 + "/skill/comparing-fractions"},
		{"olympiad", modulesOf(t, pub, Olympiad), "numbers", Olympiad + "/skill/algorithms-weighing-pouring"},
		{"school", modulesOf(t, pub, Grade3), "numbers", Grade3 + "/skill/comparing-fractions"},
		{"synthetic", modulesOf(t, syn, synthetic.Sheet, synthetic.Workbook), "numbers", synthetic.Workbook + "/skill/compare"},
		{"essays", modulesOf(t, syn, synthetic.Essays), "language", ""},
	}
	for _, c := range cases {
		area, ok := AreaOf(c.mods)
		if !ok || area != c.area {
			t.Errorf("%s: the area %q, %v; want %q", c.name, area, ok, c.area)
		}
		skill, ok := FarSkill(c.mods)
		if skill != c.skill || ok != (c.skill != "") {
			t.Errorf("%s: the far skill %q, %v; want %q", c.name, skill, ok, c.skill)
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
	p, _ := Named("T-skill")
	if _, _, err := p.Goal(modulesOf(t, syn, synthetic.Essays)); err == nil {
		t.Error("a far skill of the essays, which name no grade")
	}
	sets, watches, err := Goals[0].Goal(modulesOf(t, pub, Olympiad, Grade3))
	if err != nil || sets != nil || !slices.Equal(watches, []engine.GoalItem{{Area: "numbers"}, {Skill: Grade3 + "/skill/comparing-fractions"}}) {
		t.Errorf("T-none sets %v and watches %v, %v", sets, watches, err)
	}
	if _, err := GoalItem("subject", nil); err == nil {
		t.Error("an item of no kind")
	}
}

// Each population of the goal runs on the synthetic modules with the invariants holding: the
// learners who set an item take choices toward it, and every watched item has its time recorded;
// the twin takes none.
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
		sets, watches, err := p.Goal(mods)
		if err != nil {
			t.Fatal(err)
		}
		toGoal := 0
		for n := range 2 {
			l, err := learner.New(seed.Working, p.Units(), n, mods, p.Assumptions(n))
			if err != nil {
				t.Fatal(err)
			}
			r, err := run.New(l, mods, p.Limit)
			if err != nil {
				t.Fatal(err)
			}
			rec, err := r.Aim(sets, watches).All()
			if err != nil {
				t.Fatalf("%s: %v", p.Name, err)
			}
			for _, b := range invariant.Check(rec) {
				t.Errorf("%s: %s", p.Name, b)
			}
			for _, s := range rec.Steps {
				if !slices.Equal(s.Input.Goal, sets) {
					t.Fatalf("%s: the goal %v in the input, want %v", p.Name, s.Input.Goal, sets)
				}
				if s.Choice.Reason == engine.ReasonToGoal {
					toGoal++
				}
			}
			if len(rec.Goal) != len(watches) {
				t.Fatalf("%s: %d items recorded, want %d", p.Name, len(rec.Goal), len(watches))
			}
			for i, g := range rec.Goal {
				if g.Item != watches[i] || len(g.Skills) == 0 || g.Answers > rec.Answers {
					t.Errorf("%s: %+v of %d answers", p.Name, g, rec.Answers)
				}
			}
		}
		if (toGoal > 0) != (len(p.Sets) > 0) {
			t.Errorf("%s: %d choices toward the goal", p.Name, toGoal)
		}
	}
}
