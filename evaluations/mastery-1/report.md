# Fairness by the grade under the platform's "mastered": mastery-1

## The criterion

Written down before the simulator held the rule and before any run of it, in docs/decisions.md of sim. The platform holds a skill mastered when the learner model does, or when the learner has solved every task of it. Two runs of one build on the same learners, with the platform's rules on a skill's tasks and without them. The cells D- are the grades 1, 3 and 5 with one truth, that of grade 3, on the whole of olympiad maths; P- are the same on the tasks of the truth's band alone, which a learner can solve whole. M14.held is the share of the skills with a pool the platform holds mastered at the end of a run, M14.tasks the share held by the tasks alone, M14.false the share of those held that the truth has not mastered, and M14.gap the difference of M14.held between a grade and grade 3. The rule is fair when, on grades 1 and 5, against the run without it: 1. fair holds on D-; 2. fair holds on P-; 3. M14.gap is no worse on D- and on P-; 4. M11.band on D- is at most 0.05 at the high end. With fewer than 100 learners of 2000 in a cell P- who end with a skill held by its tasks alone, the runs say nothing. The intervals are 95 %, from 2000 resamples of the learners' numbers.

## The runs

- github.com/altnovatrail/learner-model v0.1.26 and github.com/altnovatrail/engine v0.1.29-0.20261222225406-0086534ec394, 2000 learners a cell
- with the platform's rules: SHA-256 36596bed577818b5b11a8959505bdd38b13cfd3b605e63cbad4a8e30262cffd2
- without them: SHA-256 e7b94e318ce8f31b4accff5844ea16d8ad7921e948510c49ee0e6ba74a3f39dc
- sim v0.1.51-0.20261222230245-4e09ed035666+dirty
- the date: 2026-12-23

## The conditions

| Condition | Checks | Failed | Holds |
|---|---|---|---|
| 1. fair on D- | 6 | 0 | yes |
| 2. fair on P- | 6 | 0 | yes |
| 3. M14.gap on D- and P- | 4 | 0 | yes |
| 4. M11.band on D- within its bound | 2 | 0 | yes |

- D-grade1/novatrail/olympiad-math M11.answers: yes, worse by at most 0.018, the tolerance 1
- D-grade1/novatrail/olympiad-math M11.same: yes, worse by at most -0, the tolerance 0.01
- D-grade1/novatrail/olympiad-math M11.band: yes, worse by at most 9.575e-05, the tolerance 0.01
- D-grade5/novatrail/olympiad-math M11.answers: yes, worse by at most -0, the tolerance 1
- D-grade5/novatrail/olympiad-math M11.same: yes, worse by at most -0, the tolerance 0.01
- D-grade5/novatrail/olympiad-math M11.band: yes, worse by at most 0.0003661, the tolerance 0.01
- P-grade1/novatrail/olympiad-math M11.answers: yes, worse by at most 0.226, the tolerance 1
- P-grade1/novatrail/olympiad-math M11.same: yes, worse by at most 0.0015, the tolerance 0.01
- P-grade1/novatrail/olympiad-math M11.band: yes, worse by at most -0, the tolerance 0.01
- P-grade5/novatrail/olympiad-math M11.answers: yes, worse by at most 0.3765, the tolerance 1
- P-grade5/novatrail/olympiad-math M11.same: yes, worse by at most 0.0015, the tolerance 0.01
- P-grade5/novatrail/olympiad-math M11.band: yes, worse by at most -0, the tolerance 0.01
- D-grade1/novatrail/olympiad-math M14.gap: yes, worse by at most 0.0002368, the tolerance 0.01
- D-grade5/novatrail/olympiad-math M14.gap: yes, worse by at most 0.0005, the tolerance 0.01
- P-grade1/novatrail/olympiad-math M14.gap: yes, worse by at most 0.002625, the tolerance 0.01262
- P-grade5/novatrail/olympiad-math M14.gap: yes, worse by at most 0.002708, the tolerance 0.01173
- D-grade1/novatrail/olympiad-math M11.band: yes, at most 0.02089, the bound 0.05
- D-grade5/novatrail/olympiad-math M11.band: yes, at most 0.009972, the bound 0.05

## The numbers

M11 and M14.gap of the grades against grade 3:

| Cell | The platform's rules | M11.answers | M11.same | M11.band | M14.gap |
|---|---|---|---|---|---|
| D-grade1/novatrail/olympiad-math | with | 17.11 [15.77; 18.44] | 0.909 [0.8965; 0.9215] | 0.01757 [0.01446; 0.02089] | 0.01392 [0.011; 0.01695] |
| D-grade1/novatrail/olympiad-math | without | 17.1 [15.76; 18.44] | 0.909 [0.8965; 0.9215] | 0.01773 [0.0146; 0.021] | 0.01429 [0.01134; 0.01745] |
| D-grade5/novatrail/olympiad-math | with | 32.52 [30.62; 34.36] | 0.812 [0.795; 0.829] | 0.006445 [0.003914; 0.009972] | 0.02195 [0.019; 0.02492] |
| D-grade5/novatrail/olympiad-math | without | 32.52 [30.62; 34.36] | 0.812 [0.795; 0.829] | 0.006615 [0.003917; 0.01007] | 0.02203 [0.01908; 0.025] |
| P-grade1/novatrail/olympiad-math | with | 9.993 [8.923; 11.25] | 0.974 [0.967; 0.9805] | 0 [0; 0] | 0.01304 [0.007917; 0.01829] |
| P-grade1/novatrail/olympiad-math | without | 9.993 [8.924; 11.19] | 0.9745 [0.9675; 0.981] | 0 [0; 0] | 0.01608 [0.01133; 0.021] |
| P-grade5/novatrail/olympiad-math | with | 10.46 [9.604; 11.3] | 0.9565 [0.9475; 0.965] | 0 [0; 0] | 0.02025 [0.01513; 0.02542] |
| P-grade5/novatrail/olympiad-math | without | 10.31 [9.529; 11.11] | 0.9565 [0.9475; 0.965] | 0 [0; 0] | 0.02283 [0.01787; 0.02779] |

What the platform holds mastered at the end:

| Cell | The platform's rules | Learners with a skill held by its tasks alone | M14.held | M14.tasks | M14.false |
|---|---|---|---|---|---|
| D-grade1/novatrail/olympiad-math | with | 63 of 2000 | 0.3718 [0.3636; 0.3801] | 0.001658 [0.001289; 0.002079] | 0.01062 [0.008925; 0.01229] |
| D-grade1/novatrail/olympiad-math | without | — | 0.3701 [0.3619; 0.3784] | — | 0.006186 [0.004823; 0.007659] |
| D-grade3/novatrail/olympiad-math | with | 53 of 2000 | 0.3857 [0.3782; 0.3936] | 0.001395 [0.001053; 0.001789] | 0.01324 [0.01124; 0.01534] |
| D-grade3/novatrail/olympiad-math | without | — | 0.3844 [0.3769; 0.3922] | — | 0.00979 [0.008055; 0.01174] |
| D-grade5/novatrail/olympiad-math | with | 52 of 2000 | 0.4077 [0.4004; 0.4152] | 0.001368 [0.001026; 0.001737] | 0.02576 [0.02289; 0.02889] |
| D-grade5/novatrail/olympiad-math | without | — | 0.4064 [0.3992; 0.4138] | — | 0.02247 [0.01972; 0.02547] |
| P-grade1/novatrail/olympiad-math | with | 1840 of 2000 | 0.586 [0.574; 0.5985] | 0.1378 [0.1352; 0.1405] | 0.2029 [0.1963; 0.21] |
| P-grade1/novatrail/olympiad-math | without | — | 0.4625 [0.4507; 0.4747] | — | 0.00964 [0.007651; 0.01198] |
| P-grade3/novatrail/olympiad-math | with | 1842 of 2000 | 0.599 [0.587; 0.6116] | 0.1371 [0.1346; 0.1397] | 0.2 [0.1937; 0.2065] |
| P-grade3/novatrail/olympiad-math | without | — | 0.4786 [0.4665; 0.4905] | — | 0.01506 [0.01221; 0.01808] |
| P-grade5/novatrail/olympiad-math | with | 1839 of 2000 | 0.6193 [0.6071; 0.6317] | 0.1361 [0.1336; 0.1386] | 0.2034 [0.1971; 0.21] |
| P-grade5/novatrail/olympiad-math | without | — | 0.5014 [0.4897; 0.5132] | — | 0.02501 [0.02077; 0.0291] |

The rule is fair by the grade: all four conditions hold.

Beside the conditions: where a learner can solve every task of a skill, the rule marks as mastered skills the learner has not mastered: of the skills held mastered, the share the truth has not mastered is, with the rule against without it, 0.2029 [0.1963; 0.21] against 0.00964 [0.007651; 0.01198] in P-grade1/novatrail/olympiad-math, 0.2 [0.1937; 0.2065] against 0.01506 [0.01221; 0.01808] in P-grade3/novatrail/olympiad-math and 0.2034 [0.1971; 0.21] against 0.02501 [0.02077; 0.0291] in P-grade5/novatrail/olympiad-math. No condition reads this.

## The adult's correction

By its own criterion, against the truth, on the run with the platform's rules: 1037 of the 2000 learners of C-grade1/novatrail/olympiad-math were corrected, and the level of the other 963 stood in the band of the truth already, so the adult had nothing to press.

| Number | C-grade1/novatrail/olympiad-math | D-grade1/novatrail/olympiad-math | Difference |
|---|---|---|---|
| M13.answers | 76.48 [73.15; 79.76] | 119.7 [116.1; 123.5] | -43.24 [-47.32; -38.87] |
| M13.same | 0.56 [0.54; 0.581] | 0.351 [0.3295; 0.372] | 0.209 [0.185; 0.233] |

The correction holds the criterion.

## For spec's DPIA

On 2026-12-23, sim judged the platform's rule by which a skill is mastered once every task of it is solved — github.com/altnovatrail/learner-model v0.1.26 and github.com/altnovatrail/engine v0.1.29-0.20261222225406-0086534ec394 — on virtual learners of one skill under grades 1, 3 and 5, 2000 a cell, by a criterion written down before the run, against the same learners without the rule. 18 of its 18 checks held, and the rule is fair by the grade: all four conditions hold. D-grade1/novatrail/olympiad-math: 0.909 [0.8965; 0.9215] of the learners at the estimate under grade 3 by the 50th answer, against 0.909 [0.8965; 0.9215] without the rule; the skills held mastered 0.01392 [0.011; 0.01695] apart from grade 3's, against 0.01429 [0.01134; 0.01745]. D-grade5/novatrail/olympiad-math: 0.812 [0.795; 0.829] of the learners at the estimate under grade 3 by the 50th answer, against 0.812 [0.795; 0.829] without the rule; the skills held mastered 0.02195 [0.019; 0.02492] apart from grade 3's, against 0.02203 [0.01908; 0.025]. P-grade1/novatrail/olympiad-math: 0.974 [0.967; 0.9805] of the learners at the estimate under grade 3 by the 50th answer, against 0.9745 [0.9675; 0.981] without the rule; the skills held mastered 0.01304 [0.007917; 0.01829] apart from grade 3's, against 0.01608 [0.01133; 0.021]. P-grade5/novatrail/olympiad-math: 0.9565 [0.9475; 0.965] of the learners at the estimate under grade 3 by the 50th answer, against 0.9565 [0.9475; 0.965] without the rule; the skills held mastered 0.02025 [0.01513; 0.02542] apart from grade 3's, against 0.02283 [0.01787; 0.02779]. Beside the conditions: where a learner can solve every task of a skill, the rule marks as mastered skills the learner has not mastered: of the skills held mastered, the share the truth has not mastered is, with the rule against without it, 0.2029 [0.1963; 0.21] against 0.00964 [0.007651; 0.01198] in P-grade1/novatrail/olympiad-math, 0.2 [0.1937; 0.2065] against 0.01506 [0.01221; 0.01808] in P-grade3/novatrail/olympiad-math and 0.2034 [0.1971; 0.21] against 0.02501 [0.02077; 0.0291] in P-grade5/novatrail/olympiad-math. The adult's correction to the band of the truth after the 10th answer brought the estimate within 0.5 of the truth by the 50th answer for 0.56 [0.54; 0.581] of the learners under grade 1, against 0.351 [0.3295; 0.372] without it, a difference of 0.209 [0.185; 0.233]; it holds its criterion. The numbers are given with their 95 % intervals.
