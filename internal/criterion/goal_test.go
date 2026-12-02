package criterion

import (
	"bytes"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/altnovatrail/sim/internal/bench"
	"github.com/altnovatrail/sim/internal/measure"
	"github.com/altnovatrail/sim/internal/population"
	"github.com/altnovatrail/sim/internal/seed"
)

// both is the graph of the populations of the goal: the two maths together.
var both = []string{population.Olympiad, population.Grade3}

// goalRun gives a run of the goal: T-none watching the area and the far skill, T-area and T-skill
// with them set, the learner n reaching each item after answers(population, item, n) — at
// measure.GoalLength or beyond, never —, and the cells of fairness by the grade with no goal and
// with it, the learner n of a grade under the goal apart from the reference by 2.5 until the answer
// from(n).
func goalRun(answers func(pop, item string, n int) int, from func(n int) int) *bench.File {
	f := withFairness(bare("engine", seed.Working, baseSide, false), olympiad, soon, even)
	items := map[string][]string{population.GoalTwin: {"area numbers", "skill x"}, "T-area": {"area numbers"}, "T-skill": {"skill x"}}
	for _, pop := range []string{population.GoalTwin, "T-area", "T-skill"} {
		for n := range learners {
			tr := &measure.GoalTrace{}
			for _, it := range items[pop] {
				a := answers(pop, it, n)
				r := measure.GoalReach{Item: it, Skills: []string{"x"}, Answers: min(a, measure.GoalLength), Reached: a < measure.GoalLength, Outside: []string{}, Reviews: n % 3}
				if it == "skill x" {
					r.Outside, r.Retention, r.Retained = []string{population.Olympiad}, 0.9, 1
				}
				tr.Items = append(tr.Items, r)
			}
			f.Lines = append(f.Lines, bench.Line{Population: pop, Graph: both, N: n, Sums: measure.Sums{"learners": 1}, Oracle: measure.Sums{"learners": 1}, Goal: tr})
		}
	}
	for _, p := range population.Goals {
		if !p.Fair() {
			continue
		}
		for n := range learners {
			tr := &measure.Trace{Bands: []int{1, 1, 1}}
			for k := range measure.FairLength {
				x := 0.0
				if p.Name != population.GoalReference && k < from(n) {
					x = 2.5
				}
				tr.Levels = append(tr.Levels, x)
			}
			f.Lines = append(f.Lines, bench.Line{Population: p.Name, Graph: olympiad, N: n, Sums: measure.Sums{"learners": 1}, Oracle: measure.Sums{"learners": 1}, Fair: tr})
		}
	}
	return f
}

// faster has the goal reach each item in 60 answers, and the twin the area in 100 to 102 and the
// far skill in 150, but for one learner in four, who never does.
func faster(pop, item string, n int) int {
	switch {
	case pop != population.GoalTwin:
		return 60
	case item == "area numbers":
		return 100 + n%3
	case n%4 == 0:
		return measure.GoalLength
	}
	return 150
}

// evaluateGoal evaluates a run of the goal with the decisive run lowered to the test's learners.
func evaluateGoal(t *testing.T, f *bench.File, exact bool) (*GoalResult, error) {
	t.Helper()
	prior := decisive
	decisive = learners
	t.Cleanup(func() { decisive = prior })
	return EvaluateGoal(GoalEvaluation{Name: "goal-1", Date: "2026-12-02", Version: "v0.1.30", Digest: "abc", Run: f, Exact: exact})
}

// The goal holds when the time to each item with it set is shorter than with none at the high end
// of the interval of the ratio, fair holds under the goal, and the gate held to the bit; the report
// gives the numbers and the paragraph for the DPIA.
func TestEvaluateGoal(t *testing.T) {
	r, err := evaluateGoal(t, goalRun(faster, func(int) int { return 0 }), true)
	if err != nil {
		t.Fatal(err)
	}
	if !r.All || len(r.Cells) != 2 || r.Cells[0].Cell != "T-area/"+strings.Join(both, "+") || r.Cells[1].Item != "skill x" {
		t.Fatalf("a goal that holds: %+v, %v", r.Cells, r.Holds)
	}
	area, skill := r.Cells[0].Numbers, r.Cells[1].Numbers
	// The twin's mean on the area is 101, on the far skill 150 for three in four and 200 for the rest.
	if want := 60.0 / 101; area[0].Name != "E7.ratio" || area[0].Value != want || area[0].High >= 1 {
		t.Errorf("E7.ratio of the area: %+v, want %v", area[0], want)
	}
	if skill[0].Value != 60.0/162.5 || skill[2].Value != 0 || skill[6].Value != 0.25 || math.Abs(skill[3].Value-0.9) > 1e-9 || !skill[3].Read || area[3].Read {
		t.Errorf("the far skill: ratio %v, never %v and %v, retention %+v; the area's retention %+v", skill[0].Value, skill[2].Value, skill[6].Value, skill[3], area[3])
	}
	if len(r.Fair) != 6 || slices.ContainsFunc(r.Fair, func(k Check) bool { return !k.Met || !strings.HasPrefix(k.Cell, "D-grade") }) {
		t.Errorf("fair under the goal: %+v", r.Fair)
	}
	var b bytes.Buffer
	if err := r.Write(&b); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"holds the criterion", "| 1. E7.ratio of T-area/", "0.594", "| 4. the gate to the bit", "## For spec's DPIA", "E8.reviews"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, b.String())
		}
	}
}

// Each condition fails alone: a goal no faster on the area, a grade that comes later under the
// goal, a gate not to the bit; and the report says so.
func TestEvaluateGoalFails(t *testing.T) {
	same := func(pop, item string, n int) int {
		if item == "area numbers" {
			return 100 + n%3
		}
		return faster(pop, item, n)
	}
	for name, c := range map[string]struct {
		f     *bench.File
		exact bool
		fails int
	}{
		"no faster": {goalRun(same, func(int) int { return 0 }), true, 0},
		"unfair":    {goalRun(faster, func(n int) int { return 10 + n }), true, 2},
		"not exact": {goalRun(faster, func(int) int { return 0 }), false, 3},
	} {
		r, err := evaluateGoal(t, c.f, c.exact)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if r.All || r.Holds[c.fails] || slices.Contains(slices.Delete(slices.Clone(r.Holds[:]), c.fails, c.fails+1), false) {
			t.Errorf("%s: holds %v", name, r.Holds)
		}
		var b bytes.Buffer
		if err := r.Write(&b); err != nil || !strings.Contains(b.String(), "does not hold the criterion") {
			t.Errorf("%s: %v\n%s", name, err, b.String())
		}
	}
}

// The evaluation refuses a run without a cell of the goal, without the cells of fairness under the
// goal, with too few learners, or one that breaks an invariant.
func TestEvaluateGoalRefuses(t *testing.T) {
	drop := func(pop string) *bench.File {
		f := goalRun(faster, func(int) int { return 0 })
		f.Lines = slices.DeleteFunc(f.Lines, func(l bench.Line) bool { return l.Population == pop })
		return f
	}
	broken := goalRun(faster, func(int) int { return 0 })
	broken.Lines[0].Breaches = []string{"I2: a code"}
	for name, f := range map[string]*bench.File{
		"no T-skill":    drop("T-skill"),
		"no TD-grade5":  drop("TD-grade5"),
		"no D-grade1":   drop("D-grade1"),
		"a breach":      broken,
		"no trace":      func() *bench.File { f := drop("x"); f.Lines[len(f.Lines)-1-3*learners].Goal = nil; return f }(),
		"under ceiling": func() *bench.File { f := drop("x"); f.Header.Rule = "ceiling"; return f }(),
	} {
		if _, err := evaluateGoal(t, f, true); !errors.Is(err, ErrCriterion) {
			t.Errorf("%s: %v", name, err)
		}
	}
	prior := decisive
	decisive = learners + 1
	t.Cleanup(func() { decisive = prior })
	if _, err := EvaluateGoal(GoalEvaluation{Name: "goal-1", Date: "2026-12-02", Digest: "abc", Run: goalRun(faster, func(int) int { return 0 })}); !errors.Is(err, ErrCriterion) {
		t.Errorf("too few learners: %v", err)
	}
	if _, err := EvaluateGoal(GoalEvaluation{Run: goalRun(faster, func(int) int { return 0 })}); !errors.Is(err, ErrCriterion) {
		t.Errorf("no name: %v", err)
	}
}
