package run

import (
	"fmt"
	"slices"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
)

// aim sets the goal, with the moment a month later it ends at, and the reach of each watched area
// before the learner's first choice, at its time: an area reaches by the skills the preview of the
// goal names for it on the input of then — the first five skills the tutor is shown —, the same on
// the same learners with the goal set and with none, since nothing came before. An area the
// preview names nothing of is reached before the first answer, as the goal on it ends then.
func (r *Run) aim(at int64) error {
	r.aimed = true
	if r.goal != "" {
		r.until = monthLater(at)
	}
	if len(r.watches) == 0 {
		return nil
	}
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
	return nil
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

// settle ends the goal as api does when it reads the goal for the engine: a month after it was set,
// or before that by its result — the engine's preview of the area empty says that it has nothing
// left within reach, and the goal ends as reached —, so that this input and every one after it
// give none; at the first choice too, when the area has nothing within reach from the setting. A watched area the
// preview leaves nothing of is reached then, on the learners with no goal as on those with it. The
// end by the area's level is not the simulator's: learner-model gives no level of an area.
func (r *Run) settle(in *engine.Input) error {
	left := map[string]bool{}
	empty := func(area string) (bool, error) {
		if l, ok := left[area]; ok {
			return !l, nil
		}
		skills, err := r.preview(*in, area, in.Time)
		left[area] = len(skills) > 0
		return len(skills) == 0, err
	}
	for i := range r.rec.Goal {
		g := &r.rec.Goal[i]
		if g.Answers >= 0 {
			continue
		}
		e, err := empty(g.Area)
		if err != nil {
			return err
		}
		if e {
			g.Answers = r.rec.Answers
		}
	}
	if r.goal == "" {
		return nil
	}
	if in.Time >= r.until {
		r.rec.MonthOver = r.rec.Answers
		r.goal, in.Goal = "", ""
		return nil
	}
	e, err := empty(r.goal)
	if err != nil || !e {
		return err
	}
	r.rec.Ended = r.rec.Answers
	r.goal, in.Goal = "", ""
	return nil
}

// reach records, for each watched area not reached yet, the first answers so far when the model's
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
