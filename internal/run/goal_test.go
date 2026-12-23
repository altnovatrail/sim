package run

import (
	"errors"
	"math"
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
	if len(plain.Steps) != len(watched.Steps) || len(plain.Goal) != 0 || ended(plain) || ended(watched) {
		t.Fatalf("%d steps watched, %d plain, which records %v; ended %v and %v", len(watched.Steps), len(plain.Steps), plain.Goal, ended(plain), ended(watched))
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
			t.Fatalf("step %d: the goal %q in the input", k, s.Input.Goal)
		}
		toGoal += b2i(s.Choice.Reason == engine.ReasonToGoal)
	}
	if toGoal == 0 || ended(set) {
		t.Errorf("%d choices toward the goal, the goal ended %v", toGoal, ended(set))
	}
}

// ended tells whether the goal of a run ended.
func ended(rec *Record) bool { return rec.Reached >= 0 || rec.NothingLeft >= 0 || rec.MonthOver >= 0 }

// The goal ends once the engine has nothing of the area left, as api ends it: after the attempt that
// leaves nothing the input gives no goal, the run records the answers then, and a watched area is
// reached then. An area no skill of the modules holds ends before the first choice, and the run takes
// the choices of a run with no goal.
func TestNothingLeft(t *testing.T) {
	plain := aimed(t, 0, "", nil)
	nowhere := aimed(t, 0, "logic", nil)
	if nowhere.NothingLeft != 0 || nowhere.Reached != -1 || len(nowhere.Steps) != len(plain.Steps) {
		t.Fatalf("the goal on an empty area ended at %d, %d steps against %d", nowhere.NothingLeft, len(nowhere.Steps), len(plain.Steps))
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
	if r.goal != "numbers" || ended(&r.rec) || r.rec.Goal[0].Answers >= 0 {
		t.Fatalf("the goal %q ended before the area had nothing left, %+v", r.goal, r.rec.Goal)
	}
	// Every skill of the area out of the input's modules: nothing is left after the next attempt.
	for i := range r.suited {
		r.suited[i].Areas = nil
	}
	first := len(r.rec.Steps)
	for range 2 {
		if err := r.Step(); err != nil {
			t.Fatal(err)
		}
	}
	at := r.rec.NothingLeft
	if r.goal != "" || at <= 0 || at >= r.rec.Answers || r.rec.Reached != -1 || r.rec.Goal[0].Answers != at {
		t.Fatalf("with nothing left: the goal %q ended at %d of %d answers, %+v", r.goal, at, r.rec.Answers, r.rec.Goal)
	}
	if got := r.rec.Steps[first].Input.Goal; got != "numbers" {
		t.Errorf("the goal %q in the input before the attempt that leaves nothing", got)
	}
	if last := r.rec.Steps[len(r.rec.Steps)-1]; last.Input.Goal != "" || last.Choice.Reason == engine.ReasonToGoal {
		t.Errorf("the goal %q in the input after its end, the choice %v", last.Input.Goal, last.Choice.Reason)
	}
}

// An empty preview ends nothing: a learner of olympiad maths under grade 1 has nothing of the area
// within reach at the setting, and the goal holds and leads to skills once some come within reach.
func TestEmptyPreviewStands(t *testing.T) {
	mods := modules(t, olympiad)
	a := learner.Base()
	a.Grade, a.TruthGrade = 1, 3
	l, err := learner.New(seed.Working, "D-grade3", 1, mods, a)
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	r.Aim("numbers", []string{"numbers"})
	if err := r.Step(); err != nil {
		t.Fatal(err)
	}
	if g := r.rec.Goal[0]; len(g.Skills) != 0 || g.Answers >= 0 || r.goal != "numbers" || ended(&r.rec) {
		t.Fatalf("the preview at the setting %+v, the goal %q", g, r.goal)
	}
	rec, err := r.All()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(rec.Steps, func(s Step) bool { return s.Choice.Reason == engine.ReasonToGoal }) {
		t.Error("the goal led to no skill")
	}
}

// The level of an area is counted as api counts it: a module's level the mean chance of its skills
// weighed by their evidence and rounded, the area's the mean of those weighed by the tasks answered
// and rounded half up. It reaches a goal at 80 on 20 tasks, and at neither short of them.
func TestAreaLevel(t *testing.T) {
	mods := modules(t, olympiad, grade3)
	l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	if level, tasks := r.areaLevel(learnermodel.Readout{}, "numbers"); level != 0 || tasks != 0 {
		t.Fatalf("no answer yet: %d on %d tasks", level, tasks)
	}
	if _, err := r.All(); err != nil {
		t.Fatal(err)
	}
	in, err := r.input(r.rec.Steps[len(r.rec.Steps)-1].Input.Time)
	if err != nil {
		t.Fatal(err)
	}
	attempts, sum := int64(0), int64(0)
	for _, s := range r.rec.Steps {
		attempts += int64(len(s.Attempts))
	}
	practised := 0
	for _, mr := range in.Readout.Modules {
		var chance, weight float64
		for _, sk := range mr.Skills {
			if lv, ok := in.Readout.SkillLevel(mr.Module, sk.Skill); ok {
				chance += float64(float64(sk.EvidenceCount) * lv.Chance)
				weight += float64(sk.EvidenceCount)
			}
		}
		if weight == 0 {
			continue
		}
		practised++
		sum += int64(math.Floor(float64(100*float64(chance/weight))+0.5)) * r.answered[ability{mr.Module, "numbers"}]
	}
	level, tasks := r.areaLevel(in.Readout, "numbers")
	if off := 2 * (level*tasks - sum); practised != 2 || tasks != attempts || off <= -tasks || off > tasks {
		t.Fatalf("the level %d on %d tasks, want the mean %d/%d, %d modules practised", level, tasks, sum, attempts, practised)
	}
	if level, tasks := r.areaLevel(in.Readout, "logic"); level != 0 || tasks != 0 {
		t.Errorf("an area of no skill: %d on %d tasks", level, tasks)
	}
}

// A goal ends as reached at the first attempt that brings the area's level to 80 on 20 tasks or
// more, and not before; from then on no input gives it, and the watched area is reached by then.
func TestReached(t *testing.T) {
	mods := modules(t, olympiad)
	for n := range 40 {
		a := learner.Base()
		a.Grade, a.TruthGrade = 1, 3
		l, err := learner.New(seed.Working, "D-grade3", n, mods, a)
		if err != nil {
			t.Fatal(err)
		}
		r, err := New(l, mods, Maths)
		if err != nil {
			t.Fatal(err)
		}
		r.Aim("numbers", []string{"numbers"})
		var level, tasks int64
		for !r.Done() && !ended(&r.rec) {
			if tasks >= fewTasks && level >= reachedLevel {
				t.Fatalf("the learner %d stands at %d on %d tasks with the goal open", n, level, tasks)
			}
			if err := r.Step(); err != nil {
				t.Fatal(err)
			}
			if len(r.rec.Steps) == 0 {
				continue
			}
			in, err := r.input(r.rec.Steps[len(r.rec.Steps)-1].Input.Time)
			if err != nil {
				t.Fatal(err)
			}
			level, tasks = r.areaLevel(in.Readout, "numbers")
		}
		if r.rec.Reached < 0 {
			continue
		}
		if tasks < fewTasks || r.rec.Goal[0].Answers < 0 || r.rec.Goal[0].Answers > r.rec.Reached || r.rec.NothingLeft != -1 || r.rec.MonthOver != -1 {
			t.Fatalf("the learner %d reached the goal at %d answers on %d tasks, %+v", n, r.rec.Reached, tasks, r.rec)
		}
		if err := r.Step(); err != nil {
			t.Fatal(err)
		}
		if last := r.rec.Steps[len(r.rec.Steps)-1]; last.Input.Goal != "" {
			t.Fatalf("the goal %q in the input after it was reached", last.Input.Goal)
		}
		return
	}
	t.Fatal("no learner of 40 reached the goal")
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
// the first answers then, and stays; an area with no skill named never comes by them.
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
	r.rec.Goal = []Reach{{Skills: []string{"a/1", "b/2"}, Answers: -1}, {Skills: []string{"b/1"}, Answers: -1}, {Skills: []string{"c/1"}, Answers: -1}, {Answers: -1}}
	for _, step := range []struct {
		answers  int
		mastered []string
		want     []int
	}{
		{3, nil, []int{-1, -1, -1, -1}},
		{5, []string{"a/1", "b/1"}, []int{-1, 5, -1, -1}},
		{8, []string{"b/2"}, []int{-1, 5, -1, -1}},
		{9, []string{"a/1", "b/2"}, []int{9, 5, -1, -1}},
		{12, nil, []int{9, 5, -1, -1}},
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
	if last := r.rec.Steps[len(r.rec.Steps)-1]; r.goal != "" || last.Input.Goal != "" || r.rec.MonthOver != answers || r.rec.Reached != -1 || r.rec.NothingLeft != -1 {
		t.Fatalf("a month past: the goal %q, in the input %q, ended at %d by the month, %+v", r.goal, last.Input.Goal, r.rec.MonthOver, r.rec)
	}
}

// A watched area that no skill of the learner's modules is in has nothing left from the setting.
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
		t.Errorf("an area with no skill is not at its end before the first answer: %+v", g)
	}
}

// Within a lesson the goal ends at the call of the engine after an answer, as api reads the goal
// for each call: a month past at the first call within a lesson, that call gives no goal.
func TestMonthInLesson(t *testing.T) {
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

// Areas the engine refuses stop the run: at the preview of a watched area when the goal is set, and
// at the check of the goal's end, of the goal's area as of a watched one.
func TestGoalRefused(t *testing.T) {
	mods := modules(t, olympiad, grade3)
	for name, c := range map[string]struct {
		goal    string
		watches []string
		before  int // steps before the areas break
	}{
		"the preview at the setting": {"", []string{"numbers"}, 0},
		"the end at the setting":     {"numbers", nil, 0},
		"the end of the goal":        {"numbers", nil, 1},
		"the end of a watched area":  {"", []string{"numbers"}, 1},
	} {
		l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
		if err != nil {
			t.Fatal(err)
		}
		r, err := New(l, mods, Maths)
		if err != nil {
			t.Fatal(err)
		}
		r.Aim(c.goal, c.watches)
		for range c.before {
			if err := r.Step(); err != nil {
				t.Fatal(err)
			}
		}
		areas := slices.Clone(r.suited[0].Areas)
		r.suited[0].Areas = append(areas, areas[0]) // a skill twice
		if err := r.Step(); !errors.Is(err, ErrRun) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
