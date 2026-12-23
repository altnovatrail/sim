package criterion

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/altnovatrail/sim/internal/bench"
	"github.com/altnovatrail/sim/internal/measure"
	"github.com/altnovatrail/sim/internal/population"
	"github.com/altnovatrail/sim/internal/run"
	"github.com/altnovatrail/sim/internal/seed"
)

// masteryRun gives a run of the platform's mastery, with its rules or without them: the cells D-, P-
// and C-grade1 on the libraries the criterion names, each learner at the reference's estimate from
// the answer from(cell, n), and of its ten skills held(cell, n) held mastered, tasks(cell, n) of them
// by their tasks alone.
func masteryRun(without bool, from, held, tasks func(string, int) int) *bench.File {
	f := &bench.File{Header: bench.Header{Set: seed.Working, Rule: "engine", Invariants: true, Learners: learners, Libraries: map[string]string{
		"github.com/altnovatrail/engine":        "v0.1.29-0.20261222225406-" + MasteryEngine[:12],
		"github.com/altnovatrail/learner-model": masteryModelVersion,
	}}}
	if without {
		f.Header.Mastery = bench.ByModel
	}
	for _, p := range slices.Concat(population.Fairness, population.Pools, population.Rules) {
		for n := range learners {
			tr := &measure.Trace{Bands: even(p.Name, n), Mastery: &run.Mastery{Skills: 10, Held: held(p.Name, n), Tasks: tasks(p.Name, n)}}
			if p.Name == "C-grade1" && n%2 == 0 {
				tr.Corrected = population.CorrectAfter
			}
			for k := range measure.FairLength {
				x := 0.0
				if p.Name != p.Reference && k < from(p.Name, n) {
					x = 2.5
				}
				tr.Levels, tr.Truth = append(tr.Levels, x), append(tr.Truth, 0)
			}
			f.Lines = append(f.Lines, bench.Line{Population: p.Name, Graph: olympiad, N: n, Sums: measure.Sums{"learners": 1}, Fair: tr})
		}
	}
	return f
}

func evaluateMastery(t *testing.T, f, without *bench.File) (*MasteryResult, error) {
	t.Helper()
	prior := decisive
	decisive = learners
	t.Cleanup(func() { decisive = prior })
	return EvaluateMastery(Mastery{Name: "mastery-1", Date: "2026-12-22", Version: "v0.1.60", Run: f, Without: without, RunDigest: "abc", WithoutDigest: "def"})
}

func always(k int) func(string, int) int { return func(string, int) int { return k } }

// late1 has grade 1 without the correction at the estimate too late, in both runs alike, and the
// other cells from the first answer.
func late1(cell string, n int) int {
	if cell == "D-grade1" {
		return 60 + n%2
	}
	return 0
}

// The rule is fair when it leaves the grades no further apart than they are without it, however
// many more skills it holds mastered; each condition fails on its own, and a run in which the rule
// hardly came judges nothing.
func TestEvaluateMastery(t *testing.T) {
	without := masteryRun(true, late1, always(4), always(0))
	in := func(cell string, k int) func(string, int) int {
		return func(c string, n int) int {
			if c == cell {
				return k
			}
			return late1(c, n)
		}
	}
	bands := func(f *bench.File) *bench.File {
		for i := range f.Lines {
			if f.Lines[i].Population == "D-grade1" {
				f.Lines[i].Fair.Bands = []int{3, 2, 1}
			}
		}
		return f
	}
	apart := func(c string, _ int) int {
		if c == "P-grade5" {
			return 9
		}
		return 6
	}
	rare := func(c string, n int) int { return b2i(c != "P-grade1" || n < learners/20-1) }
	for name, k := range map[string]struct {
		run    *bench.File
		holds  [4]bool
		silent []string
		says   string
	}{
		"fair":              {masteryRun(false, late1, always(6), always(2)), [4]bool{true, true, true, true}, nil, "is fair by the grade: all four conditions hold"},
		"late on D-":        {masteryRun(false, in("D-grade5", 100), always(6), always(2)), [4]bool{false, true, true, true}, nil, "is not fair by the grade"},
		"late on P-":        {masteryRun(false, in("P-grade1", 100), always(6), always(2)), [4]bool{true, false, true, true}, nil, "is not fair by the grade"},
		"the mastery apart": {masteryRun(false, late1, apart, always(2)), [4]bool{true, true, false, true}, nil, "is not fair by the grade"},
		"the bands apart":   {bands(masteryRun(false, late1, always(6), always(2))), [4]bool{false, true, true, false}, nil, "is not fair by the grade"},
		"hardly came":       {masteryRun(false, late1, always(6), rare), [4]bool{true, true, true, true}, []string{"P-grade1/" + olympiad[0]}, "is judged neither fair nor unfair: in P-grade1/" + olympiad[0]},
	} {
		r, err := evaluateMastery(t, k.run, without)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if r.Holds != k.holds || !slices.Equal(r.Silent, k.silent) || r.All != (name == "fair") {
			t.Errorf("%s: holds %v, all %v, silent in %v", name, r.Holds, r.All, r.Silent)
		}
		var b bytes.Buffer
		if err := r.Write(&b); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"mastered\": mastery-1", "in docs/decisions.md of sim", "SHA-256 abc", "SHA-256 def", "The rule " + k.says, "The correction holds the criterion.", "## For spec's DPIA", "Beside the conditions: where a learner can solve every task of a skill, the rule marks as mastered skills the learner has not mastered"} {
			if !strings.Contains(b.String(), want) {
				t.Errorf("%s: the report does not say %q:\n%s", name, want, b.String())
			}
		}
	}
	r, err := evaluateMastery(t, masteryRun(false, always(0), always(6), always(2)), without)
	if err != nil {
		t.Fatal(err)
	}
	if c := r.Cells[0]; c.Any != learners || c.Learners != learners || c.With[0].Value != 0.6 || c.With[1].Value != 0.2 || c.Without[0].Value != 0.4 {
		t.Errorf("the numbers of %s: %+v", c.Cell, c)
	}
	if r.Correction.Holds || r.Correction.Corrected != learners/2 {
		t.Errorf("a correction no faster than grade 1 holds %v, %d corrected", r.Correction.Holds, r.Correction.Corrected)
	}
	var b bytes.Buffer
	if err := r.Write(&b); err != nil || !strings.Contains(b.String(), "The correction does not hold the criterion.") {
		t.Errorf("the report of a correction that does not hold: %v\n%s", err, b.String())
	}
}

// The evaluation refuses runs that are not the two the criterion names: with and without the rules,
// whole, on its libraries, with the mastery recorded, and with the same learners in every cell.
func TestEvaluateMasteryRefuses(t *testing.T) {
	without := func(f *bench.File, cell string) {
		f.Lines = slices.DeleteFunc(f.Lines, func(l bench.Line) bool { return l.Population == cell })
	}
	for name, change := range map[string]func(f, model *bench.File){
		"both with the rules":   func(_, m *bench.File) { m.Header.Mastery = "" },
		"both without them":     func(f, _ *bench.File) { f.Header.Mastery = bench.ByModel },
		"another engine":        func(f, _ *bench.File) { f.Header.Libraries["github.com/altnovatrail/engine"] = "v0.1.28" },
		"another learner-model": func(_, m *bench.File) { m.Header.Libraries["github.com/altnovatrail/learner-model"] = "v0.1.24" },
		"no mastery":            func(_, m *bench.File) { m.Lines[0].Fair.Mastery = nil },
		"no pool cell":          func(f, _ *bench.File) { without(f, "P-grade1") },
		"no pool cell without":  func(_, m *bench.File) { without(m, "P-grade5") },
		"no correction":         func(f, _ *bench.File) { without(f, "C-grade1") },
		"short of learners": func(f, m *bench.File) {
			last := func(l bench.Line) bool { return l.N == learners-1 }
			f.Lines, m.Lines = slices.DeleteFunc(f.Lines, last), slices.DeleteFunc(m.Lines, last)
		},
		"other learners": func(_, m *bench.File) {
			for i := range m.Lines {
				m.Lines[i].N += 1000
			}
		},
		"a breach":                 func(f, _ *bench.File) { f.Lines[0].Breaches = []string{"I4"} },
		"a reference with no pair": func(f, _ *bench.File) { f.Lines[learners].N += 1000 },
	} {
		f, m := masteryRun(false, soon, always(6), always(2)), masteryRun(true, soon, always(4), always(0))
		change(f, m)
		if _, err := evaluateMastery(t, f, m); !errors.Is(err, ErrCriterion) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := EvaluateMastery(Mastery{}); !errors.Is(err, ErrCriterion) {
		t.Errorf("no name: %v", err)
	}
}
