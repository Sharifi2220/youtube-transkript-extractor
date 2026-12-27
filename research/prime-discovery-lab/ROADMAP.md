# Research roadmap

Primary objective: minimize end-to-end compute cost per independently certified previously unknown prime of target size, not merely time of one operation.

1. Preserve and replay historical prototypes v1–v4. Validate certificates; retain failed experiments. Distinguish archived results from new measured results.
2. Establish matched baselines: GMP, PRST, Genefer, GIMPS. Record software versions, hardware, comparable inputs, factor bounds and proof criteria.
3. Explore analytic number theory (RH and prime gaps are not direct prime generators), algebraic families (Mersenne, Proth, generalized Fermat), sieve/root enumeration, transform arithmetic, density heuristics and cost optimization. Select one falsifiable hypothesis per cycle, separate training and held-out workloads.
4. Scale only after correctness and end-to-end cost advantage: 100k, 1M, 10M, 100M digits; then larger targets if measured economics justify them. Distinguish composite, untested, probable prime, proved prime and independently confirmed discovery.
5. Check prior search coverage, assignment and award rules, secure evidence, verify independently, obtain owner approval before announcing a potentially record-eligible result.

Twice daily: read all accessible project history and reports; search fresh primary research; implement and test a new hypothesis; compare the strongest available matched baseline; record inputs, commands, environment, raw results, uncertainty, negative results, and next step. Store reports under reports/ with unique timestamps; never overwrite. No claims of completed tests without actual execution. Use research branches and PRs; no edits to unrelated application files, no automatic merge to main, no unapproved spending.

Reference starting points (verify current conditions on each relevant run):
- https://www.eff.org/awards/coop
- https://www.mersenne.org/legal/
- https://github.com/patnashev/prst
- https://github.com/galloty/genefer22
- Dubner & Gallot, Distribution of generalized Fermat prime numbers, Math. Comp. 71 (2002), DOI 10.1090/S0025-5718-01-01350-3.

No guaranteed discovery date, prize, unlimited GPU access or continuous compute.
