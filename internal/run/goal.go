package run

import (
	"fmt"
	"slices"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
)

// aim sets the goal and the reach of each watched item before the learner's first choice, at its
// time: a skill item reaches by its skill, or by the skills that replaced it when the current
// version of its module retired it; an area item by the skills the preview of the goal names for
// that item alone on the input of then — the first five skills the tutor is shown —, the same on
// the same learners with the goal set and with none, since nothing came before.
func (r *Run) aim(at int64) error {
	r.aimed = true
	for _, item := range r.watches {
		var skills []string
		if item.Skill != "" {
			skills = r.replaced(item.Skill)
		} else {
			in, err := r.input(at)
			if err != nil {
				return err
			}
			in.Goal = []engine.GoalItem{item}
			preview, err := engine.PreviewGoal(in)
			if err != nil {
				return fmt.Errorf("%w: the engine refuses the preview of the goal at %d: %w", ErrRun, at, err)
			}
			for _, p := range preview {
				skills = append(skills, p.Skill)
			}
		}
		if len(skills) == 0 {
			return fmt.Errorf("%w: the item %+v of the goal leads to no skill of the learner's modules", ErrRun, item)
		}
		r.rec.Goal = append(r.rec.Goal, Reach{Item: item, Skills: skills, Answers: -1})
	}
	r.reach()
	return nil
}

// replaced gives the skills a skill of the goal reaches by: itself, when a module of the run has
// it; the skills that replaced it, when the current version of its module retired it; none
// otherwise.
func (r *Run) replaced(id string) []string {
	for _, m := range r.modules {
		if slices.ContainsFunc(m.Graph.Skills, func(s learnermodel.Skill) bool { return s.ID == id }) {
			return []string{id}
		}
		if i := slices.IndexFunc(m.Graph.Retired, func(s learnermodel.RetiredSkill) bool { return s.ID == id }); i >= 0 {
			return slices.Clone(m.Graph.Retired[i].ReplacedBy)
		}
	}
	return nil
}

// reach records, for each watched item not reached yet, the first answers so far when the model's
// state holds every skill of its reach mastered.
func (r *Run) reach() {
	for i := range r.rec.Goal {
		g := &r.rec.Goal[i]
		if g.Answers < 0 && !slices.ContainsFunc(g.Skills, func(id string) bool { return !masteredIn(r.state, id) }) {
			g.Answers = r.rec.Answers
		}
	}
}

// masteredIn tells whether the model's state holds a skill mastered.
func masteredIn(s learnermodel.State, id string) bool {
	for _, m := range s.Modules {
		if i := slices.IndexFunc(m.Skills, func(sk learnermodel.SkillState) bool { return sk.Skill == id }); i >= 0 {
			return m.Skills[i].Mastered
		}
	}
	return false
}
