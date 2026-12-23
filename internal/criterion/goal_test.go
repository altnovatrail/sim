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

// goalRun gives a run of the goal: T-none watching the area, T-area with it set, the learner n
// reaching it after answers(population, n) — at measure.GoalLength or beyond, never —, and the
// cells of fairness by the grade with no goal and with it, the learner n of a grade under the goal
// apart from the reference by 2.5 until the answer from(n). With outside, the area leaves olympiad
// maths outside. The goal of TD-grade1 has nothing left from the setting, and every third learner of
// T-area reaches it after 90 answers.
func goalRun(answers func(pop string, n int) int, from func(n int) int, outside bool) *bench.File {
	f := withFairness(bare("engine", seed.Working, baseSide, false), olympiad, soon, even)
	for _, pop := range []string{population.GoalTwin, "T-area"} {
		for n := range learners {
			a := answers(pop, n)
			r := measure.GoalReach{Item: "area numbers", Skills: []string{"x"}, Answers: min(a, measure.GoalLength), Reached: a < measure.GoalLength, Outside: []string{}, Reviews: n % 3}
			if outside {
				r.Outside, r.Retention, r.Retained = []string{population.Olympiad}, 0.9, 1
			}
			l := bench.Line{Population: pop, Graph: both, N: n, Sums: measure.Sums{"learners": 1}, Oracle: measure.Sums{"learners": 1}, Goal: &measure.GoalTrace{Items: []measure.GoalReach{r}}}
			if pop == "T-area" && n%3 == 0 {
				l.Reached = new(90)
			}
			f.Lines = append(f.Lines, l)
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
			l := bench.Line{Population: p.Name, Graph: olympiad, N: n, Sums: measure.Sums{"learners": 1}, Oracle: measure.Sums{"learners": 1}, Fair: tr}
			if p.Name == "TD-grade1" {
				l.NothingLeft = new(0)
			}
			if p.Name == "TD-grade5" && n == 0 {
				l.MonthOver = new(180)
			}
			f.Lines = append(f.Lines, l)
		}
	}
	return f
}

// faster has the goal reach the area in 60 answers, and the twin in 100 to 102, but for one
// learner in four, who never does.
func faster(pop string, n int) int {
	switch {
	case pop != population.GoalTwin:
		return 60
	case n%4 == 0:
		return measure.GoalLength
	}
	return 100 + n%3
}

// evaluateGoal evaluates a run of the goal with the decisive run lowered to the test's learners.
func evaluateGoal(t *testing.T, f *bench.File, exact bool) (*GoalResult, error) {
	t.Helper()
	prior := decisive
	decisive = learners
	t.Cleanup(func() { decisive = prior })
	return EvaluateGoal(GoalEvaluation{Name: "goal-3", Date: "2026-12-04", Version: "v0.1.30", Digest: "abc", Run: f, Exact: exact})
}

// The goal holds when the time to the area with it set is shorter than with none at the high end
// of the interval of the ratio, fair holds under the goal, and the gate held to the bit; the report
// gives the numbers, how the goals ended and the paragraph for the DPIA.
func TestEvaluateGoal(t *testing.T) {
	r, err := evaluateGoal(t, goalRun(faster, func(int) int { return 0 }, false), true)
	if err != nil {
		t.Fatal(err)
	}
	if !r.All || r.Cell.Cell != "T-area/"+strings.Join(both, "+") || r.Cell.Item != "area numbers" {
		t.Fatalf("a goal that holds: %+v, %v", r.Cell, r.Holds)
	}
	area := r.Cell.Numbers
	// The twin's mean is 200 for one in four and about 101 for the rest.
	var twin float64
	for n := range learners {
		twin += float64(faster(population.GoalTwin, n))
	}
	if want := float64(float64(60*learners) / twin); area[0].Name != "E7.ratio" || math.Abs(area[0].Value-want) > 1e-12 || area[0].High >= 1 {
		t.Errorf("E7.ratio of the area: %+v, want %v", area[0], want)
	}
	if area[2].Value != 0 || area[6].Value != 0.25 || area[3].Read || area[4].Read {
		t.Errorf("never %v and %v, E8 %+v %+v", area[2].Value, area[6].Value, area[3], area[4])
	}
	if len(r.Fair) != 6 || slices.ContainsFunc(r.Fair, func(k Check) bool { return !k.Met || !strings.HasPrefix(k.Cell, "D-grade") }) {
		t.Errorf("fair under the goal: %+v", r.Fair)
	}
	thirds := (learners + 2) / 3
	want := []GoalEnds{{"T-area/" + strings.Join(both, "+"), learners, thirds, 0, 0, learners - thirds}, {"TD-grade1/" + population.Olympiad, learners, 0, learners, 0, 0}, {population.GoalReference + "/" + population.Olympiad, learners, 0, 0, 0, learners}, {"TD-grade5/" + population.Olympiad, learners, 0, 0, 1, learners - 1}}
	if !slices.Equal(r.Ends, want) {
		t.Errorf("the ends %+v, want %+v", r.Ends, want)
	}
	var b bytes.Buffer
	if err := r.Write(&b); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"holds the criterion", "| 1. E7.ratio of T-area/", "| 3. the gate to the bit", "## For spec's DPIA", "E8.reviews", "E8 was not read", "| TD-grade1/" + population.Olympiad + " |"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, b.String())
		}
	}

	r, err = evaluateGoal(t, goalRun(faster, func(int) int { return 0 }, true), true)
	if err != nil {
		t.Fatal(err)
	}
	if area := r.Cell.Numbers; !r.All || math.Abs(area[3].Value-0.9) > 1e-9 || !area[4].Read || !area[8].Read {
		t.Errorf("an area with a module outside: %+v", area)
	}
	b.Reset()
	if err := r.Write(&b); err != nil || !strings.Contains(b.String(), "The modules outside the area kept") {
		t.Errorf("the report with a module outside: %v\n%s", err, b.String())
	}
}

// Each condition fails alone: a goal no faster on the area, a grade that comes later under the
// goal, a gate not to the bit; and the report says so.
func TestEvaluateGoalFails(t *testing.T) {
	same := func(_ string, n int) int { return faster(population.GoalTwin, n) }
	for name, c := range map[string]struct {
		f     *bench.File
		exact bool
		fails int
	}{
		"no faster": {goalRun(same, func(int) int { return 0 }, false), true, 0},
		"unfair":    {goalRun(faster, func(n int) int { return 10 + n }, false), true, 1},
		"not exact": {goalRun(faster, func(int) int { return 0 }, false), false, 2},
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
		f := goalRun(faster, func(int) int { return 0 }, false)
		f.Lines = slices.DeleteFunc(f.Lines, func(l bench.Line) bool { return l.Population == pop })
		return f
	}
	broken := goalRun(faster, func(int) int { return 0 }, false)
	broken.Lines[0].Breaches = []string{"I2: a code"}
	for name, f := range map[string]*bench.File{
		"no T-area":     drop("T-area"),
		"no TD-grade5":  drop("TD-grade5"),
		"no D-grade1":   drop("D-grade1"),
		"a breach":      broken,
		"no trace":      func() *bench.File { f := drop("x"); f.Lines[len(f.Lines)-1-3*learners].Goal = nil; return f }(),
		"an old end":    func() *bench.File { f := drop("x"); f.Lines[len(f.Lines)-1].EmptyPreview = new(0); return f }(),
		"under ceiling": func() *bench.File { f := drop("x"); f.Header.Rule = "ceiling"; return f }(),
	} {
		if _, err := evaluateGoal(t, f, true); !errors.Is(err, ErrCriterion) {
			t.Errorf("%s: %v", name, err)
		}
	}
	prior := decisive
	decisive = learners + 1
	t.Cleanup(func() { decisive = prior })
	if _, err := EvaluateGoal(GoalEvaluation{Name: "goal-3", Date: "2026-12-04", Digest: "abc", Run: goalRun(faster, func(int) int { return 0 }, false)}); !errors.Is(err, ErrCriterion) {
		t.Errorf("too few learners: %v", err)
	}
	if _, err := EvaluateGoal(GoalEvaluation{Run: goalRun(faster, func(int) int { return 0 }, false)}); !errors.Is(err, ErrCriterion) {
		t.Errorf("no name: %v", err)
	}
}
