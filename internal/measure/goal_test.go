package measure

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/pack"
	"github.com/altnovatrail/sim/internal/run"
	"github.com/altnovatrail/sim/internal/seed"
	"github.com/altnovatrail/sim/internal/synthetic"
)

// The trace of the goal gives each watched item its time, the censored length when it never came,
// and E8 on the modules the item does not lead to: none for an area both modules hold, the sheet
// for the far skill of the workbook. A run that watches nothing has no trace.
func TestGoaled(t *testing.T) {
	ms, err := synthetic.Modules()
	if err != nil {
		t.Fatal(err)
	}
	mods := []*pack.Module{ms[synthetic.Sheet], ms[synthetic.Workbook]}
	far := engine.GoalItem{Skill: synthetic.Workbook + "/skill/compare"}
	watches := []engine.GoalItem{{Area: "numbers"}, far}
	a := learner.Base()
	a.LearnLevel, a.LearnSkill, a.LearnReturn = 0.005, 0.01, 0.01
	for n := range 3 {
		l, err := learner.New(seed.Working, "T-none", n, mods, a)
		if err != nil {
			t.Fatal(err)
		}
		r, err := run.New(l, mods, run.Maths)
		if err != nil {
			t.Fatal(err)
		}
		rec, err := r.Aim([]engine.GoalItem{far}, watches).All()
		if err != nil {
			t.Fatal(err)
		}
		tr := Goaled(rec)
		if tr == nil || len(tr.Items) != 2 || tr.Items[0].Item != "area numbers" || tr.Items[1].Item != "skill "+far.Skill {
			t.Fatalf("learner %d: the trace %+v", n, tr)
		}
		for i, g := range tr.Items {
			want := rec.Goal[i].Answers
			if want < 0 {
				want = GoalLength
			}
			if g.Answers != want || g.Reached != (rec.Goal[i].Answers >= 0) || !slices.Equal(g.Skills, rec.Goal[i].Skills) {
				t.Errorf("learner %d, %s: %+v, the run's %+v", n, g.Item, g, rec.Goal[i])
			}
		}
		area, skill := tr.Items[0], tr.Items[1]
		if len(area.Outside) != 0 || area.Retained != 0 || area.Reviews != 0 {
			t.Errorf("learner %d: outside the area %+v", n, area)
		}
		reviews := 0
		for _, st := range rec.Steps {
			if gives(st) && (st.Choice.Reason == engine.ReasonRepetition || st.Choice.Reason == engine.ReasonProbe) && strings.HasPrefix(st.Choice.ID, synthetic.Sheet+"/") {
				reviews++
			}
		}
		if !slices.Equal(skill.Outside, []string{synthetic.Sheet}) || skill.Reviews != reviews || skill.Retained > 4 || skill.Retention > float64(skill.Retained) {
			t.Errorf("learner %d: outside the far skill %+v, %d reviews", n, skill, reviews)
		}
	}
	if Goaled(&run.Record{}) != nil {
		t.Error("a trace of a run that watches nothing")
	}
}

// A cell of pairs reads E7.ratio as the mean time with the goal over the mean with none, the
// censored learner counted at the run's length, and each side's numbers; E8.retention is read only
// where a skill outside was mastered.
func TestGoalPairs(t *testing.T) {
	reach := func(answers int, retention float64, retained, reviews int) GoalReach {
		return GoalReach{Answers: min(answers, GoalLength), Reached: answers < GoalLength, Retention: retention, Retained: retained, Reviews: reviews}
	}
	var pairs []Sums
	for n := range 40 {
		goal, none := reach(50+n%5, 0, 0, 1), reach(100, 0.8, 2, 3)
		if n%4 == 0 {
			none = reach(GoalLength, 0.9, 1, 2)
		}
		pairs = append(pairs, GoalPair(goal, none))
	}
	vs := Read("T-none/x", []string{"novatrail/olympiad-math"}, pairs, GoalPairNumbers())
	names := []string{"E7.ratio", "goal.E7.answers", "goal.E7.never", "goal.E8.retention", "goal.E8.reviews", "none.E7.answers", "none.E7.never", "none.E8.retention", "none.E8.reviews"}
	for k, v := range vs {
		if v.Name != names[k] {
			t.Fatalf("number %d is %s, want %s", k, v.Name, names[k])
		}
	}
	// The goal: 50 to 54, a mean of 52; with none, 100 for three in four and 200 for the rest.
	if r := vs[0]; !r.Read || math.Abs(r.Value-52.0/125) > 1e-12 || r.High >= 1 || r.Low > r.Value {
		t.Errorf("E7.ratio %+v", r)
	}
	if vs[2].Value != 0 || vs[6].Value != 0.25 || vs[3].Read || math.Abs(vs[7].Value-(30*0.8+10*0.9)/70) > 1e-12 || vs[4].Value != 1 || vs[8].Value != 2.75 {
		t.Errorf("the sides: %+v", vs[1:])
	}
	if got := GoalNumbers(); len(got) != 4 || got[0].Name != "E7.answers" {
		t.Errorf("the numbers of one side: %v", got)
	}
	if ItemName(engine.GoalItem{Area: "logic"}) != "area logic" || ItemName(engine.GoalItem{Skill: "m/skill/x"}) != "skill m/skill/x" {
		t.Error("the names of the items")
	}
}

// An area leads into a module only by its skills with a verdict, as the goal's lists hold no other;
// a skill, into its own module.
func TestInside(t *testing.T) {
	m := engine.Module{
		Graph: learnermodel.Graph{Module: "m", Skills: []learnermodel.Skill{
			{ID: "m/skill/a", Assessability: learnermodel.AssessabilityRubric},
			{ID: "m/skill/b", Assessability: learnermodel.AssessabilityVerdict},
		}},
		Areas: []engine.SkillArea{{Skill: "m/skill/a", Area: "language"}, {Skill: "m/skill/b", Area: "numbers"}},
	}
	for item, want := range map[engine.GoalItem]bool{
		{Area: "language"}: false, {Area: "numbers"}: true, {Area: "logic"}: false,
		{Skill: "m/skill/x"}: true, {Skill: "n/skill/b"}: false,
	} {
		if inside(m, item) != want {
			t.Errorf("%+v inside: %v", item, !want)
		}
	}
}
