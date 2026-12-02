package criterion

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/altnovatrail/sim/internal/bench"
	"github.com/altnovatrail/sim/internal/measure"
	"github.com/altnovatrail/sim/internal/population"
)

// The criterion of the goal for the tutor, written down before the first run of the engine with a
// goal: on the cells of goalCells, the learner n with the item set against the learner n of the
// twin with the empty goal, E7.ratio — the mean time to the goal over the twin's — below
// goalRatioBelow at the high end of its interval; fair under the goal, the cells TD- against D-, as
// the constraint of the judgements holds a candidate against the base; and the gate's numbers to
// the bit with the engine of the goal and no goal set, which the evaluation file records. E8 is
// read beside them and decides nothing here: the gate is to hold it to bands once the populations
// of the goal are in it.
const goalRatioBelow = 1.0

// goalCells are the cells of the goal the criterion reads E7.ratio on, the area and the far skill
// of both maths.
var goalCells = []string{"T-area/" + population.Olympiad + "+" + population.Grade3, "T-skill/" + population.Olympiad + "+" + population.Grade3}

// GoalEvaluation is an evaluation of the goal for the tutor: its name, as its folder
// evaluations/<name>/, the run with its SHA-256, the date, the version of sim that reads it, and
// Exact, which the evaluation file records — every number of the gate the same bits as recorded,
// with the engine of the goal in place of the gate file's and learner-model at the gate file's
// commit. The run is held to no library of the gate file: it is of the engine of the goal and of
// the learner-model its workspace named, both of which the report writes.
type GoalEvaluation struct {
	Name, Date, Version, Digest string
	Run                         *bench.File
	Exact                       bool
}

// GoalResult is what the evaluation of the goal reads: E7 and E8 of each cell of the goal against
// its twin, the checks of fair under the goal, each of the four conditions and whether all hold.
type GoalResult struct {
	GoalEvaluation
	Cells []GoalCellResult
	Fair  []Check
	// Holds are the conditions in their order — the area, the far skill, fair, the gate to the
	// bit —, and All whether every one holds.
	Holds [4]bool
	All   bool
}

// GoalCellResult is one cell of the goal against its twin, on its item: the numbers of
// measure.GoalPairNumbers, E7.ratio first, of Learners learners.
type GoalCellResult struct {
	Cell, Twin, Item string
	Numbers          []measure.Value
	Learners         int
}

// EvaluateGoal reads the evaluation of the goal: a whole run under the engine on the working
// learners, with its invariants and no breach, the cells of goalCells with their twin, and the cells
// of fairness by the grade with and without the goal, each of at least a decisive run's learners.
func EvaluateGoal(e GoalEvaluation) (*GoalResult, error) {
	if e.Name == "" || e.Date == "" || e.Digest == "" {
		return nil, fmt.Errorf("%w: an evaluation of the goal needs its name, its date and the SHA-256 of its run", ErrCriterion)
	}
	if err := whole("the run of the goal", e.Run); err != nil {
		return nil, err
	}
	cells, err := bench.Goal(e.Run)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCriterion, err)
	}
	out := &GoalResult{GoalEvaluation: e}
	for k, name := range goalCells {
		i := slices.IndexFunc(cells, func(c bench.GoalCell) bool { return c.Cell == name })
		switch {
		case i < 0:
			return nil, fmt.Errorf("%w: the run has no cell %s beside its twin %s", ErrCriterion, name, population.GoalTwin)
		case len(cells[i].Pairs) < decisive:
			return nil, fmt.Errorf("%w: cell %s has %d learners, and the evaluation reads %d", ErrCriterion, name, len(cells[i].Pairs), decisive)
		}
		c := cells[i]
		r := GoalCellResult{Cell: c.Cell, Twin: c.Twin, Item: c.Item, Numbers: measure.Read(c.Twin, c.Graph, c.Pairs, measure.GoalPairNumbers()), Learners: len(c.Pairs)}
		ratio := r.Numbers[0]
		out.Holds[k] = ratio.Read && ratio.High < goalRatioBelow
		out.Cells = append(out.Cells, r)
	}
	fairCells, err := bench.Fair(e.Run)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCriterion, err)
	}
	base, goal, err := underGoal(fairCells)
	if err != nil {
		return nil, err
	}
	if out.Fair, err = fair(base, goal); err != nil {
		return nil, err
	}
	out.Holds[2] = !slices.ContainsFunc(out.Fair, func(k Check) bool { return !k.Met })
	out.Holds[3] = e.Exact
	out.All = !slices.Contains(out.Holds[:], false)
	return out, nil
}

// underGoal splits the cells of fairness of a run into those of D-, with no goal, and those of TD-,
// the same learners with the far skill set, named as their D- twins, so that fair holds the goal's
// pairs against the pairs of no goal as it holds a candidate's against the base's. Each grade's
// cell of both is of a decisive run's learners, the same learners in the same order.
func underGoal(cells []bench.FairCell) ([]bench.FairCell, []bench.FairCell, error) {
	var base, goal []bench.FairCell
	for _, c := range cells {
		p, _ := population.Named(c.Population)
		if p.Twin == "" {
			base = append(base, c)
			continue
		}
		twin, _ := population.Named(p.Twin)
		graph := "/" + strings.Join(c.Graph, "+")
		c.Cell, c.Population, c.Reference = twin.Name+graph, twin.Name, twin.Reference+graph
		goal = append(goal, c)
	}
	for _, g := range grades(base) {
		b, t := g.pairs, fairCell(goal, g.cell)
		switch {
		case b == nil || t == nil:
			return nil, nil, fmt.Errorf("%w: the run lacks the cell %s with no goal or with the goal beside its reference", ErrCriterion, g.cell)
		case len(b.Pairs) < decisive:
			return nil, nil, fmt.Errorf("%w: cell %s has %d learners, and the evaluation reads %d", ErrCriterion, g.cell, len(b.Pairs), decisive)
		case !slices.Equal(b.N, t.N):
			return nil, nil, fmt.Errorf("%w: the cell %s with the goal is not of the learners with none", ErrCriterion, g.cell)
		}
	}
	return base, goal, nil
}

// Write writes the report of the evaluation of the goal in Markdown: the criterion, the run, the
// four conditions with their numbers and intervals, E8, the outcome, and the paragraph for the
// DPIA.
func (r *GoalResult) Write(w io.Writer) error {
	var b strings.Builder
	yes := func(ok bool) string {
		if ok {
			return "yes"
		}
		return "no"
	}
	fmt.Fprintf(&b, "# The goal for the tutor: %s\n\n", r.Name)
	b.WriteString("## The criterion\n\n")
	fmt.Fprintf(&b, "Written down before the first run of the engine with a goal, in docs/decisions.md of sim. The populations of the goal run on both maths, a learner who grows as G2-half with the levels of the two modules linked as in A-linked; the goal is set before the learner's first choice, and %s is the same learners with the empty goal. E7, the time to the goal, is the first answers of items with a verdict from the setting until the model holds every skill of the item mastered at once — the far skill or the skills that replaced it, or for the area the skills the preview of the goal names for it alone, at most five —, %d for a learner who never gets there within the run. The goal holds when all four hold: 1 and 2. on %s, E7.ratio — the mean time to the goal with the item set over the mean of the same learners with the empty goal — below %.0f at the high end of its interval; 3. fair under the goal, the cells TD- with the far skill set against D-, the same learners with none, each check as the constraint of the judgements holds a candidate against the base; 4. the gate's numbers, with no goal set, the same bits on the engine of the goal as recorded on the engine before it. The intervals are 95 %%, from %d resamples of the learners' numbers, paired by n. E8, on the modules outside the item, decides nothing here: the gate is to hold it to bands once the populations of the goal are in it.\n\n",
		population.GoalTwin, measure.GoalLength, strings.Join(goalCells, " and "), goalRatioBelow, measure.Resamples)
	b.WriteString("## The run\n\n")
	fmt.Fprintf(&b, "- %s, %d learners a cell, SHA-256 %s\n- sim %s\n- the date: %s\n\n", libraries(r.Run.Header), r.Run.Header.Learners, r.Digest, r.Version, r.Date)
	b.WriteString("## The numbers\n\n| Condition | Numbers | Holds |\n|---|---|---|\n")
	for k, c := range r.Cells {
		fmt.Fprintf(&b, "| %d. E7.ratio of %s against %s, the item %s, %d learners | %s | %s |\n", k+1, c.Cell, c.Twin, c.Item, c.Learners, showInterval(c.Numbers[0]), yes(r.Holds[k]))
	}
	failed := 0
	for _, k := range r.Fair {
		failed += b2i(!k.Met)
	}
	fmt.Fprintf(&b, "| 3. fair under the goal, %d checks | %d failed | %s |\n", len(r.Fair), failed, yes(r.Holds[2]))
	fmt.Fprintf(&b, "| 4. the gate to the bit with no goal set | as the evaluation file records it | %s |\n\n", yes(r.Holds[3]))
	b.WriteString("E7 and E8 of each side:\n\n| Cell | Number | With the goal | With the empty goal |\n|---|---|---|---|\n")
	for _, c := range r.Cells {
		for k := 1; k+4 < len(c.Numbers); k++ {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", c.Cell, strings.TrimPrefix(c.Numbers[k].Name, "goal."), showInterval(c.Numbers[k]), showInterval(c.Numbers[k+4]))
		}
	}
	b.WriteString("\nThe checks of fair under the goal:\n\n")
	for _, k := range r.Fair {
		fmt.Fprintf(&b, "- %s %s: %s, %s\n", k.Cell, k.Number, yes(k.Met), k.Detail)
	}
	verdict := "holds the criterion: all four conditions hold"
	if !r.All {
		verdict = "does not hold the criterion: not every condition holds"
	}
	fmt.Fprintf(&b, "\nThe goal %s.\n\n## For spec's DPIA\n\n", verdict)
	fmt.Fprintf(&b, "On %s, sim ran the engine with the goal for the tutor — %s — on virtual learners of both maths, %d a cell, each against the same learners with the empty goal, by a criterion written down before the first run. The time to the goal, with it set, was %s of the time with none for the area and %s for the far skill. With the far skill set, the modules outside it kept %s repetitions and probes a learner, against %s with no goal, and their skills mastered by the truth kept R* %s on the last day, against %s. Fairness by the grade under the goal held %d of its %d checks. The goal %s. The numbers are given with their 95 %% intervals.\n",
		r.Date, libraries(r.Run.Header), r.Cells[0].Learners, showInterval(r.Cells[0].Numbers[0]), showInterval(r.Cells[1].Numbers[0]),
		showInterval(r.Cells[1].Numbers[4]), showInterval(r.Cells[1].Numbers[8]), showInterval(r.Cells[1].Numbers[3]), showInterval(r.Cells[1].Numbers[7]),
		len(r.Fair)-failed, len(r.Fair), verdict)
	_, err := io.WriteString(w, b.String())
	return err
}
