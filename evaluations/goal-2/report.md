# The goal for the tutor: goal-2

## The criterion

Written down before the first run of the engine with a goal, in docs/decisions.md of sim. The populations of the goal run on both maths, a learner who grows as G2-half with the levels of the two modules linked as in A-linked; the goal is set before the learner's first choice, and T-none is the same learners with the empty goal. E7, the time to the goal, is the first answers of items with a verdict from the setting until the model holds every skill of the item mastered at once — the far skill or the skills that replaced it, or for the area the skills the preview of the goal names for it alone, at most five —, 200 for a learner who never gets there within the run. The goal holds when all four hold: 1 and 2. on T-area/novatrail/olympiad-math+novatrail/grade-3-math and T-skill/novatrail/olympiad-math+novatrail/grade-3-math, E7.ratio — the mean time to the goal with the item set over the mean of the same learners with the empty goal — below 1 at the high end of its interval; 3. fair under the goal, the cells TD- with the far skill set against D-, the same learners with none, each check as the constraint of the judgements holds a candidate against the base; 4. the gate's numbers, with no goal set, the same bits on the engine of the goal as recorded on the engine before it. The intervals are 95 %, from 2000 resamples of the learners' numbers, paired by n. E8, on the modules outside the item, decides nothing here: the gate holds it to bands.

## The run

- github.com/altnovatrail/learner-model 5d7070fc96c56d62ed316b7644257d62542d7ceb and github.com/altnovatrail/engine 26e38d88ecd517dfb6b7bef1ee23287746c7b101, 2000 learners a cell, SHA-256 76084b17bac2de9607ea5ea7a1fb0440b8e375cf3684e1a6417d514a915207ea
- sim v0.1.44-0.20261202055524-0d775d5fff81+dirty
- the date: 2026-12-02

## The numbers

| Condition | Numbers | Holds |
|---|---|---|
| 1. E7.ratio of T-area/novatrail/olympiad-math+novatrail/grade-3-math against T-none/novatrail/olympiad-math+novatrail/grade-3-math, the item area numbers, 2000 learners | 0.6894 [0.6765; 0.7025] | yes |
| 2. E7.ratio of T-skill/novatrail/olympiad-math+novatrail/grade-3-math against T-none/novatrail/olympiad-math+novatrail/grade-3-math, the item skill novatrail/grade-3-math/skill/comparing-fractions, 2000 learners | 0.9979 [0.996; 0.9997] | yes |
| 3. fair under the goal, 6 checks | 0 failed | yes |
| 4. the gate to the bit with no goal set | as the evaluation file records it | yes |

E7 and E8 of each side:

| Cell | Number | With the goal | With the empty goal |
|---|---|---|---|
| T-area/novatrail/olympiad-math+novatrail/grade-3-math | E7.answers | 123.8 [121.3; 126.2] | 179.6 [178.4; 180.7] |
| T-area/novatrail/olympiad-math+novatrail/grade-3-math | E7.never | 0.2915 [0.2715; 0.312] | 0.462 [0.4405; 0.485] |
| T-area/novatrail/olympiad-math+novatrail/grade-3-math | E8.retention | unread | unread |
| T-area/novatrail/olympiad-math+novatrail/grade-3-math | E8.reviews | 0 [0; 0] | 0 [0; 0] |
| T-skill/novatrail/olympiad-math+novatrail/grade-3-math | E7.answers | 198.7 [198.1; 199.2] | 199.1 [198.6; 199.5] |
| T-skill/novatrail/olympiad-math+novatrail/grade-3-math | E7.never | 0.9895 [0.985; 0.994] | 0.9905 [0.986; 0.9945] |
| T-skill/novatrail/olympiad-math+novatrail/grade-3-math | E8.retention | 0.9275 [0.9255; 0.9295] | 0.9301 [0.9282; 0.9319] |
| T-skill/novatrail/olympiad-math+novatrail/grade-3-math | E8.reviews | 2.362 [2.287; 2.438] | 2.405 [2.33; 2.482] |

The checks of fair under the goal:

- D-grade1/novatrail/olympiad-math M11.answers: yes, worse by at most 0.9645, the tolerance 2.636
- D-grade1/novatrail/olympiad-math M11.same: yes, worse by at most 0.0025, the tolerance 0.03081
- D-grade1/novatrail/olympiad-math M11.band: yes, worse by at most 0.01156, the tolerance 0.01333
- D-grade5/novatrail/olympiad-math M11.answers: yes, worse by at most 2.607, the tolerance 4.093
- D-grade5/novatrail/olympiad-math M11.same: yes, worse by at most 0.017, the tolerance 0.04147
- D-grade5/novatrail/olympiad-math M11.band: yes, worse by at most 0.0152, the tolerance 0.01552

The goal holds the criterion: all four conditions hold.

## For spec's DPIA

On 2026-12-02, sim ran the engine with the goal for the tutor — github.com/altnovatrail/learner-model 5d7070fc96c56d62ed316b7644257d62542d7ceb and github.com/altnovatrail/engine 26e38d88ecd517dfb6b7bef1ee23287746c7b101 — on virtual learners of both maths, 2000 a cell, each against the same learners with the empty goal, by a criterion written down before the first run. The time to the goal, with it set, was 0.6894 [0.6765; 0.7025] of the time with none for the area and 0.9979 [0.996; 0.9997] for the far skill. With the far skill set, the modules outside it kept 2.362 [2.287; 2.438] repetitions and probes a learner, against 2.405 [2.33; 2.482] with no goal, and their skills mastered by the truth kept R* 0.9275 [0.9255; 0.9295] on the last day, against 0.9301 [0.9282; 0.9319]. Fairness by the grade under the goal held 6 of its 6 checks. The goal holds the criterion: all four conditions hold. The numbers are given with their 95 % intervals.
