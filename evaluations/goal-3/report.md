# The goal for the tutor: goal-3

## The criterion

Written down before the run, in docs/decisions.md of sim. The goal is one area. T-none is the learner who grows as G2-half with the levels of the two modules linked as in A-linked, on both maths, with the empty goal; T-area is the same learners with the area set before the first choice. The goal ends as api ends it, a month after the setting or before that by its result, when the engine's preview of the area gives nothing — the area has nothing left within reach —, and from that call of the engine on the learner has none; the end by the area's level is not the simulator's, since learner-model gives no level of an area. E7, the time to the goal, is the first answers of items with a verdict from the setting until the model holds every skill the preview of the goal named at the setting mastered at once, at most five, or until the preview of the area first gives nothing, 200 for a learner who gets to neither within the run. The goal holds when all three hold: 1. on T-area/novatrail/olympiad-math+novatrail/grade-3-math, E7.ratio — the mean time to the goal with the area set over the mean of the same learners with the empty goal — below 1 at the high end of its interval; 2. fair under the goal, the cells TD- with the area of olympiad maths set against D-, the same learners with none, each check as the constraint of the judgements holds a candidate against the base; 3. the gate's numbers, with no goal set, the same bits on the engine of the goal as recorded on the engine before it. The intervals are 95 %, from 2000 resamples of the learners' numbers, paired by n. E8, on the modules outside the area, is read when the area leaves one, and decides nothing.

## The run

- github.com/altnovatrail/learner-model v0.1.23 and github.com/altnovatrail/engine v0.1.25-0.20261204225558-8b08ae658429, 2000 learners a cell, SHA-256 2076fcde6c457bc5c473165315094133d96ce4ac6dded745ab61167e0615d810
- sim v0.1.45-0.20261205002643-a353610056f3
- the date: 2026-12-04

## The numbers

| Condition | Numbers | Holds |
|---|---|---|
| 1. E7.ratio of T-area/novatrail/olympiad-math+novatrail/grade-3-math against T-none/novatrail/olympiad-math+novatrail/grade-3-math, the goal area numbers, 2000 learners | 0.6751 [0.6616; 0.6893] | yes |
| 2. fair under the goal, 6 checks | 1 failed | no |
| 3. the gate to the bit with no goal set | as the evaluation file records it | yes |

E7 and E8 of each side, E8 unread when the area leaves no module outside:

| Number | With the goal | With the empty goal |
|---|---|---|
| E7.answers | 120 [117.6; 122.6] | 177.7 [176.5; 179] |
| E7.never | 0.2725 [0.253; 0.293] | 0.449 [0.4275; 0.471] |
| E8.retention | unread | unread |
| E8.reviews | unread | unread |

The end of the goal in each cell that sets it, of its learners: by its result — the preview of the area empty — within the run, and of them before the learner's first answer, the area having nothing within reach from the setting; and since a month had passed:

| Cell | Learners | Ended by its result | Before the first answer | A month passed |
|---|---|---|---|---|
| T-area/novatrail/olympiad-math+novatrail/grade-3-math | 2000 | 46 | 0 | 0 |
| TD-grade1/novatrail/olympiad-math | 2000 | 2000 | 2000 | 0 |
| TD-grade3/novatrail/olympiad-math | 2000 | 211 | 0 | 42 |
| TD-grade5/novatrail/olympiad-math | 2000 | 197 | 0 | 38 |

The checks of fair under the goal:

- D-grade1/novatrail/olympiad-math M11.answers: yes, worse by at most 1.326, the tolerance 2.218
- D-grade1/novatrail/olympiad-math M11.same: yes, worse by at most 0.0075, the tolerance 0.0265
- D-grade1/novatrail/olympiad-math M11.band: no, worse by at most 0.01182, the tolerance 0.0111
- D-grade5/novatrail/olympiad-math M11.answers: yes, worse by at most 0.191, the tolerance 3.862
- D-grade5/novatrail/olympiad-math M11.same: yes, worse by at most 0.013, the tolerance 0.04344
- D-grade5/novatrail/olympiad-math M11.band: yes, worse by at most 0.01109, the tolerance 0.01509

The goal does not hold the criterion: not every condition holds.

## For spec's DPIA

On 2026-12-04, sim ran the engine with the goal for the tutor, one area — github.com/altnovatrail/learner-model v0.1.23 and github.com/altnovatrail/engine v0.1.25-0.20261204225558-8b08ae658429 — on virtual learners of both maths, 2000 a cell, each against the same learners with the empty goal, by a criterion written down before the run. The time to the goal, with the area set, was 0.6751 [0.6616; 0.6893] of the time with none; 0.2725 [0.253; 0.293] of the learners with the goal and 0.449 [0.4275; 0.471] with none did not get there within the run. The goal ended within the run, by its result when the area had nothing left within reach: in T-area/novatrail/olympiad-math+novatrail/grade-3-math, of 2000 learners, 46 by its result, 0 of them before the first answer, and 0 when a month passed; in TD-grade1/novatrail/olympiad-math, of 2000 learners, 2000 by its result, 2000 of them before the first answer, and 0 when a month passed; in TD-grade3/novatrail/olympiad-math, of 2000 learners, 211 by its result, 0 of them before the first answer, and 42 when a month passed; in TD-grade5/novatrail/olympiad-math, of 2000 learners, 197 by its result, 0 of them before the first answer, and 38 when a month passed. The area left no module outside, so E8 was not read. Fairness by the grade under the goal held 5 of its 6 checks. The goal does not hold the criterion: not every condition holds. The numbers are given with their 95 % intervals.
