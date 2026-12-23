// Package population names the populations of virtual learners: each changes one assumption of the
// base population, on the graphs it says, and runs to its limit. Two sides of one assumption take
// half the learners each: the even ones the first side, the odd ones the second.
package population

import (
	"slices"

	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/run"
	"github.com/altnovatrail/sim/internal/synthetic"
)

// The modules of the first slice, by full ID.
const (
	Olympiad = "novatrail/olympiad-math"
	Grade3   = "novatrail/grade-3-math"
)

// Population is a population of virtual learners.
type Population struct {
	Name string
	// Graphs are the graphs it runs on, each the modules of one learner: a learner of olympiad maths
	// and one of school maths are two graphs; a learner of both is one graph of two modules.
	Graphs [][]string
	Limit  run.Limit
	// Reference is the reference population of a family of fairness by the grade, D-, and of
	// C-grade1 beside it: its learner n is the learner n of every population of the family, which
	// takes the reference's unit for every purpose, and the measure M11 reads each against it.
	// Empty for any other population.
	Reference string
	// Twin is, for a population of the goal for the tutor, the population of the same learners with
	// the empty goal: its learner n is the learner n of this one, whose units it takes, and the time to
	// the goal and the cells of fairness under the goal read against it. Empty for any other
	// population.
	Twin string
	// Sets is the kind of the goal for the tutor the population sets before the learner's first
	// choice; empty, no goal.
	Sets Item
	// Watches are the kinds of the goal whose time to the goal the lines of the population record:
	// the one it sets, and on a twin those of the populations that read against it.
	Watches []Item
	// sides change the base population's assumptions, the first for the even learners and the
	// second, when there is one, for the odd.
	sides []func(*learner.Assumptions)
}

// Units gives the population whose units its learners take, the names of their places of randomness,
// <population>/<n>: its twin's for a population of the goal that has one, the reference's for a
// population of fairness, or its own.
func (p Population) Units() string {
	if t, ok := Named(p.Twin); p.Twin != "" && ok {
		return t.Units()
	}
	if p.Reference != "" {
		return p.Reference
	}
	return p.Name
}

// Fair says whether the population reads against a reference, as those of fairness by the grade,
// C-grade1 and those of fairness under the goal do: the engine's ceiling does not run it, its lines
// carry the trace of M11, and only the constraint of fairness reads its cells, no other check of a
// criterion.
func (p Population) Fair() bool {
	return p.Reference != ""
}

// Assumptions gives the assumptions of the n-th learner of the population: the base population's,
// changed by its side.
func (p Population) Assumptions(n int) learner.Assumptions {
	a := learner.Base()
	if len(p.sides) > 0 {
		p.sides[p.Side(n)](&a)
	}
	return a
}

// Side gives the side of the n-th learner, from 0: the learners take the sides in turn.
func (p Population) Side(n int) int {
	return n % max(1, len(p.sides))
}

var (
	maths    = [][]string{{Olympiad}, {Grade3}}
	olympiad = [][]string{{Olympiad}}
	grade3   = [][]string{{Grade3}}
	// anchored is the graph of A-: a learner of a module whose skill rests on an anchor skill and of
	// the module that teaches it. Olympiad maths rests skills on skills school maths teaches, so it is
	// the two published maths together.
	anchored = [][]string{{Olympiad, Grade3}}
)

func one(f func(*learner.Assumptions)) []func(*learner.Assumptions) {
	return []func(*learner.Assumptions){f}
}

func two(f, g func(*learner.Assumptions)) []func(*learner.Assumptions) {
	return []func(*learner.Assumptions){f, g}
}

// Standalone are the populations of standalone, carried over as assumptions and not as code. Their
// graphs are both maths unless said; G7 runs on school maths for grade 3, the one published package
// with a choice.
var Standalone = []Population{
	{Name: "G0", Graphs: maths, Limit: run.Maths},
	{Name: "G1", Graphs: maths, Limit: run.Maths, sides: two(
		func(a *learner.Assumptions) { a.LevelShift = -2.5 },
		func(a *learner.Assumptions) { a.LevelShift = 2.5 },
	)},
	{Name: "G2", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.LearnLevel, a.LearnSkill, a.LearnReturn = 0.01, 0.02, 0.01
	})},
	{Name: "G2-half", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.LearnLevel, a.LearnSkill, a.LearnReturn = 0.005, 0.01, 0.01
	})},
	{Name: "G2-fading", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.LearnLevel, a.LearnSkill, a.LearnReturn, a.LearnFade = 0.01, 0.02, 0.01, 50
	})},
	{Name: "G3", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.JumpBy, a.JumpFrom, a.JumpTo = 1, 50, 150
	})},
	{Name: "G3-drop", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.JumpBy, a.JumpFrom, a.JumpTo = -1, 50, 150
	})},
	{Name: "G4-band", Graphs: olympiad, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.BandBias = 0.75 })},
	{Name: "G5", Graphs: maths, Limit: run.Maths, sides: two(
		func(a *learner.Assumptions) { a.SkillHalves, a.SkillSpread = 0.75, 0.25 },
		func(a *learner.Assumptions) { a.SkillHalves, a.SkillSpread = -0.75, 0.25 },
	)},
	{Name: "G6", Graphs: maths, Limit: run.Maths, sides: two(
		func(a *learner.Assumptions) { a.Slope = 0.5 },
		func(a *learner.Assumptions) { a.Slope = 2 },
	)},
	{Name: "G7", Graphs: grade3, Limit: run.Maths, sides: two(
		func(a *learner.Assumptions) { a.ChoiceGuess = 0 },
		func(a *learner.Assumptions) { a.ChoiceGuess = 1.5 },
	)},
	{Name: "G8", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.TechniqueChance, a.TechniqueLift = 0.2, 0.5
	})},
	{Name: "G0-exact", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.Miss = 0 })},
	{Name: "G0-miss0.25", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.Miss = 0.25 })},
	{Name: "G0-miss1", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.Miss = 1 })},
	{Name: "G0-start0.5", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.StartSpread = 0.5 })},
	{Name: "G0-start2", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.StartSpread = 2 })},
	{Name: "G0-skills0.3", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.SkillSpread = 0.3 })},
	{Name: "G0-skills1", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.SkillSpread = 1 })},
}

// breaks gives the calendar of F-model, which every F- population runs on: a day is a session with
// the chance 3/7, and one break of 14–60 days begins on a day from the 30th to the 60th and ends by
// the 120th of 180.
func breaks(a *learner.Assumptions) {
	a.SessionChance = 3.0 / 7
	a.BreakStartFrom, a.BreakStartTo, a.BreakMin, a.BreakMax, a.BreakEndBy = 30, 60, 14, 60, 120
}

// Own are the populations of NovaTrail's own model and engine: the scale of bands, guessing of a
// predicate, an adult without a grade, an unreadable answer (S-); forgetting by other laws, on a
// calendar with a break (F-); pages of short items (W-); the anchor skill (A-); lessons (L-).
// S-predicate runs on the synthetic sheet alone: no published package has a predicate, and in
// the criterion and the gate its checks are "no graph".
var Own = []Population{
	{Name: "S-scale1.5", Graphs: olympiad, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.BandStep = 1.5 })},
	{Name: "S-scale3.5", Graphs: olympiad, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.BandStep = 3.5 })},
	{Name: "S-predicate", Graphs: [][]string{{synthetic.Sheet}}, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.PredicateGuess = 0.1 })},
	{Name: "S-adult", Graphs: olympiad, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.Adult, a.AdultFrom, a.AdultTo = true, 2.5, 5
	})},
	{Name: "S-unreadable", Graphs: olympiad, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.UnreadableEvery = 20 })},
	{Name: "F-model", Graphs: maths, Limit: run.Forgetting, sides: one(breaks)},
	{Name: "F-none", Graphs: maths, Limit: run.Forgetting, sides: one(func(a *learner.Assumptions) { breaks(a); a.Forgets = false })},
	{Name: "F-exp", Graphs: maths, Limit: run.Forgetting, sides: one(func(a *learner.Assumptions) {
		breaks(a)
		a.ExponentialLaw, a.LawBase = true, 0.9
	})},
	{Name: "F-C1", Graphs: maths, Limit: run.Forgetting, sides: one(func(a *learner.Assumptions) { breaks(a); a.LawC = 1 })},
	{Name: "F-growth5", Graphs: maths, Limit: run.Forgetting, sides: one(func(a *learner.Assumptions) { breaks(a); a.Growth = 5 })},
	{Name: "F-break", Graphs: maths, Limit: run.Forgetting, sides: one(func(a *learner.Assumptions) { breaks(a); a.BreakDrop = 1 })},
	{Name: "W-shock", Graphs: grade3, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.AttemptShock = 1 })},
	{Name: "W-error", Graphs: grade3, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.ErrorChance = 0.2 })},
	{Name: "W-badday", Graphs: grade3, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.BadDayChance, a.BadDayDrop = 0.1, 1
	})},
	{Name: "W-repeat", Graphs: maths, Limit: run.Maths, sides: one(func(a *learner.Assumptions) {
		a.RepeatChance, a.RepeatDays = 0.95, 30
	})},
	{Name: "A-linked", Graphs: anchored, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.LevelCorrelation = 0.7 })},
	{Name: "A-unpractised", Graphs: anchored, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.TeacherBoost = 2 })},
	{Name: "A-fading", Graphs: anchored, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.TeacherFades = true })},
	{Name: "L-abandon", Graphs: olympiad, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.AbandonChance = 0.2 })},
	{Name: "L-explain", Graphs: olympiad, Limit: run.Maths, sides: one(func(a *learner.Assumptions) { a.ExplainLift = 0.25 })},
}

// Reference is the reference population of fairness by the grade, D-grade3.
const Reference = "D-grade3"

// Fairness are the populations of fairness by the grade, on olympiad maths, the one published
// package that names more than one grade: the assumptions of G0, the learner's grade fixed at 1, 3
// or 5, a grade a start band, and the truth of grade 3 under each, so that the model starts a band
// below the truth's, at it and a band above it.
var Fairness = []Population{
	{Name: "D-grade1", Graphs: olympiad, Limit: run.Maths, Reference: Reference, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 1, 3 })},
	{Name: Reference, Graphs: olympiad, Limit: run.Maths, Reference: Reference, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 3, 3 })},
	{Name: "D-grade5", Graphs: olympiad, Limit: run.Maths, Reference: Reference, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade = 5, 3 })},
}

// Rules are the populations of the short run of the three rules of the learner model (a low start,
// an adult's correction and a guard) beside those of fairness, run only by name, so that no run of
// all the populations has them: C-grade1 is D-grade1 — grade 1, the truth of grade 3 and the unit
// of the reference — with an adult who corrects the module level to the truth's band after
// CorrectAfter answers.
var Rules = []Population{
	{Name: "C-grade1", Graphs: olympiad, Limit: run.Maths, Reference: Reference, sides: one(func(a *learner.Assumptions) { a.Grade, a.TruthGrade, a.CorrectAfter = 1, 3, CorrectAfter })},
}

// PoolReference is the reference population of fairness by the grade on a pool a learner can solve
// whole.
const PoolReference = "P-grade3"

// Pools are the populations of fairness by the grade under the platform's "mastered", run only by
// name: D- with the tasks and the lessons of the truth's band alone, as a module of one grade gives,
// so that a learner can solve every task of a skill.
var Pools = []Population{
	pool("P-grade1", 1), pool(PoolReference, 3), pool("P-grade5", 5),
}

func pool(name string, grade int32) Population {
	return Population{Name: name, Graphs: olympiad, Limit: run.Maths, Reference: PoolReference, sides: one(func(a *learner.Assumptions) {
		a.Grade, a.TruthGrade, a.TrueBandOnly = grade, 3, true
	})}
}

// CorrectAfter is the answers after which the adult of C-grade1 corrects the level: about one
// session, as the criterion of fairness counts fifty answers five sessions.
const CorrectAfter = 10

// All gives the populations the bench has, a copy, so that no caller changes them for another.
func All() []Population {
	return slices.Concat(Standalone, Own, Fairness)
}

// Named gives a population by its name.
func Named(name string) (Population, bool) {
	// The lists one by one, not All(): a bench reads a population by the name of each line.
	for _, ps := range [...][]Population{Standalone, Own, Fairness, Rules, Pools, Goals} {
		if i := slices.IndexFunc(ps, func(p Population) bool { return p.Name == name }); i >= 0 {
			return ps[i], true
		}
	}
	return Population{}, false
}
