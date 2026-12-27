# PDL-20261220-01 — partial Pocklington for GFN
Date: 2026-12-20. Prior verified PR #2 head 3708db7a255bd553a8a899ddfcfcbda0e4f73a3f. Code commits 23212013f3f7ffdf28288c8fba9baa04df1a1fd3 and 065b945d69eb482b181c6b6c18b229f2fe5f951f.

Hypothesis: on fixed small synthetic GFN intervals, selecting sufficient prime powers of N-1 instead of all of them and eliminating redundant full Fermat exponentiation reduces median measured sieve + proof + independent verification time by at least 15% in all six workloads without classification or certificate failure. The underlying theorem is known, not a novelty claim. For N=b^(2^n)+1, let f be a product of complete prime powers dividing b. If f^2>b then F=f^(2^n) divides N-1 and F^2>N. For each distinct p dividing F, calculate y=a^((N-1)/p) mod N and check y^p=1 mod N and gcd(y-1,N)=1. Pocklington yields primality. The independent Python verifier checks the prime factors by trial division, exact F, both modular conditions, and F^2>N. The generator greedily selects largest prime powers, caps witnesses at 100, and returns unresolved if none is found. Fermat failure or nontrivial gcd is compositeness evidence. Baseline: historic v4 GMP full-factor proof with its historical C Montgomery sieve (mode 2); both pipelines use the same sieve and same independent verifier. The combined changes are not separately ablated.

Historical archive SHA-256 and 34/34 manifest entries verified; v4 selftest 940 checks PASS, archived certificate independently verified by historical Python verifier. Archived v4 timings showed factor caching loses on some narrow intervals; 2026-12-17 root sieve also regressed for narrow n=12. Adaptive sieve and specialized C/GPU sieve comparison remain open; chose the proof stage to measure the actual objective rather than another sieve-only gain.

Reproduce from repository research/prime-discovery-lab, with owner-accessible historic v4 extracted into a private directory (archive not published):
```sh
python -m unittest discover -s tests -v
V4=/absolute/private/prime-discovery-lab/versions/prime_v4
(cd "$V4" && cc -O3 -shared -fPIC sieve.c -o sieve.so && cc -O3 -shared -fPIC proof.c -lgmp -o proof.so && python research.py selftest && python research.py verify certificate.json)
cc -O3 -shared -fPIC experiments/gfn_partial_proof.c -lgmp -o experiments/partial_proof.so
python experiments/gfn_partial_proof_bench.py "$V4"
```
Python 3.12.16, GCC 14.2.0, GMP 6.3.0, SymPy 1.14.0, AMD EPYC 9V74 x86_64, single process, CPU only. Existing baseline tests 3/3 PASS. Independent classification comparison across all 800 inputs matched v4 and SymPy; certificates independently verified and two malformed certs rejected. Six disjoint small synthetic workloads, five shuffled repetitions per method per case, same input and q bound, no unresolved cases. Small known-range primes, no novelty checked. Wall times include divisor generation, C sieve, GMP proving and Python verification, exclude process setup, separate validation and file I/O.

n | Candidates | Tested | Proved | v4 median (s) | partial median (s) | ratio
---|---:|---:|---:|---:|---:|---:
4 |160|73|14|0.001178|0.000824|1.430
5 |160|71|10|0.004469|0.002619|1.707
6 |160|66|3|0.010304|0.007901|1.304
7 |100|29|1|0.035284|0.025319|1.394
8 |150|107|1|0.231033|0.191397|1.207
8 |70|53|2|0.518812|0.365440|1.420

Hypothesis passed on this fixed tiny sample (17.2–41.4% shorter median wall times); 31 certified occurrences across intervals, 399 survivors tested and 368 rejected; historical proof included 72 witnesses vs 35 in partial proof. Whole-process cumulative peak RSS 45,972 KiB, not per-method memory; CPU time recorded privately. No joules measured; no costs incurred. Raw aggregate repetitions recorded privately in dated evidence. No new or record prime, independent machine run, specialized engine comparison, robust scaling or award eligibility demonstrated. GMP generic modular exponentiation is not comparable to specialized FFT/NTT at record sizes. Genefer and PRST not installed; GPU tooling unavailable. No large search performed.

Primary sources checked 2026-12-20:
- https://www.mersenne.org/primes/press/m136279841.html — announced record 41,024,320 digits.
- https://www.eff.org/awards/coop and https://www.eff.org/awards/coop/rules — awards for first 100M and 1B digit primes, deterministic reproducible proof, peer-reviewed validation/full disclosure; no algorithm-only reward.
- https://www.mersenne.org/legal/ — conditional GIMPS participant awards, independent verification and assignment of EFF interest to GIMPS.
- https://www.primegrid.com/ — Dec 15 GFN n=22 challenge announcement (Dec 18–28); active distributed specialized search.
- https://github.com/galloty/genefer22 (CPU/OpenCL Fermat testing and deterministic option); https://github.com/galloty/genefer20 (deprecated GPU version; points to v26, direct v26 page not accessible in this run); https://github.com/patnashev/prst.
- https://arxiv.org/abs/2203.16341 (formal Pocklington/Lucas-Lehmer); Dubner & Gallot, Math. Comp. 71 (2002), DOI 10.1090/S0025-5718-01-01350-3, bibliographic cross-check, original full text not retrieved.

Next: ablation of partial factor selection vs eliminated redundant modular powering; repeat independent held-out CPU workloads with per-process memory and specialist PRST/Genefer proof/check where available, then consider modest increase only if benefit persists. Compare adaptive root sieve against historical V4 separately. Do not extrapolate to record-size GFN or choose a paid resource.
