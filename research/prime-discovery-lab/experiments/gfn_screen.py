"""Portable exact generalized Fermat pre-sieve (not a primality test)."""
import argparse
import json
from math import isqrt


def small_prime(q):
    if q < 2:
        return False
    if q % 2 == 0:
        return q == 2
    return all(q % d for d in range(3, isqrt(q) + 1, 2))


def screen(n, start, count, tmax):
    """Return even bases b with no proper prime factor in tested progression.
    For N=b^(2^n)+1, every odd prime factor q is 1 mod 2^(n+1).
    start is the first even base; tmax is the finite progression bound.
    """
    if not (1 <= n <= 16 and start >= 2 and start % 2 == 0
            and 1 <= count <= 10000 and 1 <= tmax <= 1000):
        raise ValueError("outside portable baseline bounds")
    e = 1 << n
    qs = [q for t in range(1, tmax+1)
          if small_prime(q := t * (2*e) + 1)]
    survivors = []
    factors = {}
    for b in range(start, start+2*count, 2):
        for q in qs:
            if pow(b, e, q) != q-1:
                continue
            # Exclude q=N: bounded multiplication avoids huge integers.
            x = b
            for _ in range(n):
                if x > (q-1)//x:
                    break
                x *= x
            else:
                if x == q-1:
                    continue
            factors[b] = q
            break
        else:
            survivors.append(b)
    return {"n": n, "start": start, "count": count, "tmax": tmax,
            "tested_factors": len(qs), "survivors_unproven": survivors,
            "composite_factors": factors}


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    for key, default in [("n", 8), ("start", 2), ("count", 100), ("tmax", 100)]:
        p.add_argument("--"+key, type=int, default=default)
    print(json.dumps(screen(**vars(p.parse_args())), indent=2))
