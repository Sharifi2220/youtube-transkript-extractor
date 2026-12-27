"""Experimental GFN root sieve; bounded synthetic benchmarks, not prime proofs."""
import json, statistics, time, platform, random
from gfn_screen import screen, small_prime

def roots_screen(n, start, count, tmax):
    if not (1 <= n <= 16 and start >= 2 and start % 2 == 0
            and 1 <= count <= 10000 and 1 <= tmax <= 1000):
        raise ValueError("outside portable baseline bounds")
    e = 1 << n
    qs = [q for t in range(1, tmax+1)
          if small_prime(q := t * (2*e) + 1)]
    factors = {}
    for q in qs:
        # A quadratic nonresidue raised to (q-1)/(2e) has order 2e.
        a = 2
        while pow(a, (q-1)//2, q) != q-1:
            a += 1
        g = pow(a, (q-1)//(2*e), q)
        g2, root = g*g % q, g
        inv2 = (q+1)//2
        for _ in range(e):
            i = (root-start)*inv2 % q
            while i < count:
                b = start+2*i
                if b not in factors:
                    x = b
                    for _ in range(n):
                        if x > (q-1)//x:
                            break
                        x *= x
                    else:
                        if x == q-1:
                            i += q
                            continue
                    factors[b] = q
                i += q
            root = root*g2 % q
    return {"n":n,"start":start,"count":count,"tmax":tmax,
            "tested_factors":len(qs),
            "survivors_unproven":[b for b in range(start,start+2*count,2) if b not in factors],
            "composite_factors":factors}

def main():
    rng = random.Random(20261217)
    cases = [(rng.randint(1,9),2*rng.randint(1,100),rng.randint(1,100),rng.randint(1,70)) for _ in range(120)]
    cases += [(1,2,1,10),(2,2,1,10)]
    for case in cases:
        assert screen(*case) == roots_screen(*case), case
    print(json.dumps({"correctness_cases":len(cases),"python":platform.python_version(),"machine":platform.machine()}))
    for n,start,count,tmax in [(4,2,100,100),(4,2,10000,500),(8,2,100,100),(8,2,10000,500),(12,2,100,100),(12,2,10000,500),(8,2000000000,10000,500)]:
        args=(n,start,count,tmax)
        assert screen(*args)==roots_screen(*args)
        timings=[[],[]]
        for j in range(5):
            for i in ([0,1] if j%2==0 else [1,0]):
                t=time.perf_counter()
                (screen,roots_screen)[i](*args)
                timings[i].append(time.perf_counter()-t)
        med=[statistics.median(v) for v in timings]
        print(json.dumps({"args":args,"baseline_s":timings[0],"roots_s":timings[1],"medians_s":med,"baseline_over_roots":med[0]/med[1]}))
if __name__=="__main__":
    main()
