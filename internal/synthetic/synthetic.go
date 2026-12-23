// Package synthetic builds the bench's own synthetic packages: canonical views in the shape of the
// modules of the first slice, for the code and the tests of the bench and not to judge candidates
// by. A sheet with a choice, numbers and a predicate over three bands of grades 1–6, one of whose
// skills rests on an anchor skill; a module of short items of one band of grade 3, in pages of up to
// ten, one of whose skills teaches that anchor. The published packages have neither a skill that rests
// on another module's anchor nor a cell of predicate, so the populations A- and S-predicate run
// here only. No learner's data is in them: every word is the bench's own.
package synthetic

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/altnovatrail/sim/internal/pack"
	"github.com/altnovatrail/spec/types/formatv0"
)

// The synthetic modules, by full ID, and the anchor skill the short items teach and the sheet
// rests on.
const (
	Sheet      = "synthetic/sheet"
	ShortItems = "synthetic/short-items"
	// Anchor is an anchor skill of the shared taxonomy: the format names no other
	// (formatv0.SharedTaxonomy), and the published school maths for grade 3 teaches it too, which
	// matters not, since the synthetic modules never meet the published ones.
	Anchor = string(formatv0.SharedTaxonomyCoreMultiplicationTable)
)

func text(s string) *formatv0.Text { t := formatv0.Text(s); return &t }

func ptr[T any](v T) *T { return &v }

func manifest(id string, subject formatv0.Subject, ages []formatv0.AgeCategory, grades []formatv0.Grade, bands []formatv0.Band) formatv0.Manifest {
	for k := range bands {
		bands[k].Title = formatv0.Text("Band " + string(bands[k].ID))
	}
	return formatv0.Manifest{
		ModuleFormatVersion: pack.Format, ID: formatv0.ModuleID(id), Version: "0.0.1", Title: formatv0.Text("Synthetic " + id),
		Subject: subject, Audience: formatv0.Audience{AgeCategories: ages, Grades: grades}, Bands: bands,
		Languages: formatv0.Languages{Explanation: "en"}, Authors: []formatv0.Author{{Name: "The sim bench"}}, License: "Apache-2.0",
	}
}

func skill(title string, a formatv0.SkillAssessability, prerequisites ...string) formatv0.Skill {
	return formatv0.Skill{Title: formatv0.Text(title), Assessability: a, Prerequisites: prerequisites}
}

func statement(s string) []formatv0.StatementPart { return []formatv0.StatementPart{{Text: text(s)}} }

// explanation gives the explanation of a lesson: one paragraph.
func explanation(s string) []formatv0.ExplanationPart {
	return []formatv0.ExplanationPart{{Text: text(s)}}
}

// slotOf gives a slot of a sheet: a choice of n options by its options, a number and a time by
// their keys, a predicate by its predicate on the value.
func slotOf(kind formatv0.CheckKind, options int) formatv0.AnswerSlot {
	s := formatv0.AnswerSlot{Binding: formatv0.AnswerSlotBindingAnywhere, Check: formatv0.Check{Kind: kind}}
	switch kind {
	case formatv0.CheckKindChoice:
		s.Binding = formatv0.AnswerSlotBindingChoice
		for k := range options {
			s.Options = append(s.Options, formatv0.Text(fmt.Sprintf("option %d", k+1)))
		}
		s.Check.Key = ptr(string(s.Options[0]))
	case formatv0.CheckKindPredicate:
		s.Check.Predicate = ptr("value % 2 == 1 and 10 < value and value < 30")
	case formatv0.CheckKindTime:
		s.Check.Key = ptr("7:30")
	default:
		s.Check.Key = ptr("15")
	}
	return s
}

// SheetView gives the canonical view of the synthetic sheet: four skills with a verdict over three
// bands of grades 1–6 — one answered by a choice of four options, one by a number, one by a
// predicate, and one by a time that rests on the anchor skill and on the first —, a task of
// each skill at difficulties 1, 3 and 5 on each band, with a leading question at difficulty 5, and
// a lesson of each skill on the middle band. The skill answered by a predicate names the area
// logic, the others take the subject's fallback, and a reading list of two books stands beside
// them: the bench reads the areas for the goal for the tutor and not the list, which the view holds
// so that a test runs a package with one.
func SheetView() *formatv0.CanonicalView {
	bands := []formatv0.Band{
		{ID: "grades-1-2", Grades: []formatv0.Grade{1, 2}},
		{ID: "grades-3-4", Grades: []formatv0.Grade{3, 4}},
		{ID: "grades-5-6", Grades: []formatv0.Grade{5, 6}},
	}
	cv := &formatv0.CanonicalView{
		Manifest: manifest(Sheet, formatv0.SubjectMathematics, []formatv0.AgeCategory{"under_13", "adult"}, []formatv0.Grade{1, 2, 3, 4, 5, 6}, bands),
		SkillGraph: &formatv0.SkillGraph{Skills: map[formatv0.SkillID]formatv0.Skill{
			"choosing":  skill("Choosing", formatv0.SkillAssessabilityVerdict),
			"counting":  skill("Counting", formatv0.SkillAssessabilityVerdict),
			"proving":   {Title: "Proving", Assessability: formatv0.SkillAssessabilityVerdict, Area: ptr(formatv0.AreaLogic)},
			"on-anchor": skill("On the anchor", formatv0.SkillAssessabilityVerdict, "choosing", Anchor),
		}},
		SkillTiers: formatv0.SkillTiers{"choosing": 1, "counting": 1, "proving": 1, "on-anchor": 2},
		SkillAreas: formatv0.SkillAreas{"choosing": formatv0.AreaNumbers, "counting": formatv0.AreaNumbers, "proving": formatv0.AreaLogic, "on-anchor": formatv0.AreaNumbers},
		ReadingList: &formatv0.ReadingList{Books: []formatv0.Book{
			{Title: "A Synthetic Book of Counting", Author: "The sim bench", Helps: "Counting on, one by one.", Skills: []formatv0.SkillID{"counting"}},
			{Title: "A Synthetic Book of Proofs", Author: "The sim bench", Helps: "Reasons, step by step.", Areas: []formatv0.Area{formatv0.AreaLogic}},
		}},
		Tasks:   map[formatv0.TaskID]formatv0.Task{},
		Lessons: map[formatv0.LessonID]formatv0.Lesson{},
	}
	cv.Manifest.Dependencies = []formatv0.SharedTaxonomy{formatv0.SharedTaxonomy(Anchor)}
	slots := map[formatv0.SkillID]formatv0.AnswerSlot{
		"choosing":  slotOf(formatv0.CheckKindChoice, 4),
		"counting":  slotOf(formatv0.CheckKindNumber, 0),
		"proving":   slotOf(formatv0.CheckKindPredicate, 0),
		"on-anchor": slotOf(formatv0.CheckKindTime, 0),
	}
	for _, skill := range []formatv0.SkillID{"choosing", "counting", "proving", "on-anchor"} {
		for _, band := range bands {
			for _, d := range []int64{1, 3, 5} {
				id := formatv0.TaskID(fmt.Sprintf("%s-%s-d%d", skill, band.ID, d))
				task := formatv0.Task{
					ID: id, Canvas: formatv0.Canvas{Kind: formatv0.CanvasKindHandwritingSheet}, Band: band.ID, Difficulty: d,
					Statement: statement("A synthetic task."), Solution: statement("A synthetic solution."),
					Skills: formatv0.Skills{Primary: []formatv0.SkillID{skill}},
					Items:  []formatv0.Item{{AnswerSlots: []formatv0.AnswerSlot{slots[skill]}}},
				}
				if d == 5 {
					task.LeadingQuestion = text("What does the task ask for?")
				}
				cv.Tasks[id] = task
			}
		}
		lesson := formatv0.LessonID(string(skill) + "-grades-3-4")
		cv.Lessons[lesson] = formatv0.Lesson{ID: lesson, Title: "A lesson", Skills: []formatv0.SkillID{skill}, Segments: []formatv0.Segment{
			{Explanation: explanation("An explanation.")},
			{Task: ptr(formatv0.TaskID(fmt.Sprintf("%s-grades-3-4-d1", skill)))},
			{Task: ptr(formatv0.TaskID(fmt.Sprintf("%s-grades-3-4-d3", skill)))},
		}}
	}
	return cv
}

// ShortItemsView gives the canonical view of the synthetic module of short items: one band of
// grade 3, three skills with a verdict in a chain — the first teaches the anchor skill —, pages of
// six, eight and ten items, numbers and choices of three options, at difficulties 1, 3 and 5 and
// another page at 3, and a lesson of each skill. Every page has the items from which the bench
// gives an item half the time (learner.ShortItemsFrom).
func ShortItemsView() *formatv0.CanonicalView {
	cv := &formatv0.CanonicalView{
		Manifest: manifest(ShortItems, formatv0.SubjectMathematics, []formatv0.AgeCategory{"under_13"}, []formatv0.Grade{3}, []formatv0.Band{{ID: "grade-3", Grades: []formatv0.Grade{3}}}),
		SkillGraph: &formatv0.SkillGraph{Skills: map[formatv0.SkillID]formatv0.Skill{
			"tables":    {Title: "Tables", Assessability: formatv0.SkillAssessabilityVerdict, Teaches: []formatv0.SharedTaxonomy{formatv0.SharedTaxonomy(Anchor)}},
			"remainder": skill("Remainder", formatv0.SkillAssessabilityVerdict, "tables"),
			"compare":   skill("Compare", formatv0.SkillAssessabilityVerdict, "remainder"),
		}},
		SkillTiers: formatv0.SkillTiers{"tables": 1, "remainder": 2, "compare": 3},
		SkillAreas: formatv0.SkillAreas{"tables": formatv0.AreaNumbers, "remainder": formatv0.AreaNumbers, "compare": formatv0.AreaNumbers},
		Tasks:      map[formatv0.TaskID]formatv0.Task{},
		Lessons:    map[formatv0.LessonID]formatv0.Lesson{},
	}
	for _, skill := range []formatv0.SkillID{"tables", "remainder", "compare"} {
		for k, page := range []struct {
			d     int64
			items int
		}{{1, 6}, {3, 8}, {5, 10}, {3, 7}} {
			id := formatv0.TaskID(fmt.Sprintf("%s-page-%d", skill, k+1))
			var items []formatv0.Item
			for item := range page.items {
				// On a sheet of several items a written answer has a zone of its own: a row each, ten a sheet.
				answer := slotOf(formatv0.CheckKindNumber, 0)
				answer.Binding = formatv0.AnswerSlotBindingZone
				answer.Zone = &formatv0.SheetRectangle{Left: 500, Top: int64(item) * 140, Width: 500, Height: 140}
				if item%3 == 2 {
					answer = slotOf(formatv0.CheckKindChoice, 3)
				}
				items = append(items, formatv0.Item{Text: text("7 × 8"), AnswerSlots: []formatv0.AnswerSlot{answer}})
			}
			cv.Tasks[id] = formatv0.Task{
				ID: id, Canvas: formatv0.Canvas{Kind: formatv0.CanvasKindHandwritingSheet}, Band: "grade-3", Difficulty: page.d,
				Statement: statement("Answer every item."), Solution: statement("A synthetic solution."),
				Skills: formatv0.Skills{Primary: []formatv0.SkillID{skill}}, Items: items,
			}
		}
		lesson := formatv0.LessonID(string(skill) + "-lesson")
		cv.Lessons[lesson] = formatv0.Lesson{ID: lesson, Title: "A lesson", Skills: []formatv0.SkillID{skill}, Segments: []formatv0.Segment{
			{Explanation: explanation("An explanation.")},
			{Task: ptr(formatv0.TaskID(string(skill) + "-page-1"))},
		}}
	}
	return cv
}

// views are the synthetic canonical views, by module.
var views = map[string]func() *formatv0.CanonicalView{Sheet: SheetView, ShortItems: ShortItemsView}

// read translates the synthetic views once: they are fixed, and so is what they give.
var read = sync.OnceValues(func() (map[string]*pack.Module, error) {
	out := map[string]*pack.Module{}
	for _, id := range slices.Sorted(maps.Keys(views)) {
		m, err := pack.Translate(views[id]())
		if err != nil {
			return nil, fmt.Errorf("synthetic: %s: %w", id, err)
		}
		out[id] = m
	}
	return out, nil
})

// IsSynthetic tells whether a module is a synthetic one: the criterion and the gate refuse it, since
// they judge on published packages alone.
func IsSynthetic(module string) bool {
	return strings.HasPrefix(module, "synthetic/")
}

// Modules gives the synthetic modules, by full ID, translated as the published ones are. They are
// shared, and read only.
func Modules() (map[string]*pack.Module, error) {
	return read()
}
