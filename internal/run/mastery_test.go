package run

import (
	"math"
	"slices"
	"testing"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/pack"
	"github.com/altnovatrail/sim/internal/seed"
)

// solvedBy counts, off the attempts before a step alone, what api counts of a skill's tasks in the
// step's pool: how many tasks it has, how many are tried, right at the first attempt and solved, and
// their highest band.
func solvedBy(t *testing.T, mods []*pack.Module, in engine.Input, before []learner.Attempt, skill string) (tasks, tried, right, solved int, band int32) {
	t.Helper()
	for k, m := range in.Modules {
		for _, c := range m.Pool {
			task, err := mods[k].Task(c.Task.ID)
			if err != nil {
				t.Fatal(err)
			}
			var places []int32
			for i := range c.Task.Items {
				if slices.Contains(task.ItemPrimary(i), skill) {
					places = append(places, int32(i+1))
				}
			}
			if len(places) == 0 {
				continue
			}
			tasks++
			band = max(band, c.Task.Band.Place)
			first, done := true, false
			for _, a := range before {
				if a.Task != c.Task.ID {
					continue
				}
				if first {
					tried++
					ok := true
					for _, p := range places {
						ok = ok && slices.ContainsFunc(a.Items, func(r learner.ItemResult) bool { return r.Place == p && r.FirstRight })
					}
					right += b2i(ok)
				}
				first, done = false, done || a.Closure == learner.ClosedRight
			}
			solved += b2i(done)
		}
	}
	return tasks, tried, right, solved, band
}

// The engine gets a skill mastered by its tasks alone exactly as api marks it — mastered, on the
// highest band of its tasks, with the review that never comes, once every one is solved —, and each
// skill whose tasks are passed; a skill the model has mastered keeps what the model gives. The
// measures of the model go on reading its own "mastered". On the small pools of school maths the rule
// comes for every kind of skill, and without the platform's rules it never does.
func TestMastery(t *testing.T) {
	mods := modules(t, grade3)
	alone, passed := 0, 0
	// Half the learners stand far above the module, to pass a page's every line at once.
	for n := range 6 {
		a := learner.Base()
		a.LevelShift = float64(float64(n%2) * 5)
		l, err := learner.New(seed.Working, "G0", n, mods, a)
		if err != nil {
			t.Fatal(err)
		}
		r, err := New(l, mods, Maths)
		if err != nil {
			t.Fatal(err)
		}
		rec, err := r.All()
		if err != nil {
			t.Fatal(err)
		}
		var before []learner.Attempt
		for k, s := range rec.Steps {
			for _, sk := range s.Input.Readout.Modules[0].Skills {
				tasks, _, _, solved, band := solvedBy(t, mods, s.Input, before, sk.Skill)
				all := tasks > 0 && solved == tasks
				if marked := byTasksAlone(sk); marked {
					alone++
					if !all || sk.MasteryBand.Place != band || sk.MasteryBand.ID == "" || sk.Review.At != math.MaxInt64 {
						t.Fatalf("learner %d, step %d: %s is marked on %v with %d of %d solved", n, k, sk.Skill, sk.MasteryBand, solved, tasks)
					}
				}
				if all && !sk.Mastered {
					t.Fatalf("learner %d, step %d: %s has its %d tasks solved and is not mastered", n, k, sk.Skill, tasks)
				}
			}
			for _, sk := range mods[0].Graph.Skills {
				tasks, tried, right, _, _ := solvedBy(t, mods, s.Input, before, sk.ID)
				want := tried == tasks && 2*right > tasks
				i := slices.IndexFunc(s.Input.Summary.Skills, func(is engine.SkillIssue) bool { return is.Skill == sk.ID })
				if got := i >= 0 && s.Input.Summary.Skills[i].TasksPassed; got != want {
					t.Fatalf("learner %d, step %d: the tasks of %s passed %v: %d of %d tried, %d right", n, k, sk.ID, got, tried, tasks, right)
				}
				passed += b2i(want)
			}
			before = append(before, s.Attempts...)
		}
		if rec.Mastery == nil || rec.Mastery.Skills != len(mods[0].Graph.Skills) || rec.Mastery.Held < rec.Mastery.Tasks || rec.Mastery.Held < rec.Mastery.False {
			t.Errorf("learner %d ends with %+v", n, rec.Mastery)
		}
	}
	if alone == 0 || passed == 0 {
		t.Errorf("%d readings of a skill mastered by its tasks alone, %d of tasks passed: the test reads nothing", alone, passed)
	}

	l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := r.ByModel().All()
	if err != nil {
		t.Fatal(err)
	}
	for k, s := range rec.Steps {
		if slices.ContainsFunc(s.Input.Readout.Modules[0].Skills, byTasksAlone) || slices.ContainsFunc(s.Input.Summary.Skills, func(is engine.SkillIssue) bool { return is.TasksPassed }) {
			t.Fatalf("step %d holds the platform's rules without them", k)
		}
	}
	if rec.Mastery.Tasks != 0 {
		t.Errorf("without the platform's rules %d skills end mastered by their tasks", rec.Mastery.Tasks)
	}
}

// A skill of the goal mastered by its tasks alone counts as held, and the model's observation of it
// does not.
func TestMasteryObserved(t *testing.T) {
	mods := modules(t, grade3)
	l, err := learner.New(seed.Working, "G0", 0, mods, learner.Base())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	for !r.Done() {
		if err := r.Step(); err != nil {
			t.Fatal(err)
		}
		in, err := r.input(learner.Start)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(in.Readout.Modules[0].Skills, byTasksAlone)
		if i < 0 {
			continue
		}
		id := in.Readout.Modules[0].Skills[i].Skill
		if !r.held(id) || masteredIn(r.state, id) {
			t.Errorf("%s: held %v, by the model %v", id, r.held(id), masteredIn(r.state, id))
		}
		obs, err := r.skillsOf(in.Readout, mods[0], learner.Start)
		if err != nil {
			t.Fatal(err)
		}
		if k := slices.IndexFunc(obs, func(o SkillObs) bool { return o.Skill == id }); k < 0 || obs[k].Mastered || obs[k].Band != l.TaughtOn(id) {
			t.Errorf("the measures of the model read %s mastered", id)
		}
		if r.ByModel().held(id) {
			t.Errorf("%s is held without the platform's rules", id)
		}
		return
	}
	t.Error("no skill mastered by its tasks alone")
}

// A learner of the truth's band alone gets its tasks and the lessons made of them, and nothing else.
func TestTrueBandOnly(t *testing.T) {
	mods := modules(t, olympiad)
	a := learner.Base()
	a.Grade, a.TruthGrade, a.TrueBandOnly = 5, 3, true
	l, err := learner.New(seed.Working, "P-grade3", 0, mods, a)
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(l, mods, Maths)
	if err != nil {
		t.Fatal(err)
	}
	off := func(t learnermodel.Task) bool { return t.Band.Place != 2 }
	if len(r.suited[0].Pool) == 0 || slices.ContainsFunc(r.suited[0].Pool, func(c engine.Candidate) bool { return off(c.Task) }) {
		t.Errorf("the pool of %d tasks holds another band's", len(r.suited[0].Pool))
	}
	if slices.ContainsFunc(r.suited[0].Lessons, func(x engine.Lesson) bool { return slices.ContainsFunc(x.Tasks, off) }) {
		t.Error("a lesson holds a task of another band")
	}
}
