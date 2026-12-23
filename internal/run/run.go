// Package run runs a virtual learner through learner-model and engine, as the platform runs a
// learner through them: at each time its calendar gives, the bench builds the engine's input as
// api would — the model's reading, the pool and the lessons the learner's age category suits, the
// runs of lessons, the last closed attempt and the summary of what was handed out —, takes the engine's choice, has the learner answer by its truth, and gives the
// model the evidence. Within a lesson whose skills all have a verdict it calls the engine at the end
// of each task link, as api will, and plays its answer: further through the lesson, or a task of
// consolidation. It records each step, for the invariants and the measures.
package run

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/altnovatrail/engine"
	learnermodel "github.com/altnovatrail/learner-model"
	"github.com/altnovatrail/sim/internal/learner"
	"github.com/altnovatrail/sim/internal/pack"
)

// Limit is when a learner's run ends: after Answers first answers of items with a verdict, when
// Answers is above 0, and after Days days of the calendar.
type Limit struct {
	Answers int
	Days    int
}

// Maths is the run of a learner in mathematics: as many answers of items with a verdict as a run
// of standalone, within a year of the calendar, so that a rule that gives nothing for good still
// ends.
var Maths = Limit{Answers: 200, Days: 365}

// Forgetting is the run of the populations of forgetting, by days of the calendar alone.
var Forgetting = Limit{Days: 180}

// Step is one choice of the run and what came of it. Evidence, Instances and Results stand beside
// Attempts, one for each. A lesson with a task of consolidation is several steps, in the order of
// time: the lesson up to the consolidation, the consolidation — a choice of a task —, and the
// lesson after it, Resumed.
type Step struct {
	Input    engine.Input // the input as the engine got it; the choice is the same on it again
	Choice   engine.Choice
	Attempts []learner.Attempt // the attempts the choice gave: one for a task, a lesson's tasks
	// Evidence is the evidence the model got of each attempt, as Append gave it back.
	Evidence []*learnermodel.Evidence
	// Instances is the number of the instance of each attempt's template, chosen by the attempt's
	// seed as the platform chooses it; -1 for a task that is no template.
	Instances []int
	// Results are the results of each attempt on its primary skills, as the engine reads them in the
	// last closed attempt (Last.Results).
	Results [][]engine.SkillResult
	// Obs is what the measures read of each attempt: the model and the truth before and after it.
	Obs  []*Obs
	Pass *learner.Pass // the pass of a lesson, on the step that ends it, with all its attempts
	// Pool is what the truth says of the pool at the choice, before the engine chose; nil on a step
	// Resumed.
	Pool *Pool
	// Further are the calls of the engine at the end of the step's task links answered with the
	// lesson of the same run: further through the lesson, no new choice.
	Further []Call
	// Correction is the adult's correction of the module level right after one of the step's
	// attempts, as Append gave it back; nil on every other step (C-).
	Correction *learnermodel.Evidence
	// Resumed tells that the step is a lesson going on after a task of consolidation: its choice is
	// the engine's answer after the consolidation, the lesson of the same run, and no new choice.
	Resumed bool
}

// Call is a call of the engine within a lesson: the input it got and its answer.
type Call struct {
	Input  engine.Input
	Choice engine.Choice
}

// Record is a learner's run.
type Record struct {
	Unit    string
	Learner *learner.Learner
	Steps   []Step
	State   learnermodel.State // the model's state at the end
	Answers int                // first answers of items with a verdict
	Days    int                // the day of the calendar of the last choice, from 1
	// Guard counts the pieces of evidence after which the count of the guard of their module,
	// FailuresInARow of the model's state, stood at guardFailures, having stood one below it: where
	// learner-model lowers the level by a band.
	Guard int
	// Corrected is the first answers before the adult corrected the module level, 0 when no adult
	// did, as when the level stood in the truth's band already (C-).
	Corrected int
	// Goal are the areas of the goal for the tutor the run watches, in their order (Aim).
	Goal []Reach
	// Reached, NothingLeft and MonthOver are the first answers by the moment the goal for the tutor
	// the run set ended: reached by the level of its area, with nothing of the area left to do, or
	// since a month had passed; -1 for an end that did not come, and all three with no goal set.
	Reached, NothingLeft, MonthOver int
	// Mastery is what the platform holds mastered at the end, once All has run the learner there.
	Mastery *Mastery
}

// Reach is an area of the goal for the tutor a run watches: the area; the skills by full ID whose
// mastery reaches it, those the preview of the goal named when it was set, the five the tutor is
// shown; and the first answers of items with a verdict by the end of the attempt after which the
// platform held every one of them mastered at once, or a goal on the area would end by the area,
// reached or with nothing left, -1 while neither came.
type Reach struct {
	Area    string
	Skills  []string
	Answers int
}

// Run is a learner's run in progress: the model's state and what api keeps of the learner.
type Run struct {
	l        *learner.Learner
	cal      *learner.Calendar
	modules  []*pack.Module  // the modules of the engine: the learner's, by ID
	suited   []engine.Module // their graphs, and the pool and the lessons the age category suits
	graphs   learnermodel.Graphs
	grade    learnermodel.Grade
	limit    Limit
	rule     Rule
	ended    bool     // the calendar went past the limit's last day
	verdicts []string // the skills with a verdict of the modules, by full ID, for the ceiling
	// choose is the engine's rule: engine.Choose, or a test's.
	choose func(engine.Input) (engine.Choice, error)
	// goal is the area of the goal for the tutor every input gives the engine once the run has set
	// it, until it ends, a month later, until, or by its area before; watches are the areas whose
	// reach the run records; aimed tells that the run has set them; answered counts the tasks answered
	// in each area of each module.
	goal    string
	until   int64
	watches []string
	aimed   bool

	answered map[ability]int64

	state     learnermodel.State
	runs      []engine.Run
	runStarts []int64 // when each run began, for a run left open
	last      engine.Last
	hasLast   bool
	corrected bool // the adult has corrected the module level (C-)
	issued    map[string]engine.SkillIssue
	choices   map[string]int64

	// banks are the pools of the skills with a verdict, by full ID, counted by the learner's attempts,
	// and tried the tasks of those pools; modelOnly leaves the platform's rules on them out (ByModel).
	banks     map[string]*bank
	tried     map[string]tried
	modelOnly bool

	rec Record
}

// ErrRun is a run that cannot go on: an input the engine or the model refuses, or a choice the
// bench cannot follow.
var ErrRun = errors.New("run: the run cannot go on")

// New starts the run of a learner in the given modules, the same the learner was drawn in. Every
// limit has its days, so that every run ends.
func New(l *learner.Learner, modules []*pack.Module, limit Limit) (*Run, error) {
	if len(modules) == 0 {
		return nil, fmt.Errorf("%w: no module", ErrRun)
	}
	if limit.Days <= 0 {
		return nil, fmt.Errorf("%w: a limit with no days, %+v, may never end", ErrRun, limit)
	}
	r := &Run{
		l: l, cal: l.NewCalendar(), graphs: learnermodel.Graphs{}, limit: limit, choose: engine.Choose,
		issued: map[string]engine.SkillIssue{}, choices: map[string]int64{},
		banks: map[string]*bank{}, tried: map[string]tried{}, answered: map[ability]int64{},
		rec: Record{Unit: l.Unit, Learner: l, Reached: -1, NothingLeft: -1, MonthOver: -1},
	}
	r.modules = slices.SortedFunc(slices.Values(modules), func(x, y *pack.Module) int { return strings.Compare(x.ID, y.ID) })
	for _, m := range r.modules {
		pool, lessons := m.ForAge(l.Age)
		if l.OnTrueBand() {
			lm, err := l.Module(m.ID)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrRun, err)
			}
			pool, lessons = onBand(pool, lessons, lm.TrueBand)
		}
		r.deposit(m, pool)
		r.suited = append(r.suited, engine.Module{Graph: m.Graph, Pool: pool, Lessons: lessons, Areas: m.Areas})
		lm, err := l.Module(m.ID)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrRun, err)
		}
		if lm.Grade.Known {
			r.grade = lm.Grade
		}
		r.graphs[m.ID] = learnermodel.ModuleGraph{Graph: m.Graph, Current: true}
		for _, s := range m.Graph.Skills {
			if s.Assessability == learnermodel.AssessabilityVerdict {
				r.verdicts = append(r.verdicts, s.ID)
			}
		}
	}
	return r, nil
}

// Use sets the rule that chooses in the run; a new run chooses by the engine.
func (r *Run) Use(rule Rule) *Run {
	r.rule = rule
	return r
}

// ByModel has the run hold mastered what the model does and nothing more, and tell the engine of no
// skill's tasks passed: the platform without its rules on a skill's tasks, to judge them against.
func (r *Run) ByModel() *Run {
	r.modelOnly = true
	return r
}

// onBand gives of a pool and lessons the tasks of a band, and the lessons whose every task is one.
func onBand(pool []engine.Candidate, lessons []engine.Lesson, place int32) ([]engine.Candidate, []engine.Lesson) {
	off := func(t learnermodel.Task) bool { return t.Band.Place != place }
	return slices.DeleteFunc(pool, func(c engine.Candidate) bool { return off(c.Task) }),
		slices.DeleteFunc(lessons, func(l engine.Lesson) bool { return slices.ContainsFunc(l.Tasks, off) })
}

// Aim has the run set the goal for the tutor before the learner's first choice, at its time, as an
// adult sets it — every input from then on gives the engine the area goal, empty for none, until
// the goal ends, a month later or by its area before —, and record the reach of each area of
// watches from then: the one it sets, or, on the same learners with no goal, the areas whose time
// to the goal is read against them. A new run sets no goal and watches nothing.
func (r *Run) Aim(goal string, watches []string) *Run {
	r.goal, r.watches = goal, slices.Clone(watches)
	return r
}

// All runs the learner to the end of its limit and gives the record; on an error, the record up
// to the step that failed.
func (r *Run) All() (*Record, error) {
	for !r.Done() {
		if err := r.Step(); err != nil {
			return &r.rec, err
		}
	}
	var err error
	r.rec.Mastery, err = r.mastery()
	return &r.rec, err
}

// Record gives the record so far: the steps taken and the model's state after them.
func (r *Run) Record() *Record {
	return &r.rec
}

// Done tells whether the run has reached its limit.
func (r *Run) Done() bool {
	return r.ended || r.limit.Answers > 0 && r.rec.Answers >= r.limit.Answers
}

// abandonAfter is how long a run of a lesson left open stays open: then it ends "abandoned"
// (L-abandon).
const abandonAfter = 30 * 86400

// Step takes one choice at the time the calendar gives, and follows it. A time past the limit's
// last day ends the run instead. Before the choice, a run left open for 30 days ends abandoned.
func (r *Run) Step() error {
	if r.Done() {
		return nil
	}
	at := r.cal.Next()
	day := r.cal.Day() + 1
	if day > r.limit.Days {
		r.ended = true
		return nil
	}
	r.rec.Days = day
	if !r.aimed {
		if err := r.aim(at); err != nil {
			return err
		}
	}
	for i := range r.runs {
		if r.runs[i].End == engine.RunOpen && at >= r.runStarts[i]+abandonAfter {
			r.runs[i].End, r.runs[i].EndedAt = engine.RunAbandoned, r.runStarts[i]+abandonAfter
		}
	}
	r.expire(at)
	in, err := r.input(at)
	if err != nil {
		return err
	}
	pool, err := r.pool(at)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRun, err)
	}
	choose := r.choose
	if r.rule == Ceiling {
		choose = func(in engine.Input) (engine.Choice, error) { return r.ceiling(in, pool) }
	}
	choice, err := choose(in)
	if err != nil {
		return fmt.Errorf("%w: the engine refuses the input at %d: %w", ErrRun, at, err)
	}
	step := Step{Input: in, Choice: choice, Pool: pool}
	steps := []Step{step}
	switch choice.Kind {
	case engine.ChoiceNothing:
		r.cal.EndSession()
	case engine.ChoiceTask:
		end, err := r.give(&steps[0], at)
		if err != nil {
			return err
		}
		r.cal.Done(end)
	case engine.ChoiceLesson:
		var end int64
		if steps, end, err = r.passLesson(step, at); err != nil {
			return err
		}
		r.cal.Done(end)
	default:
		return fmt.Errorf("%w: the engine chose %v", ErrRun, choice.Kind)
	}
	r.rec.Steps = append(r.rec.Steps, steps...)
	r.rec.State = r.state
	return nil
}

// give follows the choice of a task at a time: the learner answers it, the attempt is closed, and
// the module has one choice more. It gives when the attempt closed.
func (r *Run) give(step *Step, at int64) (int64, error) {
	m, t, err := r.task(step.Choice.ID)
	if err != nil {
		return 0, err
	}
	_, seen := r.l.SolvedAt(t.Candidate.Task.ID)
	before, err := r.observeBefore(m, t, at, seen, &step.Input.Readout)
	if err != nil {
		return 0, err
	}
	a, err := r.l.Answer(t, at)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrRun, err)
	}
	e, err := r.close(m, t, a, step.Choice.Reason, "", at, seen)
	if err != nil {
		return 0, err
	}
	o, err := r.observeAfter(m, t, a, before)
	if err != nil {
		return 0, err
	}
	if err := r.correct(m, a.End, step); err != nil {
		return 0, err
	}
	if err := r.judge(a.End); err != nil {
		return 0, err
	}
	step.Obs = []*Obs{o}
	n, err := instance(m, t, a)
	if err != nil {
		return 0, err
	}
	step.Attempts, step.Evidence, step.Instances = []learner.Attempt{a}, []*learnermodel.Evidence{e}, []int{n}
	step.Results = [][]engine.SkillResult{r.last.Results}
	r.choices[m.ID]++
	return a.End, nil
}

// passLesson follows the choice of a lesson at a time: the module has one choice more and each skill
// of the lesson is handed out then, the run of the lesson is open, and the learner passes it link by
// link. At the end of each task link of a lesson whose skills all have a verdict the engine is
// called, as api will call it: the lesson of the same run goes on, and a task outside the lesson is
// a consolidation, given at once. The ceiling calls nothing there and goes on. It gives the steps
// the choice became: the lesson, or, with consolidations, its parts and the consolidations between
// them, in the order of time, and when the pass ended.
func (r *Run) passLesson(step Step, at int64) ([]Step, int64, error) {
	m, lesson, err := r.lesson(step.Choice.ID)
	if err != nil {
		return nil, 0, err
	}
	seen := map[string]bool{}
	for _, lt := range lesson.Lesson.Tasks {
		_, seen[lt.ID] = r.l.SolvedAt(lt.ID)
	}
	r.choices[m.ID]++
	r.issue(lesson.Lesson.Skills, at)
	r.open(lesson, at)
	consolidates := r.rule == Engine && Verdicts(m.Graph, lesson.Lesson.Skills)
	var steps []Step
	cur := &step
	// Each task of the lesson is closed as it is answered, so that the model and the truth are read
	// before and after it as they stand then, with the tasks before it and not those after.
	var before *Obs
	each := &learner.Each{
		Before: func(t *pack.Task, at int64) (err error) {
			before, err = r.observeBefore(m, t, at, seen[t.Candidate.Task.ID], nil)
			return err
		},
		After: func(t *pack.Task, a learner.Attempt) error {
			e, err := r.close(m, t, a, step.Choice.Reason, lesson.Lesson.ID, at, seen[a.Task])
			if err != nil {
				return err
			}
			n, err := instance(m, t, a)
			if err != nil {
				return err
			}
			o, err := r.observeAfter(m, t, a, before)
			if err != nil {
				return err
			}
			if err := r.correct(m, a.End, cur); err != nil {
				return err
			}
			if err := r.judge(a.End); err != nil {
				return err
			}
			cur.Attempts, cur.Evidence, cur.Instances, cur.Obs = append(cur.Attempts, a), append(cur.Evidence, e), append(cur.Instances, n), append(cur.Obs, o)
			cur.Results = append(cur.Results, r.last.Results)
			return nil
		},
		End: func(_ *pack.Task, a learner.Attempt) (int64, error) {
			if !consolidates {
				return a.End, nil
			}
			in, c, err := r.call(a.End)
			if err != nil {
				return 0, err
			}
			if further(c, lesson) {
				cur.Further = append(cur.Further, Call{Input: in, Choice: c})
				return a.End, nil
			}
			task, back, err := r.consolidate(lesson, in, c)
			if err != nil {
				return 0, err
			}
			steps = append(steps, *cur, *task)
			cur = back
			return task.Attempts[0].End, nil
		},
	}
	pass, err := r.l.PassLesson(m, lesson, at, each)
	if errors.Is(err, ErrRun) {
		return nil, 0, err
	}
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrRun, err)
	}
	r.pass(lesson, pass)
	cur.Pass = &pass
	return append(steps, *cur), pass.End, nil
}

// consolidate follows the engine's answer c at the end of a task link of a lesson, on the input in,
// when it is not further through the lesson: a task outside the lesson is a choice of its module and
// is given at once, with the pool read as at any choice; then the engine is called again, and the
// lesson of the same run must go on: the call api makes after any attempt outside a lesson, which
// the invariants must see. Any other answer is a run that cannot go on. It gives the step of the
// consolidation and the step of the lesson resumed.
func (r *Run) consolidate(lesson *pack.Lesson, in engine.Input, c engine.Choice) (*Step, *Step, error) {
	if c.Kind != engine.ChoiceTask || slices.ContainsFunc(lesson.Lesson.Tasks, func(t learnermodel.Task) bool { return t.ID == c.ID }) {
		return nil, nil, fmt.Errorf("%w: at the end of a link of %s at %d the engine chose %v %s (%v), neither the lesson nor a task outside it",
			ErrRun, lesson.Lesson.ID, in.Time, c.Kind, c.ID, c.Reason)
	}
	pool, err := r.pool(in.Time)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrRun, err)
	}
	task := &Step{Input: in, Choice: c, Pool: pool}
	end, err := r.give(task, in.Time)
	if err != nil {
		return nil, nil, err
	}
	back, b, err := r.call(end)
	if err != nil {
		return nil, nil, err
	}
	if !further(b, lesson) {
		return nil, nil, fmt.Errorf("%w: after the consolidation %s at %d the engine chose %v %s (%v), not the lesson %s",
			ErrRun, c.ID, end, b.Kind, b.ID, b.Reason, lesson.Lesson.ID)
	}
	return task, &Step{Input: back, Choice: b, Resumed: true}, nil
}

// call calls the engine within a lesson at a time, on the input api would build then.
func (r *Run) call(at int64) (engine.Input, engine.Choice, error) {
	r.expire(at)
	in, err := r.input(at)
	if err != nil {
		return in, engine.Choice{}, err
	}
	c, err := r.choose(in)
	if err != nil {
		return in, c, fmt.Errorf("%w: the engine refuses the input at %d: %w", ErrRun, at, err)
	}
	return in, c, nil
}

// further tells whether an answer of the engine within a lesson is the lesson of the same run:
// further through it.
func further(c engine.Choice, lesson *pack.Lesson) bool {
	return c.Kind == engine.ChoiceLesson && c.ID == lesson.Lesson.ID && c.Reason == engine.ReasonOpenRun
}

// Verdicts tells whether a lesson has skills and every one has a verdict in its module's graph: only
// then is the engine called within it, and the note E6 reads it.
func Verdicts(g learnermodel.Graph, skills []string) bool {
	return len(skills) > 0 && !slices.ContainsFunc(skills, func(id string) bool { return !verdictIn(g, id) })
}

// issue hands out skills at a time: the time of their last issue does not go back, so that a lesson
// going on after a consolidation leaves the consolidation's time.
func (r *Run) issue(skills []string, at int64) {
	for _, s := range skills {
		is := r.issued[s]
		is.Skill, is.Issued, is.LastIssued = s, true, max(is.LastIssued, at)
		r.issued[s] = is
	}
}

// open records the run of a lesson as open while it is passed, as api holds it: an open run of the
// lesson goes on, and a new pass is a new run.
func (r *Run) open(lesson *pack.Lesson, at int64) {
	if slices.ContainsFunc(r.runs, func(x engine.Run) bool { return x.Lesson == lesson.Lesson.ID && x.End == engine.RunOpen }) {
		return
	}
	r.runs = append(r.runs, engine.Run{Lesson: lesson.Lesson.ID, Skills: lesson.Lesson.Skills, End: engine.RunOpen})
	r.runStarts = append(r.runStarts, at)
}

// pass ends the open run of a lesson by its pass: passed, or open still when the pass was left.
func (r *Run) pass(lesson *pack.Lesson, p learner.Pass) {
	if p.Abandoned {
		return
	}
	for i := range r.runs {
		if r.runs[i].Lesson == lesson.Lesson.ID && r.runs[i].End == engine.RunOpen {
			r.runs[i].End, r.runs[i].EndedAt = engine.RunPassed, p.End
			return
		}
	}
}

// instance gives the number of the instance of a template an attempt takes, by its seed; -1 for a
// task that is no template.
func instance(m *pack.Module, t *pack.Task, a learner.Attempt) (int, error) {
	if !t.Candidate.Task.Template {
		return -1, nil
	}
	n, _, err := m.Instance(t.Candidate.Task.ID, a.Seed)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrRun, err)
	}
	return n, nil
}

// input builds the engine's input at a time as api would build it.
func (r *Run) input(at int64) (engine.Input, error) {
	ro, err := r.readAt(at)
	if err != nil {
		return engine.Input{}, err
	}
	r.master(&ro)
	return engine.Input{
		Time: at, Readout: ro, Modules: r.suited, Runs: slices.Clone(r.runs),
		Last: r.last, HasLast: r.hasLast, Summary: r.summary(), Goal: r.goal,
	}, nil
}

// summary gives the summary of what was handed out, in the order of IDs.
func (r *Run) summary() engine.Summary {
	var s engine.Summary
	issues := r.issues()
	for _, id := range slices.Sorted(maps.Keys(issues)) {
		s.Skills = append(s.Skills, issues[id])
	}
	for _, id := range slices.Sorted(maps.Keys(r.choices)) {
		s.Modules = append(s.Modules, engine.ModuleChoices{Module: id, Choices: r.choices[id]})
		// Every choice of the bench is one across the modules: its learner chooses no module's tasks
		// and no skill on the map, so the count across them is the sum of the modules' counts, a
		// lesson once.
		s.AcrossChoices += r.choices[id]
	}
	ids, ats := r.l.Solved()
	for i, id := range ids {
		s.Tasks = append(s.Tasks, engine.TaskSolution{Task: id, SolutionSentAt: ats[i]})
	}
	return s
}

func (r *Run) task(id string) (*pack.Module, *pack.Task, error) {
	for _, m := range r.modules {
		if t, err := m.Task(id); err == nil {
			return m, t, nil
		}
	}
	return nil, nil, fmt.Errorf("%w: the engine chose the task %s, which no module of the learner has", ErrRun, id)
}

func (r *Run) lesson(id string) (*pack.Module, *pack.Lesson, error) {
	for _, m := range r.modules {
		for i := range m.Lessons {
			if m.Lessons[i].Lesson.ID == id {
				return m, &m.Lessons[i], nil
			}
		}
	}
	return nil, nil, fmt.Errorf("%w: the engine chose the lesson %s, which no module of the learner has", ErrRun, id)
}

// close records a closed attempt as api would: the evidence of the task, appended to the model's
// state; the solution sent to the device when the attempt closed right or with the solution shown;
// the summary of each primary skill, handed out at issued — the time of the choice of the task, or
// of its lesson, and never back —; and the last closed attempt. seen tells whether the task's solution went to the device
// before the attempt, as the learner keeps it.
func (r *Run) close(m *pack.Module, t *pack.Task, a learner.Attempt, code engine.ReasonCode, lesson string, issued int64, seen bool) (*learnermodel.Evidence, error) {
	task := t.Candidate.Task
	results := results(t, a)
	for _, res := range results {
		is := r.issued[res.Skill]
		is.Skill, is.Issued, is.LastIssued, is.LastCode, is.LastResult, is.HasLast = res.Skill, true, max(is.LastIssued, issued), code, res, true
		r.issued[res.Skill] = is
	}
	r.last = engine.Last{Task: task.ID, Lesson: lesson, InLesson: lesson != "", Results: results}
	r.hasLast = true
	e, err := r.evidence(m, t, a, seen)
	if err != nil {
		return nil, err
	}
	state, got, err := learnermodel.Append(r.state, e, r.graphs)
	if err != nil {
		return nil, fmt.Errorf("%w: the model refuses the evidence of %s: %w", ErrRun, task.ID, err)
	}
	if fired(r.state, state, m.ID) {
		r.rec.Guard++
	}
	r.state = state
	for _, res := range a.Items {
		r.rec.Answers += b2i(res.Place > 0)
	}
	r.tally(t, a, results)
	r.answer(m, t)
	r.reach()
	return &got, nil
}

// guardFailures is the count of the guard of learner-model at which it lowers a module's level by
// a band: three failures in a row.
const guardFailures = 3

// fired tells whether the guard lowered a module's level between two states: its count stands at
// guardFailures after, and stood one below before.
func fired(before, after learnermodel.State, module string) bool {
	return guardOf(after, module) == guardFailures && guardOf(before, module) == guardFailures-1
}

// guardOf gives the count of the guard of a module in a state, 0 for a module it does not hold.
func guardOf(s learnermodel.State, module string) int32 {
	if i := slices.IndexFunc(s.Modules, func(ms learnermodel.ModuleState) bool { return ms.Module == module }); i >= 0 {
		return s.Modules[i].FailuresInARow
	}
	return 0
}

// correct is the adult's correction of a learner of C-: once the learner's first answers with a
// verdict reach CorrectAfter, right after the attempt that brings them there, the module level is
// set to the band of the truth, at the time of the attempt's last action, by the evidence of a
// correction of learner-model, which the step records. The adult presses "Easier" or "Harder" a band
// at a time, and the last press alone leaves its mark on the state, so one fact stands for them; when
// the level stands in that band already there is nothing to press, and no fact. Every other learner
// it leaves as it is.
func (r *Run) correct(m *pack.Module, at int64, step *Step) error {
	after := r.l.CorrectAfter()
	if after == 0 || r.corrected || r.rec.Answers < after {
		return nil
	}
	lm, err := r.l.Module(m.ID)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRun, err)
	}
	ro, err := r.readAt(at)
	if err != nil {
		return err
	}
	if i := slices.IndexFunc(ro.Modules, func(mr learnermodel.ModuleReadout) bool { return mr.Module == m.ID }); i >= 0 && ro.Modules[i].HasLevelBand && ro.Modules[i].LevelBand.Place == lm.TrueBand {
		r.corrected = true
		return nil
	}
	ref := func(place int32) learnermodel.BandRef {
		return learnermodel.BandRef{Place: place, ID: m.Graph.Bands[place-1].ID}
	}
	state, got, err := learnermodel.Append(r.state, learnermodel.LevelCorrection(m.ID, ref(lm.TrueBand), ref(lm.StartBand), at), r.graphs)
	if err != nil {
		return fmt.Errorf("%w: the model refuses the adult's correction of %s: %w", ErrRun, m.ID, err)
	}
	r.state, r.corrected, r.rec.Corrected, step.Correction = state, true, r.rec.Answers, &got
	return nil
}

// evidence gives the evidence of an attempt on a task with a verdict: its outcome by its wrong
// answers, the first and final verdict of each item, whether the task's solution went to the device
// before — no such fact for a template, whose instances differ —, and the time of its last action,
// and the technique taken on request (G8) with the leading question the same hint gave, when the
// task has one. The truth has no traps, and the learner asks for nothing else.
func (r *Run) evidence(m *pack.Module, t *pack.Task, a learner.Attempt, seen bool) (learnermodel.Evidence, error) {
	lm, err := r.l.Module(m.ID)
	if err != nil {
		return learnermodel.Evidence{}, fmt.Errorf("%w: %w", ErrRun, err)
	}
	task := t.Candidate.Task
	e := learnermodel.Evidence{
		Kind: learnermodel.EvidenceKind, Task: task, PracticeTime: a.End,
		StartBand:                learnermodel.BandRef{Place: lm.StartBand, ID: m.Graph.Bands[lm.StartBand-1].ID},
		SolutionSeenBefore:       seen && !task.Template,
		HasSolutionSeenFact:      !task.Template,
		TechniqueOnRequest:       a.Technique,
		LeadingQuestionOnRequest: a.LeadingQuestion,
	}
	switch {
	case a.Closure == learner.ClosedSolutionShown:
		e.Outcome = learnermodel.Outcome{Kind: learnermodel.OutcomeSolutionShown}
	case a.Rungs > 0:
		e.Outcome = learnermodel.Outcome{Kind: learnermodel.OutcomeAfterHint, Rung: int32(a.Rungs), HasRung: true}
	default:
		e.Outcome = learnermodel.Outcome{Kind: learnermodel.OutcomeFirstSubmission}
	}
	for _, res := range a.Items {
		first := learnermodel.VerdictNotYet
		if res.FirstRight {
			first = learnermodel.VerdictCorrect
		}
		final := learnermodel.VerdictNotYet
		if res.Right {
			final = learnermodel.VerdictCorrect
		}
		ia := learnermodel.ItemAnswer{
			Place: res.Place, Submitted: true,
			// An answer written again after it could not be read: no verdict and no mistake.
			Unverdicted:  unreadable(res.Unreadable),
			FirstVerdict: first, HasFirstVerdict: true,
			FinalVerdict: final, HasFinalVerdict: true,
		}
		if res.Right {
			ia.WrongBeforeFirstCorrect, ia.HasFirstCorrect = int32(res.Wrong), true
		}
		e.Items = append(e.Items, ia)
	}
	return e, nil
}

// results gives the attempt's result on each primary skill of its task, in the order of IDs: of
// the items the skill is primary in, how many got a first verdict, how many of them right, and
// whether the solution was shown.
func results(t *pack.Task, a learner.Attempt) []engine.SkillResult {
	by := map[string]*engine.SkillResult{}
	for _, s := range t.Candidate.Task.Primary {
		by[s] = &engine.SkillResult{Skill: s}
	}
	for _, res := range a.Items {
		for _, s := range t.ItemPrimary(int(res.Place - 1)) {
			sr := by[s]
			if sr == nil {
				sr = &engine.SkillResult{Skill: s}
				by[s] = sr
			}
			sr.Answered++
			sr.FirstRight += int32(b2i(res.FirstRight))
		}
	}
	var out []engine.SkillResult
	for _, s := range slices.Sorted(maps.Keys(by)) {
		sr := by[s]
		sr.SolutionShown = a.Closure == learner.ClosedSolutionShown
		out = append(out, *sr)
	}
	return out
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// unreadable gives the reasons of the submissions of an item before its first verdict: one that
// could not be read, when the learner wrote it again (S-unreadable).
func unreadable(yes bool) []learnermodel.UnverdictedReason {
	if yes {
		return []learnermodel.UnverdictedReason{learnermodel.UnverdictedUnreadableOther}
	}
	return nil
}
