package population

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/pack"
	"github.com/altnovatrail/sim/internal/run"
)

// Item is the kind of the goal for the tutor that a population sets or watches, chosen by its rule
// on the modules of the learner's graph, so that every learner of a cell has the same goal.
type Item string

// AreaItem is the one kind of the goal: the area that holds skills with a verdict in the most of
// the modules, then the most such skills, then the least code (AreaOf).
const AreaItem Item = "area"

// GoalTwin is the twin of the populations of the goal on both maths: the same learners with the
// empty goal.
const GoalTwin = "T-none"

// goalLearner is the learner of the goal on both maths: the main population's growth, G2-half, and
// the link of the levels of the two modules of A-linked. The goal leads to skills to master, and a
// learner who does not learn would master only what the truth held from the start.
func goalLearner(a *learner.Assumptions) {
	a.LearnLevel, a.LearnSkill, a.LearnReturn = 0.005, 0.01, 0.01
	a.LevelCorrelation = 0.7
}

// Goals are the populations of the goal for the tutor, run only by name, as the rules are, so that
// no run of all the populations has them: on both maths, T-none watches the area with the empty
// goal, and T-area is its learners with the area set before the first choice; on olympiad maths,
// TD- are the cells of fairness by the grade with the area of olympiad maths set, each the learners
// of its D- twin, read against TD-grade3 as D- are against D-grade3.
var Goals = []Population{
	{Name: GoalTwin, Graphs: anchored, Limit: run.Maths, Watches: []Item{AreaItem}, sides: one(goalLearner)},
	{Name: "T-area", Graphs: anchored, Limit: run.Maths, Twin: GoalTwin, Sets: AreaItem, Watches: []Item{AreaItem}, sides: one(goalLearner)},
	{Name: "TD-grade1", Graphs: olympiad, Limit: run.Maths, Reference: GoalReference, Twin: "D-grade1", Sets: AreaItem, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 1, 3 })},
	{Name: GoalReference, Graphs: olympiad, Limit: run.Maths, Reference: GoalReference, Twin: Reference, Sets: AreaItem, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 3, 3 })},
	{Name: "TD-grade5", Graphs: olympiad, Limit: run.Maths, Reference: GoalReference, Twin: "D-grade5", Sets: AreaItem, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 5, 3 })},
}

// GoalReference is the reference of fairness by the grade under the goal, the learners of D-grade3
// with the area set.
const GoalReference = "TD-grade3"

// Goal gives the area the population sets on the modules of a graph, empty when it sets none, and
// the areas it watches, each by its rule; an error when a rule finds nothing there.
func (p Population) Goal(mods []*pack.Module) (goal string, watches []string, err error) {
	if p.Sets != "" {
		if goal, err = GoalArea(p.Sets, mods); err != nil {
			return "", nil, fmt.Errorf("population %s: %w", p.Name, err)
		}
	}
	for _, it := range p.Watches {
		w, err := GoalArea(it, mods)
		if err != nil {
			return "", nil, fmt.Errorf("population %s: %w", p.Name, err)
		}
		watches = append(watches, w)
	}
	return goal, watches, nil
}

// GoalArea gives the area of the goal of a kind on the modules of a graph, by its rule.
func GoalArea(it Item, mods []*pack.Module) (string, error) {
	if it != AreaItem {
		return "", fmt.Errorf("no kind of the goal %q", it)
	}
	if a, ok := AreaOf(mods); ok {
		return a, nil
	}
	return "", fmt.Errorf("the modules %s have no %s for the goal", moduleIDs(mods), it)
}

// AreaOf gives the area of the goal on modules: the one that holds skills with a verdict in the most
// of them, then the most such skills, then the least code byte by byte; false when no skill with a
// verdict has an area.
func AreaOf(mods []*pack.Module) (string, bool) {
	type count struct {
		area            string
		modules, skills int
	}
	var counts []count
	for _, m := range mods {
		var seen []string
		for _, a := range m.Areas {
			if !verdict(m.Graph, a.Skill) {
				continue
			}
			i := slices.IndexFunc(counts, func(c count) bool { return c.area == a.Area })
			if i < 0 {
				counts, i = append(counts, count{area: a.Area}), len(counts)
			}
			counts[i].skills++
			if !slices.Contains(seen, a.Area) {
				seen = append(seen, a.Area)
				counts[i].modules++
			}
		}
	}
	if len(counts) == 0 {
		return "", false
	}
	best := slices.MinFunc(counts, func(a, b count) int {
		return cmp.Or(cmp.Compare(b.modules, a.modules), cmp.Compare(b.skills, a.skills), strings.Compare(a.area, b.area))
	})
	return best.area, true
}

// verdict tells whether a skill of a graph has the assessability verdict.
func verdict(g learnermodel.Graph, id string) bool {
	return slices.ContainsFunc(g.Skills, func(s learnermodel.Skill) bool {
		return s.ID == id && s.Assessability == learnermodel.AssessabilityVerdict
	})
}

func moduleIDs(mods []*pack.Module) string {
	var ids []string
	for _, m := range mods {
		ids = append(ids, m.ID)
	}
	return strings.Join(ids, "+")
}
