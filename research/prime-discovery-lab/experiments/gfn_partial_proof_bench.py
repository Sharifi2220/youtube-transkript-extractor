"""Reproduce synthetic proof comparison using private, verified historic v4.
Only aggregate results are emitted. Requires GMP, cc, Python and SymPy.
"""
import ctypes as C, pathlib, sys, random, math, statistics, time, json, resource
from sympy import isprime
root=pathlib.Path(sys.argv[1]).resolve()
sys.path.insert(0,str(root))
import research as v4
U=C.c_ulong
lib=C.CDLL(str(pathlib.Path(__file__).with_name('partial_proof.so').resolve()))
lib.partial_prove.argtypes=[U,C.c_uint,C.POINTER(U),C.POINTER(U),C.POINTER(C.c_uint)]
lib.partial_prove.restype=C.c_int

def prove(b,n):
    f=(U*64)();w=(U*64)();nf=C.c_uint()
    r=lib.partial_prove(b,n,f,w,C.byref(nf))
    return r,dict(b=b,n=n,witnesses={str(f[i]):w[i] for i in range(nf.value)}) if r==1 else None

def independent_verify(c):
    b,n=c['b'],c['n']; m=b**(1<<n); N=m+1; F=1
    for p,a in c['witnesses'].items():
        p=int(p)
        if p<2 or any(p%d==0 for d in range(2,math.isqrt(p)+1)) or b%p: return False
        k=b; power=1
        while k%p==0: k//=p;power*=p
        F*=power**(1<<n)
        y=pow(a,m//p,N)
        if pow(y,p,N)!=1 or math.gcd(y-1,N)!=1: return False
    return F*F>N and m%F==0

def run(case, method):
    n,start,count,tmax=case
    t=time.perf_counter(); cpu=time.process_time()
    qs=v4.divisors(n,tmax); flags,_=v4.sieve(start,count,n,qs,2)
    s=time.perf_counter()
    outcomes=[]; witnesses=0
    for i,flag in enumerate(flags):
        if not flag:continue
        b=2*(start+i); r,c=method(b,n)
        if r==1:
            assert independent_verify(c)
            witnesses+=len(c['witnesses'])
        outcomes.append(r)
    return dict(wall=time.perf_counter()-t,cpu=time.process_time()-cpu,
                sieve=s-t, tested=len(outcomes),proved=outcomes.count(1),
                composite=outcomes.count(0),unknown=outcomes.count(-1),
                witnesses=witnesses),outcomes

def main():
    rng=random.Random(20261220)
    # Fixed disjoint held-out synthetic intervals; no prize-size candidates.
    cases=[(4,1,160,300),(5,151,160,300),(6,271,160,300),
           (7,419,100,300),(8,1,150,300),(8,730,70,300)]
    checks=0
    for n,start,count,tmax in cases:
        for i in range(count):
            b=2*(start+i); N=b**(1<<n)+1
            r,c=prove(b,n)
            old,oc=v4.certificate(b,n)
            assert r==old and r!=-1, (n,i,r,old)
            assert (r==1)==bool(isprime(N))
            if r==1:
                assert independent_verify(c) and independent_verify(oc)
            checks+=1
    # Mutated certificate must fail: empty witness set and witness 1.
    assert not independent_verify(dict(b=2,n=2,witnesses={}))
    assert not independent_verify(dict(b=2,n=2,witnesses={'2':1}))
    print(json.dumps(dict(validation=checks,mutation_checks=2)),flush=True)
    for case in cases:
        rows=[[],[]]; ref=None
        for rep in range(5):
            order=[0,1];rng.shuffle(order)
            for i in order:
                row,outcome=run(case,[v4.certificate,prove][i])
                assert ref is None or ref==outcome
                ref=outcome;rows[i].append(row)
        med=[statistics.median(r['wall'] for r in rr) for rr in rows]
        print(json.dumps(dict(case=case,baseline=rows[0],partial=rows[1],median_s=med,
                 speedup=med[0]/med[1],peak_rss_kib=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss)),flush=True)
if __name__=='__main__':main()
