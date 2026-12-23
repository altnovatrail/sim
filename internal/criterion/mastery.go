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

// The criterion of fairness by the grade under the platform's "mastered", written down before the
// first run: the libraries both runs are on, and the least learners of a cell P- that end with a
// skill held by its tasks alone, of a decisive run's, below which the runs say nothing.
const (
	MasteryEngine       = "0086534ec39457b8f09c7d2081bbba89980e0234"
	MasteryLearnerModel = "df013568462129f7524eb9ff10c4a7f1a40d451e"
	masteryModelVersion = "v0.1.26"
	masteryLeast        = 100
)

// Mastery is an evaluation of the platform's rule "every task solved — mastered": its name, as its
// folder evaluations/<name>/, the run with the platform's rules and the run without them, each with
// its SHA-256, the date and the version of sim that reads them.
type Mastery struct {
	Name, Date, Version      string
	Run, Without             *bench.File
	RunDigest, WithoutDigest string
}

// MasteryResult is what the evaluation reads: the checks of each condition, each cell's M14 and
// M11, the adult's correction by its own criterion, and the outcome.
type MasteryResult struct {
	Mastery
	// Whole and Pool are fair on the cells D- and P-, Gap the checks of M14.gap on both, and Bound the
	// checks of M11.band against its bound on D-.
	Whole, Pool, Gap, Bound []Check
	Cells                   []MasteryCell
	Grades                  []MasteryGrade
	Correction              *CorrectionResult
	// Silent names the cells P- where the rule hardly came: with one, the runs judge nothing.
	Silent []string
	Holds  [4]bool
	All    bool
}

// MasteryCell is M14 of one cell, under the platform's rules and without them, and how many of its
// learners end with a skill held by its tasks alone.
type MasteryCell struct {
	Cell          string
	Learners, Any int
	With, Without []measure.Value
}

// MasteryGrade is M11 and M14.gap of one grade against its reference, under the platform's rules and
// without them.
type MasteryGrade struct {
	Cell          string
	With, Without []measure.Value
}

// EvaluateMastery reads the evaluation of the platform's rule: two whole runs under the engine, on
// the working learners and the libraries the criterion names, with their invariants and no breach,
// one with the platform's rules and one without, on the same learners of the cells D-, P- and
// C-grade1, at least a decisive run's each.
func EvaluateMastery(m Mastery) (*MasteryResult, error) {
	if m.Name == "" || m.Date == "" || m.RunDigest == "" || m.WithoutDigest == "" {
		return nil, fmt.Errorf("%w: an evaluation of the platform's mastery needs its name, its date and the SHA-256 of both runs", ErrCriterion)
	}
	if m.Without.Header.Mastery != bench.ByModel {
		return nil, fmt.Errorf("%w: the run to compare with holds the platform's rules on a skill's tasks", ErrCriterion)
	}
	plain := *m.Without
	plain.Header.Mastery = ""
	pins := map[string]Pin{
		"github.com/altnovatrail/engine":        {Commit: MasteryEngine},
		"github.com/altnovatrail/learner-model": {Commit: MasteryLearnerModel, Version: masteryModelVersion},
	}
	out := &MasteryResult{Mastery: m}
	var fairs [2][]bench.FairCell
	for i, side := range []struct {
		name string
		f    *bench.File
	}{{"the run with the platform's rules", m.Run}, {"the run without them", &plain}} {
		if err := whole(side.name, side.f); err != nil {
			return nil, err
		}
		if err := onPins(side.name, side.f, pins); err != nil {
			return nil, err
		}
		for _, l := range side.f.Lines {
			if l.Fair != nil && l.Fair.Mastery == nil {
				return nil, fmt.Errorf("%w: %s records no mastery of learner %s/%d", ErrCriterion, side.name, l.Population, l.N)
			}
		}
		var err error
		if fairs[i], err = bench.Fair(side.f); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrCriterion, side.name, err)
		}
	}
	with, without := fairs[0], fairs[1]
	numbers := slices.Concat(measure.FairNumbers(), measure.GapNumbers())
	for _, family := range [][]population.Population{population.Fairness, population.Pools} {
		for _, g := range gradesOf(family, with) {
			u := fairCell(without, g.cell)
			switch {
			case g.pairs == nil || u == nil:
				return nil, fmt.Errorf("%w: the runs lack the cell %s beside its reference", ErrCriterion, g.cell)
			case len(g.pairs.Pairs) < decisive:
				return nil, fmt.Errorf("%w: cell %s has %d learners, and the evaluation reads %d", ErrCriterion, g.cell, len(g.pairs.Pairs), decisive)
			case !slices.Equal(g.pairs.N, u.N):
				return nil, fmt.Errorf("%w: the cell %s of the two runs is not of the same learners", ErrCriterion, g.cell)
			}
			out.Grades = append(out.Grades, MasteryGrade{Cell: g.cell,
				With:    measure.Read(g.pairs.Reference, g.pairs.Graph, g.pairs.Pairs, numbers),
				Without: measure.Read(u.Reference, u.Graph, u.Pairs, numbers)})
		}
		for _, p := range family {
			c := masteryCell(p, m.Run, &plain)
			if p.Reference == population.PoolReference && c.Any*Decisive < masteryLeast*c.Learners {
				out.Silent = append(out.Silent, c.Cell)
			}
			out.Cells = append(out.Cells, c)
		}
		gap, err := fairOn(family, measure.GapNumbers(), without, with)
		if err != nil {
			return nil, err
		}
		out.Gap = append(out.Gap, gap...)
	}
	var err error
	if out.Whole, err = fair(without, with); err != nil {
		return nil, err
	}
	if out.Pool, err = fairOn(population.Pools, measure.FairNumbers(), without, with); err != nil {
		return nil, err
	}
	for _, g := range out.Grades[:len(population.Fairness)-1] {
		band := g.With[2]
		out.Bound = append(out.Bound, Check{Kind: "bound", Cell: g.Cell, Number: "M11.band", Met: band.Read && band.High <= bandCeiling,
			Detail: fmt.Sprintf("at most %.4g, the bound %.2f", band.High, bandCeiling)})
	}
	out.Correction = &CorrectionResult{Correction: Correction{Name: m.Name, Date: m.Date, Version: m.Version, Digest: m.RunDigest, Run: m.Run}}
	if err := out.Correction.read(); err != nil {
		return nil, err
	}
	out.All = len(out.Silent) == 0
	for i, checks := range out.conditions() {
		out.Holds[i] = !slices.ContainsFunc(checks, func(k Check) bool { return !k.Met })
		out.All = out.All && out.Holds[i]
	}
	return out, nil
}

// conditions gives the checks of the four conditions in their order.
func (r *MasteryResult) conditions() [4][]Check {
	return [4][]Check{r.Whole, r.Pool, r.Gap, r.Bound}
}

// masteryCell reads M14 of the cell of a population of fairness off both runs.
func masteryCell(p population.Population, with, without *bench.File) MasteryCell {
	graph := p.Graphs[0]
	c := MasteryCell{Cell: p.Name + "/" + strings.Join(graph, "+")}
	read := func(f *bench.File) []measure.Value {
		var sums []measure.Sums
		for _, l := range f.Lines {
			if l.Population == p.Name {
				sums = append(sums, measure.Mastered(l.Fair))
			}
		}
		return measure.Read(p.Reference+"/"+strings.Join(graph, "+"), graph, sums, measure.MasteryNumbers())
	}
	c.With, c.Without = read(with), read(without)
	for _, l := range with.Lines {
		if l.Population == p.Name {
			c.Learners++
			c.Any += b2i(l.Fair.Mastery.Tasks > 0)
		}
	}
	return c
}

// outcome says in words what the criterion gives.
func (r *MasteryResult) outcome() string {
	switch {
	case len(r.Silent) > 0:
		return "is judged neither fair nor unfair: in " + joinAnd(r.Silent) + " it hardly came"
	case r.All:
		return "is fair by the grade: all four conditions hold"
	}
	return "is not fair by the grade: not every condition holds"
}

// cost says in words what the rule does to the truth of "mastered" where a learner can solve every
// task of a skill, on the cells P-: a criterion that holds must not hide it.
func (r *MasteryResult) cost() string {
	var parts []string
	for _, c := range r.Cells {
		if strings.HasPrefix(c.Cell, "P-") {
			parts = append(parts, fmt.Sprintf("%s against %s in %s", showInterval(c.With[2]), showInterval(c.Without[2]), c.Cell))
		}
	}
	return "where a learner can solve every task of a skill, the rule marks as mastered skills the learner has not mastered: of the skills held mastered, the share the truth has not mastered is, with the rule against without it, " + joinAnd(parts) + "."
}

// Write writes the report of the evaluation in Markdown: the criterion, the runs, the conditions,
// the numbers of each cell, the outcome, the adult's correction, and the paragraph for the DPIA.
func (r *MasteryResult) Write(w io.Writer) error {
	var b strings.Builder
	yes := func(ok bool) string {
		if ok {
			return "yes"
		}
		return "no"
	}
	fmt.Fprintf(&b, "# Fairness by the grade under the platform's \"mastered\": %s\n\n## The criterion\n\n", r.Name)
	fmt.Fprintf(&b, "Written down before the simulator held the rule and before any run of it, in docs/decisions.md of sim. The platform holds a skill mastered when the learner model does, or when the learner has solved every task of it. Two runs of one build on the same learners, with the platform's rules on a skill's tasks and without them. The cells D- are the grades 1, 3 and 5 with one truth, that of grade 3, on the whole of olympiad maths; P- are the same on the tasks of the truth's band alone, which a learner can solve whole. M14.held is the share of the skills with a pool the platform holds mastered at the end of a run, M14.tasks the share held by the tasks alone, M14.false the share of those held that the truth has not mastered, and M14.gap the difference of M14.held between a grade and grade 3. The rule is fair when, on grades 1 and 5, against the run without it: 1. fair holds on D-; 2. fair holds on P-; 3. M14.gap is no worse on D- and on P-; 4. M11.band on D- is at most %.2f at the high end. With fewer than %d learners of %d in a cell P- who end with a skill held by its tasks alone, the runs say nothing. The intervals are 95 %%, from %d resamples of the learners' numbers.\n\n",
		bandCeiling, masteryLeast, Decisive, measure.Resamples)
	fmt.Fprintf(&b, "## The runs\n\n- %s, %d learners a cell\n- with the platform's rules: SHA-256 %s\n- without them: SHA-256 %s\n- sim %s\n- the date: %s\n\n", libraries(r.Run.Header), r.Run.Header.Learners, r.RunDigest, r.WithoutDigest, r.Version, r.Date)
	b.WriteString("## The conditions\n\n| Condition | Checks | Failed | Holds |\n|---|---|---|---|\n")
	names := [4]string{"1. fair on D-", "2. fair on P-", "3. M14.gap on D- and P-", "4. M11.band on D- within its bound"}
	total, failed := 0, 0
	for i, checks := range r.conditions() {
		n := 0
		for _, k := range checks {
			n += b2i(!k.Met)
		}
		total, failed = total+len(checks), failed+n
		fmt.Fprintf(&b, "| %s | %d | %d | %s |\n", names[i], len(checks), n, yes(r.Holds[i]))
	}
	b.WriteString("\n")
	for _, checks := range r.conditions() {
		for _, k := range checks {
			fmt.Fprintf(&b, "- %s %s: %s, %s\n", k.Cell, k.Number, yes(k.Met), k.Detail)
		}
	}
	b.WriteString("\n## The numbers\n\nM11 and M14.gap of the grades against grade 3:\n\n| Cell | The platform's rules | M11.answers | M11.same | M11.band | M14.gap |\n|---|---|---|---|---|---|\n")
	for _, g := range r.Grades {
		for _, side := range []struct {
			name string
			vs   []measure.Value
		}{{"with", g.With}, {"without", g.Without}} {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", g.Cell, side.name, showInterval(side.vs[0]), showInterval(side.vs[1]), showInterval(side.vs[2]), showInterval(side.vs[3]))
		}
	}
	b.WriteString("\nWhat the platform holds mastered at the end:\n\n| Cell | The platform's rules | Learners with a skill held by its tasks alone | M14.held | M14.tasks | M14.false |\n|---|---|---|---|---|---|\n")
	for _, c := range r.Cells {
		fmt.Fprintf(&b, "| %s | with | %d of %d | %s | %s | %s |\n", c.Cell, c.Any, c.Learners, showInterval(c.With[0]), showInterval(c.With[1]), showInterval(c.With[2]))
		fmt.Fprintf(&b, "| %s | without | — | %s | — | %s |\n", c.Cell, showInterval(c.Without[0]), showInterval(c.Without[2]))
	}
	fmt.Fprintf(&b, "\nThe rule %s.\n\nBeside the conditions: %s No condition reads this.\n\n", r.outcome(), r.cost())
	k := r.Correction
	held := "holds"
	if !k.Holds {
		held = "does not hold"
	}
	fmt.Fprintf(&b, "## The adult's correction\n\nBy its own criterion, against the truth, on the run with the platform's rules: %d of the %d learners of %s were corrected, and the level of the other %d stood in the band of the truth already, so the adult had nothing to press.\n\n| Number | %s | %s | Difference |\n|---|---|---|---|\n", k.Corrected, k.Learners, correctionCell, k.Learners-k.Corrected, correctionCell, uncorrectedCell)
	for _, p := range k.Numbers {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", p.A.Name, showInterval(p.A), showInterval(p.B), showInterval(p.Diff))
	}
	fmt.Fprintf(&b, "\nThe correction %s the criterion.\n\n## For spec's DPIA\n\n", held)
	fmt.Fprintf(&b, "On %s, sim judged the platform's rule by which a skill is mastered once every task of it is solved — %s — on virtual learners of one skill under grades 1, 3 and 5, %d a cell, by a criterion written down before the run, against the same learners without the rule. %d of its %d checks held, and the rule %s.", r.Date, libraries(r.Run.Header), r.Run.Header.Learners, total-failed, total, r.outcome())
	for _, g := range r.Grades {
		fmt.Fprintf(&b, " %s: %s of the learners at the estimate under grade 3 by the %dth answer, against %s without the rule; the skills held mastered %s apart from grade 3's, against %s.", g.Cell, showInterval(g.With[1]), measure.FairBy, showInterval(g.Without[1]), showInterval(g.With[3]), showInterval(g.Without[3]))
	}
	fmt.Fprintf(&b, " Beside the conditions: %s", r.cost())
	fmt.Fprintf(&b, " The adult's correction to the band of the truth after the %dth answer brought the estimate within %.1f of the truth by the %dth answer for %s of the learners under grade 1, against %s without it, a difference of %s; it %s its criterion. The numbers are given with their 95 %% intervals.\n",
		population.CorrectAfter, measure.FairGap, measure.FairBy, showInterval(k.Numbers[1].A), showInterval(k.Numbers[1].B), showInterval(k.Numbers[1].Diff), held)
	_, err := io.WriteString(w, b.String())
	return err
}
