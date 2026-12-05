package run

import (
	"slices"
	"testing"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/pack"
	"github.com/altnovatrail/sim/internal/seed"
)

// aimed runs the learner n of the base population on both maths with the goal set and watched.
func aimed(t *testing.T, n int, goal string, watches []string) *Record {
	t.Helper()
	mods := modules(t, olympiad, grade3)
	l, err := learner.New(seed.Working, "G0", n, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := r.Aim(goal, watches).All()
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

// A run that watches an area and sets none takes the same choices as one that does neither, and
// records the area's reach by the skills the preview names. A run that sets the area gives it in
// every input while its goal has not ended, and takes choices toward it.
func TestAim(t *testing.T) {
	plain := aimed(t, 1, "", nil)
	watched := aimed(t, 1, "", []string{"numbers"})
	if len(plain.Steps) != len(watched.Steps) || len(plain.Goal) != 0 || plain.Ended != -1 || watched.Ended != -1 {
		t.Fatalf("%d steps watched, %d plain, which records %v; ended %d and %d", len(watched.Steps), len(plain.Steps), plain.Goal, plain.Ended, watched.Ended)
	}
	for k := range plain.Steps {
		if plain.Steps[k].Choice != watched.Steps[k].Choice || watched.Steps[k].Input.Goal != "" {
			t.Fatalf("step %d: %+v watched, %+v plain, the goal %q", k, watched.Steps[k].Choice, plain.Steps[k].Choice, watched.Steps[k].Input.Goal)
		}
	}
	if len(watched.Goal) != 1 || watched.Goal[0].Area != "numbers" || len(watched.Goal[0].Skills) == 0 || len(watched.Goal[0].Skills) > 5 || watched.Goal[0].Answers > watched.Answers {
		t.Fatalf("the reaches %+v of %d answers", watched.Goal, watched.Answers)
	}

	set := aimed(t, 1, "numbers", []string{"numbers"})
	toGoal := 0
	for k, s := range set.Steps {
		if s.Input.Goal != "numbers" {
			t.Fatalf("step %d: the goal %q in the input, the goal ended at %d", k, s.Input.Goal, set.Ended)
		}
		toGoal += b2i(s.Choice.Reason == engine.ReasonToGoal)
	}
	if toGoal == 0 || set.Ended != -1 || set.MonthOver != -1 {
		t.Errorf("%d choices toward the goal, the goal ended at %d", toGoal, set.Ended)
	}
}

// The goal ends by its result when the engine's preview of the area gives nothing, as api ends it:
// from that choice on the input gives no goal, the run records the answers then, and a watched area
// is reached then. An area no skill of the modules holds ends at the first choice, and the run
// takes the choices of a run with no goal.
func TestSettle(t *testing.T) {
	plain := aimed(t, 0, "", nil)
	nowhere := aimed(t, 0, "logic", nil)
	if nowhere.Ended != 0 || len(nowhere.Steps) != len(plain.Steps) {
		t.Fatalf("the goal on an empty area ended at %d, %d steps against %d", nowhere.Ended, len(nowhere.Steps), len(plain.Steps))
	}
	for k := range plain.Steps {
		if nowhere.Steps[k].Input.Goal != "" || nowhere.Steps[k].Choice != plain.Steps[k].Choice {
			t.Fatalf("step %d: the goal %q, %+v against %+v", k, nowhere.Steps[k].Input.Goal, nowhere.Steps[k].Choice, plain.Steps[k].Choice)
		}
	}

	mods := modules(t, olympiad, grade3)
	l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	r.Aim("numbers", []string{"numbers"})
	for range 3 {
		if err := r.Step(); err != nil {
			t.Fatal(err)
		}
	}
	if r.goal != "numbers" || r.rec.Ended != -1 || r.rec.Goal[0].Answers >= 0 {
		t.Fatalf("the goal %q ended at %d before the area had nothing left, %+v", r.goal, r.rec.Ended, r.rec.Goal)
	}
	// Every skill of the area out of the input's modules: the preview gives nothing at the next
	// choice.
	for i := range r.suited {
		r.suited[i].Areas = nil
	}
	answers := r.rec.Answers
	if err := r.Step(); err != nil {
		t.Fatal(err)
	}
	last := r.rec.Steps[len(r.rec.Steps)-1]
	if r.goal != "" || last.Input.Goal != "" || r.rec.Ended != answers || r.rec.Goal[0].Answers != answers {
		t.Fatalf("after the empty preview: the goal %q, in the input %q, ended at %d, reached at %d; %d answers before", r.goal, last.Input.Goal, r.rec.Ended, r.rec.Goal[0].Answers, answers)
	}
	if last.Choice.Reason == engine.ReasonToGoal {
		t.Error("a choice toward a goal that ended")
	}
}

// Each input counts the choices across the modules as the summaries of the modules count them, and
// gives every module the areas of its skills.
func TestAcross(t *testing.T) {
	rec := aimed(t, 0, "", nil)
	mods := modules(t, olympiad, grade3)
	for k, s := range rec.Steps {
		if got := moduleChoices(s.Input.Summary); s.Input.Summary.AcrossChoices != got {
			t.Fatalf("step %d: %d choices across the modules, %d in them", k, s.Input.Summary.AcrossChoices, got)
		}
		for _, m := range s.Input.Modules {
			i := slices.IndexFunc(mods, func(p *pack.Module) bool { return p.ID == m.Graph.Module })
			if i < 0 || !slices.Equal(m.Areas, mods[i].Areas) || len(m.Areas) == 0 {
				t.Fatalf("step %d: module %s has the areas %v", k, m.Graph.Module, m.Areas)
			}
		}
	}
	if rec.Steps[len(rec.Steps)-1].Input.Summary.AcrossChoices == 0 {
		t.Error("no choice counted")
	}
}

// The reach of an area comes at the first state that holds all its skills mastered at once, with
// the first answers then, and stays.
func TestReach(t *testing.T) {
	state := func(mastered ...string) learnermodel.State {
		var s learnermodel.State
		for _, m := range []string{"a", "b"} {
			ms := learnermodel.ModuleState{Module: m}
			for _, id := range []string{m + "/1", m + "/2"} {
				ms.Skills = append(ms.Skills, learnermodel.SkillState{Skill: id, Mastered: slices.Contains(mastered, id)})
			}
			s.Modules = append(s.Modules, ms)
		}
		return s
	}
	r := &Run{}
	r.rec.Goal = []Reach{{Skills: []string{"a/1", "b/2"}, Answers: -1}, {Skills: []string{"b/1"}, Answers: -1}, {Skills: []string{"c/1"}, Answers: -1}}
	for _, step := range []struct {
		answers  int
		mastered []string
		want     []int
	}{
		{3, nil, []int{-1, -1, -1}},
		{5, []string{"a/1", "b/1"}, []int{-1, 5, -1}},
		{8, []string{"b/2"}, []int{-1, 5, -1}},
		{9, []string{"a/1", "b/2"}, []int{9, 5, -1}},
		{12, nil, []int{9, 5, -1}},
	} {
		r.rec.Answers, r.state = step.answers, state(step.mastered...)
		r.reach()
		var got []int
		for _, g := range r.rec.Goal {
			got = append(got, g.Answers)
		}
		if !slices.Equal(got, step.want) {
			t.Errorf("at %d answers with %v mastered: %v, want %v", step.answers, step.mastered, got, step.want)
		}
	}
}

// The goal ends a month after it was set, at the same moment of the same day of the next month by
// UTC, or of its last day when it has none; a run past that moment gives no goal.
func TestMonthLater(t *testing.T) {
	for at, want := range map[int64]int64{
		1788793200: 1791385200, // 2026-09-07 15:00 → 2026-10-07 15:00
		1801389600: 1803808800, // 2027-01-31 10:00 → 2027-02-28 10:00
		1832925600: 1835431200, // 2028-01-31 10:00 → 2028-02-29 10:00
		1797292800: 1799971200, // 2026-12-15 00:00 → 2027-01-15 00:00
		1788220799: 1790812799, // 2026-08-31 23:59:59 → 2026-09-30 23:59:59
	} {
		if got := monthLater(at); got != want {
			t.Errorf("monthLater(%d) = %d, want %d", at, got, want)
		}
	}
	for days := int64(0); days < 800; days++ {
		if y, m, d := civil(days + 20000); daysFrom(y, m, d) != days+20000 {
			t.Fatalf("day %d reads as %d-%d-%d", days+20000, y, m, d)
		}
	}

	mods := modules(t, olympiad, grade3)
	l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	r.Aim("numbers", nil)
	if err := r.Step(); err != nil {
		t.Fatal(err)
	}
	first := r.rec.Steps[0].Input.Time
	if r.until != monthLater(first) || r.goal != "numbers" {
		t.Fatalf("set at %d until %d, the goal %q", first, r.until, r.goal)
	}
	r.until = first // a month past at the next choice
	answers := r.rec.Answers
	if err := r.Step(); err != nil {
		t.Fatal(err)
	}
	if last := r.rec.Steps[len(r.rec.Steps)-1]; r.goal != "" || last.Input.Goal != "" || r.rec.MonthOver != answers || r.rec.Ended != -1 {
		t.Fatalf("a month past: the goal %q, in the input %q, ended at %d by the month, %d by its result", r.goal, last.Input.Goal, r.rec.MonthOver, r.rec.Ended)
	}
}

// A watched area that leads to no skill of the learner's modules is reached before the first answer.
func TestAimNowhere(t *testing.T) {
	mods := modules(t, olympiad, grade3)
	l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	r.Aim("", []string{"logic"})
	if err := r.Step(); err != nil {
		t.Fatal(err)
	}
	if g := r.Record().Goal; len(g) != 1 || len(g[0].Skills) != 0 || g[0].Answers != 0 {
		t.Errorf("an area that leads to no skill is reached before the first answer: %+v", g)
	}
}

// Within a lesson the goal ends at the call of the engine after an answer, as api reads the goal
// for each call: a month past at the first call within a lesson, that call gives no goal.
func TestSettleInLesson(t *testing.T) {
	rec := aimed(t, 0, "numbers", nil)
	k := slices.IndexFunc(rec.Steps[1:], func(s Step) bool { return len(s.Further) > 0 }) + 1
	if k < 1 {
		t.Fatalf("no lesson with a call within it after the first step: %d", k)
	}
	at := rec.Steps[k].Further[0].Input.Time
	mods := modules(t, olympiad, grade3)
	l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	r.Aim("numbers", nil)
	for range k {
		if err := r.Step(); err != nil {
			t.Fatal(err)
		}
	}
	r.until = at
	if err := r.Step(); err != nil {
		t.Fatal(err)
	}
	s := r.rec.Steps[k]
	if s.Input.Goal != "numbers" || len(s.Further) == 0 || s.Further[0].Input.Goal != "" || r.rec.MonthOver < 0 || r.rec.MonthOver >= r.rec.Answers {
		t.Errorf("the goal %q at the lesson, %q at the call within it, ended by the month at %d of %d answers",
			s.Input.Goal, s.Further[0].Input.Goal, r.rec.MonthOver, r.rec.Answers)
	}
}
