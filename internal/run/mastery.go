package run

import (
	"maps"
	"math"
	"slices"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/pack"
)

// noReview is the review date api gives a skill mastered by its tasks alone, a moment that never
// comes; engine knows such a skill by it.
var noReview = learnermodel.ReviewDate{At: math.MaxInt64}

// byTasksAlone tells whether a reading holds a skill mastered by its tasks alone: the model has not
// mastered it.
func byTasksAlone(sk learnermodel.SkillReadout) bool { return sk.Mastered && sk.Review == noReview }

// bank is a skill's pool counted by the learner's attempts, as api counts it: its tasks, those
// tried, those whose first attempt was right on the skill, those solved, and its highest band.
type bank struct {
	tasks, tried, right, solved int
	band                        learnermodel.BandRef
}

// done tells whether every task of the pool is solved; an empty pool is not done.
func (b *bank) done() bool { return b.tasks > 0 && b.solved == b.tasks }

// passed tells whether every task of the pool is tried and more than half were right at the first
// attempt; an empty pool counts as passed for the rule "open", as api tells the engine.
func (b *bank) passed() bool {
	return b.tasks == 0 || b.tried == b.tasks && 2*b.right > b.tasks
}

// tried is what the banks keep of a task of the pool: that it had an attempt, and that one closed
// right.
type tried struct {
	in     bool // in the pool
	any    bool
	solved bool
}

// deposit counts the pool of a module into the banks of its skills with a verdict, a template one
// task.
func (r *Run) deposit(m *pack.Module, pool []engine.Candidate) {
	for _, s := range m.Graph.Skills {
		if s.Assessability == learnermodel.AssessabilityVerdict {
			r.banks[s.ID] = &bank{}
		}
	}
	for _, c := range pool {
		r.tried[c.Task.ID] = tried{in: true}
		for _, skill := range slices.Sorted(maps.Keys(itemsOn(&pack.Task{Candidate: c}))) {
			b := r.banks[skill]
			if b == nil {
				continue
			}
			b.tasks++
			if c.Task.Band.Place > b.band.Place {
				b.band = c.Task.Band
			}
		}
	}
}

// itemsOn gives how many items of a task each skill is primary in.
func itemsOn(t *pack.Task) map[string]int32 {
	out := map[string]int32{}
	for k := range t.Candidate.Task.Items {
		for _, s := range t.ItemPrimary(k) {
			out[s]++
		}
	}
	return out
}

// tally counts a closed attempt into the banks: the first on a task is its try, right on a skill
// when each item the skill is primary in was right at once; one closed right, after hints too,
// solves the task. A task outside the pool counts for nothing.
func (r *Run) tally(t *pack.Task, a learner.Attempt, results []engine.SkillResult) {
	id := t.Candidate.Task.ID
	was := r.tried[id]
	if !was.in {
		return
	}
	now := tried{in: true, any: true, solved: was.solved || a.Closure == learner.ClosedRight}
	r.tried[id] = now
	on := itemsOn(t)
	for _, skill := range slices.Sorted(maps.Keys(on)) {
		items, b := on[skill], r.banks[skill]
		if b == nil {
			continue
		}
		if !was.any {
			b.tried++
			if slices.ContainsFunc(results, func(res engine.SkillResult) bool { return res.Skill == skill && res.FirstRight == items }) {
				b.right++
			}
		}
		if now.solved && !was.solved {
			b.solved++
		}
	}
}

// master marks mastered in a reading, as api does, each skill whose tasks are all solved and which
// the model has not mastered: with the highest band of its tasks and the review that never comes. A
// solved task gave the model evidence, so the reading has the skill.
func (r *Run) master(ro *learnermodel.Readout) {
	if r.modelOnly {
		return
	}
	for _, m := range r.modules {
		i := slices.IndexFunc(ro.Modules, func(mr learnermodel.ModuleReadout) bool { return mr.Module == m.ID })
		if i < 0 {
			continue
		}
		skills := ro.Modules[i].Skills
		for j := range skills {
			sk := &skills[j]
			if b := r.banks[sk.Skill]; b != nil && b.done() && !sk.Mastered {
				sk.Mastered, sk.MasteryBand, sk.Review = true, b.band, noReview
			}
		}
	}
}

// issues gives what was handed out of each skill with whether its tasks are passed, as api tells
// the engine.
func (r *Run) issues() map[string]engine.SkillIssue {
	if r.modelOnly {
		return r.issued
	}
	out := maps.Clone(r.issued)
	for _, id := range slices.Sorted(maps.Keys(r.banks)) {
		if r.banks[id].passed() {
			is := out[id]
			is.Skill, is.TasksPassed = id, true
			out[id] = is
		}
	}
	return out
}

// held tells whether the platform holds a skill mastered: the model does, or every task of it is
// solved.
func (r *Run) held(id string) bool {
	b := r.banks[id]
	return masteredIn(r.state, id) || !r.modelOnly && b != nil && b.done()
}

// Mastery is what the platform holds mastered at the end of a run, over the skills with a verdict
// and a pool (M14): how many there are, how many it holds mastered, how many of those by their tasks
// alone, and how many of those the truth has not mastered at the band they are held at.
type Mastery struct {
	Skills int `json:"skills"`
	Held   int `json:"held"`
	Tasks  int `json:"tasks"`
	False  int `json:"false"`
}

// mastery reads the end of the run: the close of its last attempt, or its last choice.
func (r *Run) mastery() (*Mastery, error) {
	if len(r.rec.Steps) == 0 {
		return nil, nil
	}
	last := r.rec.Steps[len(r.rec.Steps)-1]
	at := last.Input.Time
	for _, a := range last.Attempts {
		at = max(at, a.End)
	}
	ro, err := r.readAt(at)
	if err != nil {
		return nil, err
	}
	r.master(&ro)
	out := &Mastery{}
	for _, id := range slices.Sorted(maps.Keys(r.banks)) {
		out.Skills += b2i(r.banks[id].tasks > 0)
	}
	for _, mr := range ro.Modules {
		for _, sk := range mr.Skills {
			if b := r.banks[sk.Skill]; b == nil || b.tasks == 0 || !sk.Mastered {
				continue
			}
			out.Held++
			out.Tasks += b2i(byTasksAlone(sk))
			out.False += b2i(!r.l.TrulyMasteredAt(sk.Skill, sk.MasteryBand.Place, at))
		}
	}
	return out, nil
}
