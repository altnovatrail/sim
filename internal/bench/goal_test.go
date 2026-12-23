package bench

import (
	"errors"
	"strings"
	"testing"

	"github.com/altnovatrail/sim/internal/measure"
	"github.com/altnovatrail/sim/internal/pack"
	"github.com/altnovatrail/sim/internal/population"
	"github.com/altnovatrail/sim/internal/run"
	"github.com/altnovatrail/sim/internal/seed"
	"github.com/altnovatrail/sim/internal/synthetic"
)

// A learner of a population of the goal carries the trace of the area it watches under the
// engine, its twin's learner the same, and a line whose goal ended the answers then, by its end;
// the ceiling runs no population of the goal.
func TestGoalLine(t *testing.T) {
	ms, err := synthetic.Modules()
	if err != nil {
		t.Fatal(err)
	}
	graph := []string{synthetic.Sheet, synthetic.ShortItems}
	mods := []*pack.Module{ms[synthetic.Sheet], ms[synthetic.ShortItems]}
	c := Config{Learners: 1, Set: seed.Working}
	for _, name := range []string{population.GoalTwin, "T-area"} {
		p, _ := population.Named(name)
		l, err := one(c, p, graph, mods, 2)
		if err != nil {
			t.Fatal(err)
		}
		if l.Goal == nil || len(l.Goal.Items) != len(p.Watches) || l.Fair != nil {
			t.Errorf("the line of %s: %+v", name, l.Goal)
		}
	}
	other, _ := population.Named("G0")
	if l, err := one(c, other, graph, mods, 2); err != nil || l.Goal != nil || l.Reached != nil || l.NothingLeft != nil || l.MonthOver != nil {
		t.Errorf("G0 has a trace of the goal: %+v, %v", l.Goal, err)
	}
	td, _ := population.Named("TD-grade1")
	reached := 0
	for n := range 10 {
		l, err := one(c, td, graph[:1], mods[:1], n)
		if err != nil || l.Goal != nil || l.Reached != nil && (l.NothingLeft != nil || l.MonthOver != nil) {
			t.Fatalf("the line of TD-grade1 on the sheet: reached %v, nothing left %v, the month over %v, %v", l.Reached, l.NothingLeft, l.MonthOver, err)
		}
		if l.Reached != nil {
			reached++
			if *l.Reached < 20 {
				t.Errorf("the learner %d reached the goal at %d answers", n, *l.Reached)
			}
		}
	}
	if reached == 0 {
		t.Error("no learner of TD-grade1 on the sheet reached the goal")
	}
	for _, name := range []string{population.GoalTwin, "T-area", "TD-grade1"} {
		if err := Run(Config{Populations: []string{name}, Learners: 1, Set: seed.Working, Rule: run.Ceiling}, &strings.Builder{}); !errors.Is(err, ErrBench) {
			t.Errorf("the ceiling of %s: %v", name, err)
		}
	}
}

// goalLines gives the lines of the twin and of T-area on both maths, each learner reaching the
// area after answers of its population.
func goalLines(learners int, answers map[string]int) []Line {
	both := []string{population.Olympiad, population.Grade3}
	var out []Line
	for _, pop := range []string{population.GoalTwin, "T-area"} {
		for n := range learners {
			tr := &measure.GoalTrace{}
			tr.Items = append(tr.Items, measure.GoalReach{Item: "area numbers", Answers: answers[pop], Reached: true})
			out = append(out, Line{Population: pop, Graph: both, N: n, Goal: tr})
		}
	}
	return out
}

// The cells of the goal pair each learner with the goal set with the same learner of the twin on
// the same area; a file without the twin's learners, with another learner beside, with an area the
// twin does not watch, or with a line of the goal and no trace is refused.
func TestGoal(t *testing.T) {
	f := &File{Lines: goalLines(3, map[string]int{population.GoalTwin: 120, "T-area": 60})}
	cells, err := Goal(f)
	if err != nil {
		t.Fatal(err)
	}
	cell := "T-area/" + population.Olympiad + "+" + population.Grade3
	if len(cells) != 1 || cells[0].Cell != cell || cells[0].Twin != population.GoalTwin+"/"+population.Olympiad+"+"+population.Grade3 || cells[0].Item != "area numbers" || len(cells[0].Pairs) != 3 {
		t.Fatalf("the cells %+v", cells)
	}
	if p := cells[0].Pairs[1]; p["goal.E7.answers.sum"] != 60 || p["none.E7.answers.sum"] != 120 || p["E7.pairs"] != 1 {
		t.Errorf("a pair %v", p)
	}
	if got, err := Goal(&File{}); err != nil || got != nil {
		t.Errorf("a file with no cell of the goal: %v, %v", got, err)
	}
	broken := map[string]func([]Line) []Line{
		"no twin":        func(ls []Line) []Line { return ls[3:] },
		"another twin":   func(ls []Line) []Line { ls[1].N = 7; return ls },
		"another item":   func(ls []Line) []Line { ls[4].Goal.Items[0].Item = "area logic"; return ls },
		"an item twice":  func(ls []Line) []Line { ls[4].Goal.Items = append(ls[4].Goal.Items, ls[4].Goal.Items[0]); return ls },
		"no trace":       func(ls []Line) []Line { ls[5].Goal = nil; return ls },
		"twin unwatched": func(ls []Line) []Line { ls[0].Goal.Items[0].Item = "area z"; return ls },
	}
	for name, change := range broken {
		lines := change(goalLines(3, map[string]int{population.GoalTwin: 120, "T-area": 60}))
		if _, err := Goal(&File{Lines: lines}); !errors.Is(err, ErrBench) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
