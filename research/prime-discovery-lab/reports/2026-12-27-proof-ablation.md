# PDL-20261227-01 — controlled GFN proof ablation
Date: 2026-12-27. Verified starting head: 5ded60a3e72a427ff9c4030bf3414ca839938d4a. New C and Python commits: fa48e7ec20191a228836119044f71aa42d799954, aa579eff787f53bdef352ecee391719a915a8f2b.
Previous evidence 2026-12-17 and 2026-12-20 reviewed. Historical ZIP SHA-256 confirmed and 34/34 manifest entries valid. No historical candidate lists or certificates copied to GitHub. All ten PR file texts matched local source (seven differed only by trailing whitespace/newline; two proof sources and last report exact). PR #2 is draft/open, same branch head; connector reports mergeable=false. This research-only addition does not attempt to merge or resolve a main-branch conflict.

## Experiment
Question: Which previous improvement caused the speedup? A 2x2 controlled experiment with descending prime-power order held fixed: use all factors of N-1 or stop at F^2>N; with or without a separate base-2 Fermat precheck. Both modes use y=a^((N-1)/p) mod N and derive the Fermat check y^p mod N. The historical GMP V4 is a fifth, external comparator (different factor ordering and gcd/Fermat check schedule). The new modes are portable research prototypes, not new primality theorems. PRST's upstream usage explicitly permits using all versus approximately half the factors, so partial Pocklington is already implemented externally.

Thresholds recorded after launching the run but BEFORE reading any timing rows (not a formal preregistration): omission of the precheck should reduce median wall time >=10% on >=4/6 workloads at BOTH fixed factorization levels; partial selection should reduce witness count and median wall time >=10% on >=4/6 workloads at BOTH precheck levels; combined partial/no-precheck should beat historical V4 by >=10% on >=5/6 workloads, with no classification/proof discrepancies.

Reproduce from research/prime-discovery-lab, using the owner-accessible historic v4 extracted privately:
```sh
V4=/absolute/private/prime-discovery-lab/versions/prime_v4
(cd "$V4" && cc -O3 -shared -fPIC sieve.c -o sieve.so && cc -O3 -shared -fPIC proof.c -lgmp -o proof.so)
cc -O3 -shared -fPIC experiments/gfn_proof_ablation.c -lgmp -o experiments/proof_ablation.so
python -m unittest discover -s tests -v
python experiments/gfn_proof_ablation_bench.py "$V4"
```
Python 3.12.16; SymPy 1.14.0; GCC 14.2.0; GMP 6.3.0; Intel Xeon Platinum 8573C, x86_64; single process per measurement, no GPU tooling. 3/3 portable tests pass. Six disjoint new tiny synthetic workloads, five shuffled runs per mode, each a fresh subprocess (150 timed runs). Wall/CPU includes q generation, identical historical C Montgomery sieve, GMP proving and independent Python verification (two full Python modular powers per witness, exact factor and gcd checks). Excludes process startup/imports and separate validation sweep; RSS includes imports. No energy metering. Every input independently checked against SymPy and exact sieve mask using Python modular remainder; all 3450 method-input classifications match on 690 inputs, two invalid certs rejected. 401 screened out, 289 survivors tested, 20 mathematically proved and independently software-verified, 269 rejected as composite, no unresolved. These are tiny synthetic numbers, not verified-new primes; no record-scale search.

## Results
Median wall time in seconds (all times on same inputs). Full/partial = factor set; pre = base-2 Fermat precheck; reuse = skip precheck and derive Fermat from witness exponent. Five repetitions each.
| n | candidates | survivors | primes | full/pre | partial/pre | full/reuse | partial/reuse | historic V4 |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|
|4|140|56|10|0.006417|0.005206|0.005617|0.005856|0.005524|
|5|140|51|4|0.009216|0.006349|0.008240|0.007691|0.011001|
|6|140|49|5|0.034742|0.023294|0.033731|0.023765|0.033639|
|7|100|29|0|0.022359|0.021364|0.023507|0.022034|0.021933|
|8|90|57|1|0.369316|0.284491|0.367510|0.282061|0.357720|
|8|80|47|0|0.231198|0.228558|0.233132|0.249054|0.225793|

All gates evaluated; speed thresholds FAILED:
- Removing precheck: >=10% lower median in 2/6 full and 0/6 partial workloads. With partial factors, precheck retained was faster in five of six workloads.
- Partial selection: >=10% lower median in 4/6 with precheck, 2/6 without; witness count reduced 53 -> 28 in both cases. Long exponentiation counts full/pre 380, partial/pre 328, full/reuse 360, partial/reuse 308. Counts alone do not predict runtime.
- Combined method >=10% reduction vs V4 in 3/6, not 5/6. Ratios 0.943, 1.430, 1.416, 0.995, 1.268, 0.907. Two or three regressions depending on noise threshold; worst ~10.3% longer. Zero-prime cases have undefined time/prime and no evidence for benefit. Sum of six median times: V4 0.65561s; partial/pre 0.56926s (13.2% lower, descriptive); partial/reuse 0.59046s (9.94% lower, descriptive). At 20 proofs, descriptive 32.8 vs 28.5 vs 29.5 ms per tested prime occurrence, not per unknown prime. Peak RSS 47,044–47,332 KiB (whole child, including Python imports), similar median RSS ~47,316 KiB in each mode. CPU times and repeated raw values saved privately. No statistical confidence or hardware-independent advantage established.

## Interpretation and route decision
Partial factor selection reduces proof work when primes survive; omitting the precheck is not robust on composite-heavy workloads. Retain the precheck as comparator, no scale escalation. This is a legitimate negative result after last week's favorable sample. Mathematical theorem and optimization already known. PRST documentation confirms partial Pocklington/Morrison, FFT size/safety and Gerbicz checking. Do not equate small generic GMP timing with specialized record-size FFT/NTT. GIMPS has a highly optimized Mersenne search with independently verified Lucas-Lehmer; Proth has an efficient known deterministic test, while GFN offers structured arithmetic and candidates but high proof costs. PrimeGrid actively searches GFN n=22 and n=23, so coverage must be verified before an unknown-prime claim. Continue controlled study, no expensive hardware, registrations or costs. Next: test Jacobi-guided witness choice for dominant powers of 2 (deterministic Pocklington condition, not merely PRP), compare against PRST/Genefer if genuinely executable, retain both precheck policies and benchmark separate prime-rich and composite-heavy workloads. Adaptive root sieve vs C V4 still open.

## Primary sources checked 2026-12-27
- https://www.mersenne.org/primes/press/m136279841.html — announced record 41,024,320 digits; PRP then independent Lucas-Lehmer checks using multiple implementations/hardware.
- https://www.eff.org/awards/coop/rules — first 100M digits USD 150k, first 1B USD 250k, deterministic proof, disclosure and refereed verification; no eligibility claim.
- https://www.mersenne.org/legal/ — conditional USD 3k new Mersenne award and USD 50k GIMPS 100M award, transfer of EFF interest and verification/payout requirements.
- https://www.primegrid.com/ — active GFN n=22 Photon challenge Dec 18–28; n=23 GPU project listed.
- https://github.com/patnashev/prst — factors/all option already uses half vs all; FFT and error-checking options.
- https://github.com/galloty/genefer22 — CPU/OpenCL PRP and slower deterministic test. Specialized executables prst/genefer and nvidia-smi not found on PATH; no runtime comparison. Linked 1975 AMS deterministic test article inaccessible to web reader.
- https://arxiv.org/abs/2203.16341 — formal Pocklington/Lucas-Lehmer; Dubner/Gallot, Math. Comp. 71 (2002), DOI 10.1090/S0025-5718-01-01350-3, author abstract/metadata checked; DOI endpoint inaccessible. No new proof or asymptotic speedup verified.
