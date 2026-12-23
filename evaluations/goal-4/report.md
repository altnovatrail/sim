# The goal for the tutor: goal-4

## The criterion

Written down before the run, in docs/decisions.md of sim. The goal is one area. T-none is the learner who grows as G2-half with the levels of the two modules linked as in A-linked, on both maths, with the empty goal; T-area is the same learners with the area set before the first choice. The goal ends as api ends it, judged after each attempt: a month after the setting; before that reached, once the area's level is 80 or more on 20 tasks or more; or with nothing left, once the engine has no skill of the area left, now or later. From then on the learner has none. E7, the time to the goal, is the first answers of items with a verdict from the setting until the platform holds every skill the preview of the goal named at the setting mastered at once, at most five, or until the goal would end by its area, reached or nothing left, 200 for a learner who gets to neither within the run. The goal holds when all three hold: 1. on T-area/novatrail/olympiad-math+novatrail/grade-3-math, E7.ratio — the mean time to the goal with the area set over the mean of the same learners with the empty goal — below 1 at the high end of its interval; 2. fair under the goal, the cells TD- with the area of olympiad maths set against D-, the same learners with none, each check as the constraint of the judgements holds a candidate against the base; 3. the gate's numbers, with no goal set, the same bits as recorded before the change that is judged, of the engine or of the simulator's end of the goal. The intervals are 95 %, from 2000 resamples of the learners' numbers, paired by n. E8, on the modules outside the area, is read when the area leaves one, and decides nothing.

## The run

- github.com/altnovatrail/learner-model v0.1.26 and github.com/altnovatrail/engine v0.1.29-0.20261222225406-0086534ec394, 2000 learners a cell, SHA-256 825f24f77131f1cce7bd92caa7b7a710dddf40ac90af682b3a4753f87c0fe3b3
- sim v0.1.51-0.20261223021712-622181cad5b9+dirty
- the date: 2026-12-23

## The numbers

| Condition | Numbers | Holds |
|---|---|---|
| 1. E7.ratio of T-area/novatrail/olympiad-math+novatrail/grade-3-math against T-none/novatrail/olympiad-math+novatrail/grade-3-math, the goal area numbers, 2000 learners | 0.6954 [0.6829; 0.7082] | yes |
| 2. fair under the goal, 6 checks | 1 failed | no |
| 3. the gate to the bit with no goal set | as the evaluation file records it | yes |

E7 and E8 of each side, E8 unread when the area leaves no module outside:

| Number | With the goal | With the empty goal |
|---|---|---|
| E7.answers | 130.2 [128; 132.6] | 187.3 [186; 188.4] |
| E7.never | 0.304 [0.2845; 0.3245] | 0.756 [0.7375; 0.775] |
| E8.retention | unread | unread |
| E8.reviews | unread | unread |

How the goals ended in each cell that sets one, of its learners: reached, by the area's level; nothing left of the area; a month passed; or still open when the run ended, at 200 answers:

| Cell | Learners | Reached | Nothing left | A month passed | Open |
|---|---|---|---|---|---|
| T-area/novatrail/olympiad-math+novatrail/grade-3-math | 2000 | 118 | 0 | 0 | 1882 |
| TD-grade1/novatrail/olympiad-math | 2000 | 699 | 0 | 40 | 1261 |
| TD-grade3/novatrail/olympiad-math | 2000 | 256 | 0 | 47 | 1697 |
| TD-grade5/novatrail/olympiad-math | 2000 | 215 | 0 | 41 | 1744 |

The checks of fair under the goal:

- D-grade1/novatrail/olympiad-math M11.answers: yes, worse by at most 0.5715, the tolerance 2.572
- D-grade1/novatrail/olympiad-math M11.same: yes, worse by at most 0.002, the tolerance 0.02914
- D-grade1/novatrail/olympiad-math M11.band: no, worse by at most 0.03119, the tolerance 0.01589
- D-grade5/novatrail/olympiad-math M11.answers: yes, worse by at most -0.0905, the tolerance 3.849
- D-grade5/novatrail/olympiad-math M11.same: yes, worse by at most 0.0135, the tolerance 0.0433
- D-grade5/novatrail/olympiad-math M11.band: yes, worse by at most 0.01513, the tolerance 0.01668

The goal does not hold the criterion: not every condition holds.

## For spec's DPIA

On 2026-12-23, sim ran the engine with the goal for the tutor, one area — github.com/altnovatrail/learner-model v0.1.26 and github.com/altnovatrail/engine v0.1.29-0.20261222225406-0086534ec394 — on virtual learners of both maths, 2000 a cell, each against the same learners with the empty goal, by a criterion written down before the run. The first stretch toward the goal — until the first skills the tutor names for it, five at most, are mastered, or the goal ends by its area — took, with the area set, 0.6954 [0.6829; 0.7082] of the time with none; 0.304 [0.2845; 0.3245] of the learners with the goal and 0.756 [0.7375; 0.775] with none did not come through it within the run. The goal itself ends as reached only by the level of its whole area. How the goals ended: in T-area/novatrail/olympiad-math+novatrail/grade-3-math, of 2000 learners, 118 ended as reached, 0 with nothing of the area left, 0 by the month, and 1882 were still open when the run ended; in TD-grade1/novatrail/olympiad-math, of 2000 learners, 699 ended as reached, 0 with nothing of the area left, 40 by the month, and 1261 were still open when the run ended; in TD-grade3/novatrail/olympiad-math, of 2000 learners, 256 ended as reached, 0 with nothing of the area left, 47 by the month, and 1697 were still open when the run ended; in TD-grade5/novatrail/olympiad-math, of 2000 learners, 215 ended as reached, 0 with nothing of the area left, 41 by the month, and 1744 were still open when the run ended. The area left no module outside, so E8 was not read. Fairness by the grade under the goal held 5 of its 6 checks. The goal does not hold the criterion: not every condition holds. The numbers are given with their 95 % intervals.
