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
func aimed(t *testing.T, n int, sets, watches []engine.GoalItem) *Record {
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
	rec, err := r.Aim(sets, watches).All()
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

// A run that watches items and sets none takes the same choices as one that does neither, and
// records each item's reach: the far skill by itself, the area by the skills the preview names. A
// run that sets an item gives it in every input, and its choices toward it name it.
func TestAim(t *testing.T) {
	skill := engine.GoalItem{Skill: grade3 + "/skill/comparing-fractions"}
	area := engine.GoalItem{Area: "numbers"}
	plain := aimed(t, 1, nil, nil)
	watched := aimed(t, 1, nil, []engine.GoalItem{area, skill})
	if len(plain.Steps) != len(watched.Steps) || len(plain.Goal) != 0 {
		t.Fatalf("%d steps watched, %d plain, which records %v", len(watched.Steps), len(plain.Steps), plain.Goal)
	}
	for k := range plain.Steps {
		if plain.Steps[k].Choice != watched.Steps[k].Choice || watched.Steps[k].Input.Goal != nil {
			t.Fatalf("step %d: %+v watched, %+v plain, the goal %v", k, watched.Steps[k].Choice, plain.Steps[k].Choice, watched.Steps[k].Input.Goal)
		}
	}
	if len(watched.Goal) != 2 || watched.Goal[0].Item != area || len(watched.Goal[0].Skills) == 0 || len(watched.Goal[0].Skills) > 5 ||
		watched.Goal[1].Item != skill || !slices.Equal(watched.Goal[1].Skills, []string{skill.Skill}) {
		t.Fatalf("the reaches %+v", watched.Goal)
	}
	for _, g := range watched.Goal {
		if g.Answers > watched.Answers {
			t.Errorf("%+v of %d answers", g, watched.Answers)
		}
	}

	set := aimed(t, 1, []engine.GoalItem{skill}, []engine.GoalItem{skill})
	toGoal := 0
	for k, s := range set.Steps {
		if !slices.Equal(s.Input.Goal, []engine.GoalItem{skill}) {
			t.Fatalf("step %d: the goal %v in the input", k, s.Input.Goal)
		}
		if s.Choice.Reason == engine.ReasonToGoal {
			toGoal++
			if s.Choice.Item != 1 {
				t.Errorf("step %d: a choice toward the goal names the item %d", k, s.Choice.Item)
			}
		}
	}
	if toGoal == 0 {
		t.Error("no choice toward the goal")
	}
}

// Each input counts the choices across the modules as the summaries of the modules count them, and
// gives every module the areas of its skills.
func TestAcross(t *testing.T) {
	rec := aimed(t, 0, nil, nil)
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

// The reach of an item comes at the first state that holds all its skills mastered at once, with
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

// A skill of the goal reaches by itself, by the skills that replaced it when its module retired it,
// and by none when no module has it; an item that leads nowhere stops the run.
func TestReplaced(t *testing.T) {
	mods := modules(t, olympiad, grade3)
	r := &Run{modules: mods}
	id := mods[1].Graph.Skills[0].ID
	if got := r.replaced(id); !slices.Equal(got, []string{id}) {
		t.Errorf("%s reaches by %v", id, got)
	}
	m := *mods[1]
	m.Graph.Retired = append(slices.Clone(m.Graph.Retired), learnermodel.RetiredSkill{ID: grade3 + "/skill/old", ReplacedBy: []string{id}})
	r.modules = []*pack.Module{mods[0], &m}
	if got := r.replaced(grade3 + "/skill/old"); !slices.Equal(got, []string{id}) {
		t.Errorf("a retired skill reaches by %v", got)
	}
	if got := r.replaced("elsewhere/skill/x"); got != nil {
		t.Errorf("a skill of no module reaches by %v", got)
	}
	l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	run, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	nowhere := []engine.GoalItem{{Skill: "elsewhere/skill/x"}}
	if err := run.Aim(nil, nowhere).Step(); err == nil {
		t.Error("an item that leads to no skill")
	}
}
