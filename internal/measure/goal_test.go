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

// The trace of the goal gives the watched area its time, the censored length when it never came,
// and E8 on the modules the area does not lead to: none for an area both modules hold, the
// short items when their skills are in another area. A run that watches nothing has no trace.
func TestGoaled(t *testing.T) {
	ms, err := synthetic.Modules()
	if err != nil {
		t.Fatal(err)
	}
	short := *ms[synthetic.ShortItems]
	short.Areas = slices.Clone(short.Areas)
	for i := range short.Areas {
		short.Areas[i].Area = "logic"
	}
	a := learner.Base()
	a.LearnLevel, a.LearnSkill, a.LearnReturn = 0.005, 0.01, 0.01
	for k, mods := range [][]*pack.Module{{ms[synthetic.Sheet], ms[synthetic.ShortItems]}, {ms[synthetic.Sheet], &short}} {
		for n := range 3 {
			l, err := learner.New(seed.Working, "T-none", n, mods, a)
			if err != nil {
				t.Fatal(err)
			}
			r, err := run.New(l, mods, run.Maths)
			if err != nil {
				t.Fatal(err)
			}
			rec, err := r.Aim("numbers", []string{"numbers"}).All()
			if err != nil {
				t.Fatal(err)
			}
			tr := Goaled(rec)
			if tr == nil || len(tr.Items) != 1 || tr.Items[0].Item != "area numbers" {
				t.Fatalf("learner %d: the trace %+v", n, tr)
			}
			g := tr.Items[0]
			want := rec.Goal[0].Answers
			if want < 0 {
				want = GoalLength
			}
			if g.Answers != want || g.Reached != (rec.Goal[0].Answers >= 0) || !slices.Equal(g.Skills, rec.Goal[0].Skills) {
				t.Errorf("learner %d: %+v, the run's %+v", n, g, rec.Goal[0])
			}
			if k == 0 {
				if len(g.Outside) != 0 || g.Retained != 0 || g.Reviews != 0 {
					t.Errorf("learner %d: outside the area of both %+v", n, g)
				}
				continue
			}
			reviews := 0
			for _, st := range rec.Steps {
				if gives(st) && (st.Choice.Reason == engine.ReasonRepetition || st.Choice.Reason == engine.ReasonProbe) && strings.HasPrefix(st.Choice.ID, synthetic.ShortItems+"/") {
					reviews++
				}
			}
			if !slices.Equal(g.Outside, []string{synthetic.ShortItems}) || g.Reviews != reviews || g.Retained > 4 || g.Retention > float64(g.Retained) {
				t.Errorf("learner %d: outside the area of the sheet %+v, %d reviews", n, g, reviews)
			}
		}
	}
	if Goaled(&run.Record{}) != nil {
		t.Error("a trace of a run that watches nothing")
	}
}

// A cell of pairs reads E7.ratio as the mean time with the goal over the mean with none, the
// censored learner counted at the run's length, and each side's numbers; E8.retention is read only
// where a skill outside was mastered, and E8 at all only where the area leaves a module outside.
func TestGoalPairs(t *testing.T) {
	reach := func(answers int, retention float64, retained, reviews int, outside ...string) GoalReach {
		return GoalReach{Answers: min(answers, GoalLength), Reached: answers < GoalLength, Retention: retention, Retained: retained, Reviews: reviews, Outside: outside}
	}
	var pairs, inside []Sums
	for n := range 40 {
		goal, none := reach(50+n%5, 0, 0, 1, "o"), reach(100, 0.8, 2, 3, "o")
		if n%4 == 0 {
			none = reach(GoalLength, 0.9, 1, 2, "o")
		}
		pairs = append(pairs, GoalPair(goal, none))
		inside = append(inside, GoalPair(reach(60, 0, 0, 0), reach(80, 0, 0, 0)))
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
	vs = Read("T-none/x", []string{"novatrail/olympiad-math"}, inside, GoalPairNumbers())
	if !vs[0].Read || math.Abs(vs[0].Value-0.75) > 1e-12 || vs[3].Read || vs[4].Read || vs[7].Read || vs[8].Read {
		t.Errorf("an area that leaves no module outside: %+v", vs)
	}
	if got := GoalNumbers(); len(got) != 4 || got[0].Name != "E7.answers" {
		t.Errorf("the numbers of one side: %v", got)
	}
	if ItemName("logic") != "area logic" {
		t.Error("the name of the area")
	}
}

// An area leads into a module only by its skills with a verdict, as the goal's lists hold no other.
func TestInside(t *testing.T) {
	m := engine.Module{
		Graph: learnermodel.Graph{Module: "m", Skills: []learnermodel.Skill{
			{ID: "m/skill/a", Assessability: learnermodel.AssessabilityNone},
			{ID: "m/skill/b", Assessability: learnermodel.AssessabilityVerdict},
		}},
		Areas: []engine.SkillArea{{Skill: "m/skill/a", Area: "language"}, {Skill: "m/skill/b", Area: "numbers"}},
	}
	for area, want := range map[string]bool{"language": false, "numbers": true, "logic": false} {
		if inside(m, area) != want {
			t.Errorf("%s inside: %v", area, !want)
		}
	}
}
