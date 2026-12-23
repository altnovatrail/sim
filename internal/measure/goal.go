package measure

import (
	"slices"
	"strings"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/run"
)

// GoalLength is the time to the goal of a learner who never reaches its item within the run: the
// run's length in answers, as M11 counts a learner who never comes (E7).
const GoalLength = FairLength

// GoalTrace is what E7 and E8 read of one learner's run, written into its line in the cells of the
// goal for the tutor alone: each item the run watched.
type GoalTrace struct {
	Items []GoalReach `json:"items"`
}

// GoalReach is one area of the goal a run watched: the item, "area <code>"; the skills whose
// mastery reaches it; the first answers of items with a verdict from the setting of the goal,
// before the learner's first choice, to the end of the attempt after which the platform held every
// one of them mastered at once, or a goal on the area would end by the area, reached by its level or
// with nothing left, GoalLength when neither came within the run, and whether one came (E7); and E8 on
// the modules outside the area — the learner's modules none of whose skills with a verdict it
// holds —: R* on the last day of the run of their skills with a verdict the truth has mastered
// then, summed with their number, and the choices by repetition or probe of their tasks.
type GoalReach struct {
	Item      string   `json:"item"`
	Skills    []string `json:"skills"`
	Answers   int      `json:"answers"`
	Reached   bool     `json:"reached"`
	Outside   []string `json:"outside"`
	Retention float64  `json:"retention"`
	Retained  int      `json:"retained"`
	Reviews   int      `json:"reviews"`
}

// ItemName gives an area of the goal as a trace names it: "area <code>".
func ItemName(area string) string {
	return "area " + area
}

// Goaled gives the trace of E7 and E8 of one learner's run: nil when the run watched no area.
func Goaled(rec *run.Record) *GoalTrace {
	if len(rec.Goal) == 0 {
		return nil
	}
	t := &GoalTrace{Items: []GoalReach{}}
	var mods []engine.Module
	if len(rec.Steps) > 0 {
		mods = rec.Steps[0].Input.Modules
	}
	l, end, skills := endOf(rec)
	for _, g := range rec.Goal {
		r := GoalReach{Item: ItemName(g.Area), Skills: slices.Clone(g.Skills), Answers: GoalLength, Reached: g.Answers >= 0, Outside: []string{}}
		if r.Reached {
			r.Answers = min(g.Answers, GoalLength)
		}
		for _, m := range mods {
			if !inside(m, g.Area) {
				r.Outside = append(r.Outside, m.Graph.Module)
			}
		}
		of := func(id string) bool {
			return slices.ContainsFunc(r.Outside, func(m string) bool { return strings.HasPrefix(id, m+"/") })
		}
		for _, id := range skills {
			if of(id) && l.TrulyMasteredAt(id, l.TaughtOn(id), end) {
				_, rt, _ := l.Truth(id, end)
				r.Retention += rt
				r.Retained++
			}
		}
		for _, st := range rec.Steps {
			if gives(st) && (st.Choice.Reason == engine.ReasonRepetition || st.Choice.Reason == engine.ReasonProbe) && of(st.Choice.ID) {
				r.Reviews++
			}
		}
		t.Items = append(t.Items, r)
	}
	return t
}

// inside tells whether an area of the goal leads to a skill of a module: it holds one of its skills
// with a verdict, the only skills the goal leads to.
func inside(m engine.Module, area string) bool {
	return slices.ContainsFunc(m.Areas, func(a engine.SkillArea) bool {
		return a.Area == area && slices.ContainsFunc(m.Graph.Skills, func(s learnermodel.Skill) bool {
			return s.ID == a.Skill && s.Assessability == learnermodel.AssessabilityVerdict
		})
	})
}

// goalKeys are the sums of one item of one learner, in the order GoalSums gives them.
var goalKeys = []string{"E7.learners", "E7.answers.sum", "E7.never", "E8.outside", "E8.retention.sum", "E8.retained", "E8.reviews"}

// GoalSums gives the sums of E7 and E8 of one item of one learner, so that a cell of the goal reads
// as a cell of learners: the time to the goal, whether it never came, and on the modules outside
// the area, when it leaves one, R* on the last day with the skills it is summed over and the
// repetitions and probes.
func GoalSums(r GoalReach) Sums {
	vals := []float64{1, float64(r.Answers), b2f(!r.Reached), b2f(len(r.Outside) > 0), r.Retention, float64(r.Retained), float64(r.Reviews)}
	s := Sums{}
	for k, key := range goalKeys {
		s[key] = vals[k]
	}
	return s
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// GoalNumbers are the numbers of E7 and E8 read off a cell of learners by their sums of GoalSums:
// the mean time to the goal, the share who never reach it; the mean R* on the last day of the
// skills of the modules outside the area the truth has mastered then, and the mean repetitions
// and probes of those modules a learner who has one — each read only when there is one.
func GoalNumbers() []Number {
	return []Number{
		{"E7.answers", ratio("E7.answers.sum", "E7.learners")},
		{"E7.never", ratio("E7.never", "E7.learners")},
		{"E8.retention", ratio("E8.retention.sum", "E8.retained")},
		{"E8.reviews", ratio("E8.reviews", "E8.outside")},
	}
}

// GoalPair gives the sums of the learner n with the goal set against the learner n of its twin,
// the same learner with the empty goal, on the same item: each side's sums of GoalSums under the
// prefix "goal." or "none.", and one pair. So a cell of pairs reads as a cell of learners, its
// resamples of n those of both sides at once.
func GoalPair(goal, none GoalReach) Sums {
	s := Sums{"E7.pairs": 1}
	g, n := GoalSums(goal), GoalSums(none)
	for _, key := range goalKeys {
		s["goal."+key], s["none."+key] = g[key], n[key]
	}
	return s
}

// GoalPairNumbers are the numbers read off a cell of pairs of GoalPair: E7.ratio, the mean time to
// the goal with it set over the mean of the same learners with the empty goal; each side's numbers
// of GoalNumbers, in their order, the side's first.
func GoalPairNumbers() []Number {
	out := []Number{{"E7.ratio", ratio("goal.E7.answers.sum", "none.E7.answers.sum")}}
	for _, side := range []string{"goal.", "none."} {
		out = append(out,
			Number{side + "E7.answers", ratio(side+"E7.answers.sum", "E7.pairs")},
			Number{side + "E7.never", ratio(side+"E7.never", "E7.pairs")},
			Number{side + "E8.retention", ratio(side+"E8.retention.sum", side+"E8.retained")},
			Number{side + "E8.reviews", ratio(side+"E8.reviews", side+"E8.outside")},
		)
	}
	return out
}
