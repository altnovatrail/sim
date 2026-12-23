package run

import (
	"fmt"
	"math"
	"slices"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/pack"
)

// The area's end of a goal, as api's internal/learning/goal.go holds it: its level is reachedLevel or
// more on fewTasks tasks or more. That package no other repository can import, so a change there is
// made here too.
const (
	reachedLevel = 80
	fewTasks     = 20
)

// aim sets the goal, with the moment a month later it ends at, and the reach of each watched area
// before the learner's first choice, at its time: an area reaches by the skills the preview of the
// goal names for it on the input of then — the first five skills the tutor is shown —, the same on
// the same learners with the goal set and with none, since nothing came before. A goal whose area
// has nothing left from the setting ends then.
func (r *Run) aim(at int64) error {
	r.aimed = true
	if r.goal != "" {
		r.until = monthLater(at)
	}
	if len(r.watches) > 0 {
		in, err := r.input(at)
		if err != nil {
			return err
		}
		for _, area := range r.watches {
			skills, err := r.preview(in, area, at)
			if err != nil {
				return err
			}
			r.rec.Goal = append(r.rec.Goal, Reach{Area: area, Skills: skills, Answers: -1})
		}
		r.reach()
	}
	return r.judge(at)
}

// preview gives the skills the engine's preview of the goal names for an area on an input.
func (r *Run) preview(in engine.Input, area string, at int64) ([]string, error) {
	in.Goal = area
	preview, err := engine.PreviewGoal(in)
	if err != nil {
		return nil, fmt.Errorf("%w: the engine refuses the preview of the goal at %d: %w", ErrRun, at, err)
	}
	var skills []string
	for _, p := range preview {
		skills = append(skills, p.Skill)
	}
	return skills, nil
}

// expire ends the goal once a month has passed since it was set, which api asks first of every end,
// whenever it reads the goal.
func (r *Run) expire(at int64) {
	if r.goal != "" && at >= r.until {
		r.rec.MonthOver, r.goal = r.rec.Answers, ""
	}
}

// judge ends the goal at a time as api does after each attempt that gives evidence: a month passed;
// else by its area, reached by its level, or with nothing left. Every input after it gives none. A
// watched area is reached once a goal on it would end by the area, on the learners with no goal as
// on those with it.
func (r *Run) judge(at int64) error {
	r.expire(at)
	open := func(g Reach) bool { return g.Answers < 0 }
	if r.goal == "" && !slices.ContainsFunc(r.rec.Goal, open) {
		return nil
	}
	in, err := r.input(at)
	if err != nil {
		return err
	}
	for i := range r.rec.Goal {
		g := &r.rec.Goal[i]
		if !open(*g) {
			continue
		}
		reached, left, err := r.areaEnd(in, g.Area)
		if err != nil {
			return err
		}
		if reached || !left {
			g.Answers = r.rec.Answers
		}
	}
	if r.goal == "" {
		return nil
	}
	reached, left, err := r.areaEnd(in, r.goal)
	switch {
	case err != nil:
		return err
	case reached:
		r.rec.Reached = r.rec.Answers
	case !left:
		r.rec.NothingLeft = r.rec.Answers
	default:
		return nil
	}
	r.goal = ""
	return nil
}

// areaEnd tells on an input whether the level of an area reaches a goal on it, and whether the
// engine has a skill of it left.
func (r *Run) areaEnd(in engine.Input, area string) (reached, left bool, err error) {
	level, tasks := r.areaLevel(in.Readout, area)
	in.Goal = area
	if left, err = engine.AreaLeft(in); err != nil {
		return false, false, fmt.Errorf("%w: the engine refuses the end of the goal at %d: %w", ErrRun, in.Time, err)
	}
	return tasks >= fewTasks && level >= reachedLevel, left, nil
}

// ability is an area in a module, as the profile of abilities counts it.
type ability struct{ module, area string }

// answer counts a closed attempt into the abilities of its module: one task for each area a skill
// with a verdict of which is primary in an item of the task.
func (r *Run) answer(m *pack.Module, t *pack.Task) {
	on := itemsOn(t)
	seen := map[string]bool{}
	for _, a := range m.Areas {
		if on[a.Skill] > 0 && verdictIn(m.Graph, a.Skill) && !seen[a.Area] {
			seen[a.Area] = true
			r.answered[ability{m.ID, a.Area}]++
		}
	}
}

// areaLevel gives the level of an area from 0 to 100, 0 with none, and the tasks answered in it, as
// api counts them over the modules: the levels of the modules, each a whole number and weighed by its
// tasks, and their mean rounded half up.
func (r *Run) areaLevel(ro learnermodel.Readout, area string) (level, tasks int64) {
	var sum, weight int64
	for _, m := range r.suited {
		n := r.answered[ability{m.Graph.Module, area}]
		tasks += n
		if l, ok := moduleLevel(ro, m, area); ok {
			sum, weight = sum+l*n, weight+n
		}
	}
	if weight == 0 {
		return 0, tasks
	}
	return (2*sum + weight) / (2 * weight), tasks
}

// moduleLevel gives the level of an area in a module: the mean chance of the model on each skill of
// the area with a verdict and evidence, weighed by its evidence, as a whole number from 0 to 100,
// rounded half up; false with no such skill. The skills are summed in the order of their IDs, as api
// sums them, and each product is rounded before its sum, so that no build fuses the two.
func moduleLevel(ro learnermodel.Readout, m engine.Module, area string) (int64, bool) {
	i := slices.IndexFunc(ro.Modules, func(mr learnermodel.ModuleReadout) bool { return mr.Module == m.Graph.Module })
	if i < 0 {
		return 0, false
	}
	evidence := map[string]int64{}
	for _, sk := range ro.Modules[i].Skills {
		evidence[sk.Skill] = sk.EvidenceCount
	}
	var skills []string
	for _, a := range m.Areas {
		if a.Area == area && verdictIn(m.Graph, a.Skill) {
			skills = append(skills, a.Skill)
		}
	}
	slices.Sort(skills)
	var chance, weight float64
	for _, id := range skills {
		n := evidence[id]
		if n <= 0 {
			continue
		}
		lv, ok := ro.SkillLevel(m.Graph.Module, id)
		if !ok {
			continue
		}
		w := float64(n)
		chance += float64(w * lv.Chance)
		weight += w
	}
	if weight == 0 {
		return 0, false
	}
	return int64(math.Floor(float64(100*float64(chance/weight)) + 0.5)), true
}

// reach records, for each watched area not reached yet, the first answers so far when the platform
// holds every skill of its reach mastered. An area the preview named no skill of has only its end.
func (r *Run) reach() {
	for i := range r.rec.Goal {
		g := &r.rec.Goal[i]
		if g.Answers < 0 && len(g.Skills) > 0 && !slices.ContainsFunc(g.Skills, func(id string) bool { return !r.held(id) }) {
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

// monthLater gives the moment a month after a time, as api gives the end of a goal: the same
// moment of the same day of the next month by UTC, or of its last day when it has none. Times are
// after 1970.
func monthLater(at int64) int64 {
	y, m, d := civil(at / secondsPerDay)
	y, m = y+m/12, m%12+1 // the next month
	days := daysFrom(y+m/12, m%12+1, 1) - daysFrom(y, m, 1)
	return daysFrom(y, m, min(d, days))*secondsPerDay + at%secondsPerDay
}

// secondsPerDay is the length of a day of UTC.
const secondsPerDay = 86400

// civil gives the year, month and day of UTC of a count of days since 1970-01-01, by the proleptic
// Gregorian calendar.
func civil(days int64) (y, m, d int64) {
	z := days + 719468
	era := z / 146097
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	y, d = yoe+era*400, doy-(153*mp+2)/5+1
	if m = mp + 3; m > 12 {
		m -= 12
	}
	if m <= 2 {
		y++
	}
	return y, m, d
}

// daysFrom gives the count of days since 1970-01-01 of a day of UTC, civil's inverse.
func daysFrom(y, m, d int64) int64 {
	if m <= 2 {
		y--
	}
	era := y / 400
	yoe := y - era*400
	doy := (153*((m+9)%12)+2)/5 + d - 1
	return era*146097 + yoe*365 + yoe/4 - yoe/100 + doy - 719468
}
