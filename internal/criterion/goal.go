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

// The criterion of the goal for the tutor, written down before the run: on goalCell, the learner n
// with the area set against the learner n of the twin with the empty goal, E7.ratio — the mean time
// to the goal over the twin's — below goalRatioBelow at the high end of its interval; fair under
// the goal, the cells TD- against D-, as the constraint of the judgements holds a candidate against
// the base; and the gate's numbers to the bit with no goal set, before and with the change that is
// judged, which the evaluation file records. E8 is read beside them when the area leaves a module
// outside, and decides nothing.
const goalRatioBelow = 1.0

// goalCell is the cell of the goal the criterion reads E7.ratio on, the area of both maths.
const goalCell = "T-area/" + population.Olympiad + "+" + population.Grade3

// GoalEvaluation is an evaluation of the goal for the tutor: its name, as its folder
// evaluations/<name>/, the run with its SHA-256, the date, the version of sim that reads it, and
// Exact, which the evaluation file records — every number of the gate with no goal set the same bits
// as recorded before the change that is judged, of the engine or of the simulator's end of the goal.
// The run is held to no library of the gate file: it is of the engine of the goal and of
// the learner-model its workspace named, both of which the report writes.
type GoalEvaluation struct {
	Name, Date, Version, Digest string
	Run                         *bench.File
	Exact                       bool
}

// GoalResult is what the evaluation of the goal reads: E7 and E8 of the cell of the goal against
// its twin, the checks of fair under the goal, how the goals ended, each of the three
// conditions and whether all hold.
type GoalResult struct {
	GoalEvaluation
	Cell GoalCellResult
	Fair []Check
	// Ends are the ends of the goal in each cell that sets it.
	Ends []GoalEnds
	// Holds are the conditions in their order — the area, fair, the gate to the bit —, and All
	// whether every one holds.
	Holds [3]bool
	All   bool
}

// GoalCellResult is the cell of the goal against its twin, on its area: the numbers of
// measure.GoalPairNumbers, E7.ratio first, of Learners learners.
type GoalCellResult struct {
	Cell, Twin, Item string
	Numbers          []measure.Value
	Learners         int
}

// EvaluateGoal reads the evaluation of the goal: a whole run under the engine on the working
// learners, with its invariants and no breach, goalCell with its twin, and the cells of fairness by
// the grade with and without the goal, each of at least a decisive run's learners.
func EvaluateGoal(e GoalEvaluation) (*GoalResult, error) {
	if e.Name == "" || e.Date == "" || e.Digest == "" {
		return nil, fmt.Errorf("%w: an evaluation of the goal needs its name, its date and the SHA-256 of its run", ErrCriterion)
	}
	if err := whole("the run of the goal", e.Run); err != nil {
		return nil, err
	}
	if slices.ContainsFunc(e.Run.Lines, func(l bench.Line) bool { return l.EmptyPreview != nil }) {
		return nil, fmt.Errorf("%w: a goal of the run ended by an empty preview, which ends none now: its report stays the one of its commit", ErrCriterion)
	}
	cells, err := bench.Goal(e.Run)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCriterion, err)
	}
	i := slices.IndexFunc(cells, func(c bench.GoalCell) bool { return c.Cell == goalCell })
	switch {
	case i < 0:
		return nil, fmt.Errorf("%w: the run has no cell %s beside its twin %s", ErrCriterion, goalCell, population.GoalTwin)
	case len(cells[i].Pairs) < decisive:
		return nil, fmt.Errorf("%w: cell %s has %d learners, and the evaluation reads %d", ErrCriterion, goalCell, len(cells[i].Pairs), decisive)
	}
	c := cells[i]
	out := &GoalResult{GoalEvaluation: e}
	out.Cell = GoalCellResult{Cell: c.Cell, Twin: c.Twin, Item: c.Item, Numbers: measure.Read(c.Twin, c.Graph, c.Pairs, measure.GoalPairNumbers()), Learners: len(c.Pairs)}
	ratio := out.Cell.Numbers[0]
	out.Holds[0] = ratio.Read && ratio.High < goalRatioBelow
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
	out.Holds[1] = !slices.ContainsFunc(out.Fair, func(k Check) bool { return !k.Met })
	out.Ends = goalEnds(e.Run)
	out.Holds[2] = e.Exact
	out.All = !slices.Contains(out.Holds[:], false)
	return out, nil
}

// underGoal splits the cells of fairness of a run into those of D-, with no goal, and those of TD-,
// the same learners with the area set, named as their D- twins, so that fair holds the goal's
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
// three conditions with their numbers and intervals, E7 and E8 of each side, the ends of the goal,
// the outcome, and the paragraph for the DPIA.
func (r *GoalResult) Write(w io.Writer) error {
	var b strings.Builder
	yes := func(ok bool) string {
		if ok {
			return "yes"
		}
		return "no"
	}
	c := r.Cell
	side := (len(c.Numbers) - 1) / 2
	fmt.Fprintf(&b, "# The goal for the tutor: %s\n\n", r.Name)
	b.WriteString("## The criterion\n\n")
	fmt.Fprintf(&b, "Written down before the run, in docs/decisions.md of sim. The goal is one area. %s is the learner who grows as G2-half with the levels of the two modules linked as in A-linked, on both maths, with the empty goal; %s is the same learners with the area set before the first choice. The goal ends as api ends it, judged after each attempt: a month after the setting; before that reached, once the area's level is 80 or more on 20 tasks or more; or with nothing left, once the engine has no skill of the area left, now or later. From then on the learner has none. E7, the time to the goal, is the first answers of items with a verdict from the setting until the platform holds every skill the preview of the goal named at the setting mastered at once, at most five, or until the goal would end by its area, reached or nothing left, %d for a learner who gets to neither within the run. The goal holds when all three hold: 1. on %s, E7.ratio — the mean time to the goal with the area set over the mean of the same learners with the empty goal — below %.0f at the high end of its interval; 2. fair under the goal, the cells TD- with the area of olympiad maths set against D-, the same learners with none, each check as the constraint of the judgements holds a candidate against the base; 3. the gate's numbers, with no goal set, the same bits as recorded before the change that is judged, of the engine or of the simulator's end of the goal. The intervals are 95 %%, from %d resamples of the learners' numbers, paired by n. E8, on the modules outside the area, is read when the area leaves one, and decides nothing.\n\n",
		population.GoalTwin, strings.SplitN(goalCell, "/", 2)[0], measure.GoalLength, goalCell, goalRatioBelow, measure.Resamples)
	b.WriteString("## The run\n\n")
	fmt.Fprintf(&b, "- %s, %d learners a cell, SHA-256 %s\n- sim %s\n- the date: %s\n\n", libraries(r.Run.Header), r.Run.Header.Learners, r.Digest, r.Version, r.Date)
	failed := 0
	for _, k := range r.Fair {
		failed += b2i(!k.Met)
	}
	b.WriteString("## The numbers\n\n| Condition | Numbers | Holds |\n|---|---|---|\n")
	fmt.Fprintf(&b, "| 1. E7.ratio of %s against %s, the goal %s, %d learners | %s | %s |\n", c.Cell, c.Twin, c.Item, c.Learners, showInterval(c.Numbers[0]), yes(r.Holds[0]))
	fmt.Fprintf(&b, "| 2. fair under the goal, %d checks | %d failed | %s |\n", len(r.Fair), failed, yes(r.Holds[1]))
	fmt.Fprintf(&b, "| 3. the gate to the bit with no goal set | as the evaluation file records it | %s |\n\n", yes(r.Holds[2]))
	b.WriteString("E7 and E8 of each side, E8 unread when the area leaves no module outside:\n\n| Number | With the goal | With the empty goal |\n|---|---|---|\n")
	for k := 1; k <= side; k++ {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", strings.TrimPrefix(c.Numbers[k].Name, "goal."), showInterval(c.Numbers[k]), showInterval(c.Numbers[k+side]))
	}
	b.WriteString("\nHow the goals ended in each cell that sets one, of its learners: reached, by the area's level; nothing left of the area; a month passed; or still open when the run ended, at 200 answers:\n\n| Cell | Learners | Reached | Nothing left | A month passed | Open |\n|---|---|---|---|---|---|\n")
	var ends []string
	for _, e := range r.Ends {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d |\n", e.Cell, e.Learners, e.Reached, e.NothingLeft, e.Month, e.Open)
		ends = append(ends, fmt.Sprintf("in %s, of %d learners, %d ended as reached, %d with nothing of the area left, %d by the month, and %d were still open when the run ended", e.Cell, e.Learners, e.Reached, e.NothingLeft, e.Month, e.Open))
	}
	b.WriteString("\nThe checks of fair under the goal:\n\n")
	for _, k := range r.Fair {
		fmt.Fprintf(&b, "- %s %s: %s, %s\n", k.Cell, k.Number, yes(k.Met), k.Detail)
	}
	verdict := "holds the criterion: all three conditions hold"
	if !r.All {
		verdict = "does not hold the criterion: not every condition holds"
	}
	outside := "The area left no module outside, so E8 was not read."
	if c.Numbers[4].Read {
		outside = fmt.Sprintf("The modules outside the area kept %s repetitions and probes a learner, against %s with no goal.", showInterval(c.Numbers[4]), showInterval(c.Numbers[4+side]))
	}
	fmt.Fprintf(&b, "\nThe goal %s.\n\n## For spec's DPIA\n\n", verdict)
	fmt.Fprintf(&b, "On %s, sim ran the engine with the goal for the tutor, one area — %s — on virtual learners of both maths, %d a cell, each against the same learners with the empty goal, by a criterion written down before the run. The first stretch toward the goal — until the first skills the tutor names for it, five at most, are mastered, or the goal ends by its area — took, with the area set, %s of the time with none; %s of the learners with the goal and %s with none did not come through it within the run. The goal itself ends as reached only by the level of its whole area. How the goals ended: %s. %s Fairness by the grade under the goal held %d of its %d checks. The goal %s. The numbers are given with their 95 %% intervals.\n",
		r.Date, libraries(r.Run.Header), c.Learners, showInterval(c.Numbers[0]), showInterval(c.Numbers[2]), showInterval(c.Numbers[2+side]),
		strings.Join(ends, "; "), outside, len(r.Fair)-failed, len(r.Fair), verdict)
	_, err := io.WriteString(w, b.String())
	return err
}

// GoalEnds is how the goals of a cell that sets one ended: its learners, those who reached it by the
// area's level, those with nothing of the area left, those whose month passed, and those whose goal
// was still open when the run ended.
type GoalEnds struct {
	Cell                                        string
	Learners, Reached, NothingLeft, Month, Open int
}

// goalEnds counts the ends of the goal in the cells of a run that set it, in the
// order of the file.
func goalEnds(f *bench.File) []GoalEnds {
	var out []GoalEnds
	for _, l := range f.Lines {
		if p, _ := population.Named(l.Population); p.Sets == "" {
			continue
		}
		cell := l.Population + "/" + strings.Join(l.Graph, "+")
		i := slices.IndexFunc(out, func(e GoalEnds) bool { return e.Cell == cell })
		if i < 0 {
			out, i = append(out, GoalEnds{Cell: cell}), len(out)
		}
		e := &out[i]
		e.Learners++
		switch {
		case l.Reached != nil:
			e.Reached++
		case l.NothingLeft != nil:
			e.NothingLeft++
		case l.MonthOver != nil:
			e.Month++
		default:
			e.Open++
		}
	}
	return out
}
