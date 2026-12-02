package population

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/pack"
	"github.com/altnovatrail/sim/internal/run"
)

// Item is the kind of an item of the goal for the tutor that a population sets or watches, each
// chosen by its rule on the modules of the learner's graph, so that every learner of a cell has the
// same goal.
type Item string

const (
	// AreaItem is the area that holds skills with a verdict in the most of the modules, then the
	// most such skills, then the least code (AreaOf).
	AreaItem Item = "area"
	// SkillItem is the far skill: of the skills with a verdict taught at the band of GoalGrade, the one
	// with the most prerequisites in depth (FarSkill).
	SkillItem Item = "skill"
)

// GoalGrade is the grade the far skill is taught at: the one grade both maths name, and that of the
// reference of fairness by the grade, so that the skill is one the learners' own grade is taught.
const GoalGrade = 3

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
// no run of all the populations has them: on both maths, T-none watches the area and the far skill
// with the empty goal, and T-area and T-skill are its learners with the one item set before the
// first choice; on olympiad maths, TD- are the cells of fairness by the grade with the far skill
// set, each the learners of its D- twin, read against TD-grade3 as D- are against D-grade3.
var Goals = []Population{
	{Name: GoalTwin, Graphs: anchored, Limit: run.Maths, Watches: []Item{AreaItem, SkillItem}, sides: one(goalLearner)},
	{Name: "T-area", Graphs: anchored, Limit: run.Maths, Twin: GoalTwin, Sets: []Item{AreaItem}, Watches: []Item{AreaItem}, sides: one(goalLearner)},
	{Name: "T-skill", Graphs: anchored, Limit: run.Maths, Twin: GoalTwin, Sets: []Item{SkillItem}, Watches: []Item{SkillItem}, sides: one(goalLearner)},
	{Name: "TD-grade1", Graphs: olympiad, Limit: run.Maths, Reference: GoalReference, Twin: "D-grade1", Sets: []Item{SkillItem}, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 1, 3 })},
	{Name: GoalReference, Graphs: olympiad, Limit: run.Maths, Reference: GoalReference, Twin: Reference, Sets: []Item{SkillItem}, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 3, 3 })},
	{Name: "TD-grade5", Graphs: olympiad, Limit: run.Maths, Reference: GoalReference, Twin: "D-grade5", Sets: []Item{SkillItem}, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 5, 3 })},
}

// GoalReference is the reference of fairness by the grade under the goal, the learners of D-grade3
// with the far skill set.
const GoalReference = "TD-grade3"

// Goal gives the items of the goal the population sets on the modules of a graph, and those it
// watches, each by its rule; an error when a rule finds nothing there.
func (p Population) Goal(mods []*pack.Module) (sets, watches []engine.GoalItem, err error) {
	of := func(items []Item) ([]engine.GoalItem, error) {
		var out []engine.GoalItem
		for _, it := range items {
			g, err := GoalItem(it, mods)
			if err != nil {
				return nil, fmt.Errorf("population %s: %w", p.Name, err)
			}
			out = append(out, g)
		}
		return out, nil
	}
	if sets, err = of(p.Sets); err != nil {
		return nil, nil, err
	}
	watches, err = of(p.Watches)
	return sets, watches, err
}

// GoalItem gives the item of a kind on the modules of a graph, by its rule.
func GoalItem(it Item, mods []*pack.Module) (engine.GoalItem, error) {
	switch it {
	case AreaItem:
		if a, ok := AreaOf(mods); ok {
			return engine.GoalItem{Area: a}, nil
		}
	case SkillItem:
		if s, ok := FarSkill(mods); ok {
			return engine.GoalItem{Skill: s}, nil
		}
	default:
		return engine.GoalItem{}, fmt.Errorf("no item of the goal %q", it)
	}
	return engine.GoalItem{}, fmt.Errorf("the modules %s have no %s for the goal", moduleIDs(mods), it)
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

// FarSkill gives the far skill of the goal on modules: of the skills with a verdict taught at the
// band of GoalGrade in their module, the one with the most prerequisites in depth — the skills of
// its module it needs, through their prerequisites too; an anchor skill is none, as the goal's list
// of a skill holds none —, then of the deepest tier, then the least full ID byte by byte; false when
// no module teaches a skill with a verdict at that band.
func FarSkill(mods []*pack.Module) (string, bool) {
	type far struct {
		id          string
		needs, tier int
	}
	var all []far
	for _, m := range mods {
		band := slices.IndexFunc(m.Graph.Bands, func(b learnermodel.Band) bool { return slices.Contains(b.Grades, GoalGrade) })
		if band < 0 {
			continue
		}
		for _, s := range m.Graph.Skills {
			if s.Assessability == learnermodel.AssessabilityVerdict && slices.Contains(s.BandsTaught, m.Graph.Bands[band].Place) {
				all = append(all, far{s.ID, len(pack.Needs(m.Graph, s.ID)), int(s.Tier)})
			}
		}
	}
	if len(all) == 0 {
		return "", false
	}
	best := slices.MinFunc(all, func(a, b far) int {
		return cmp.Or(cmp.Compare(b.needs, a.needs), cmp.Compare(b.tier, a.tier), strings.Compare(a.id, b.id))
	})
	return best.id, true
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
