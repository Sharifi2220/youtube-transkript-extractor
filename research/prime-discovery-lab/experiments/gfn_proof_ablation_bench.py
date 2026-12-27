"""Factorial ablation on tiny synthetic GFN workloads. Requires private v4 baseline.
Output aggregates only. Run from lab root with Python 3, SymPy, GMP, cc.
"""
import ctypes as C, pathlib, sys, random, math, statistics, time, json, resource, subprocess
from sympy import isprime
root=pathlib.Path(sys.argv[1]).resolve()
sys.path.insert(0,str(root))
import research as v4
U=C.c_ulong
lib=C.CDLL(str(pathlib.Path(__file__).with_name('proof_ablation.so').resolve()))
lib.ablation_prove.argtypes=[U,C.c_uint,C.c_uint,C.POINTER(U),C.POINTER(U),C.POINTER(C.c_uint),C.POINTER(C.c_uint)]
lib.ablation_prove.restype=C.c_int
cases=[(4,201,140,300),(5,401,140,300),(6,511,140,300),
       (7,601,100,300),(8,251,90,300),(8,521,80,300)]
names=['full_pre','partial_pre','full_reuse','partial_reuse','historic_v4']
def prove(b,n,mode):
    if mode==4:
        r,c=v4.certificate(b,n)
        return r,c,None
    f=(U*64)();w=(U*64)();nf=C.c_uint();lp=C.c_uint()
    r=lib.ablation_prove(b,n,mode,f,w,C.byref(nf),C.byref(lp))
    return r,dict(b=b,n=n,witnesses={str(f[i]):w[i] for i in range(nf.value)}) if r==1 else None,lp.value

def verify(c):
    b,n=c['b'],c['n']; m=b**(1<<n); N=m+1; F=1
    for p,a in c['witnesses'].items():
        p=int(p)
        if p<2 or any(p%d==0 for d in range(2,math.isqrt(p)+1)) or b%p:return False
        k=b; power=1
        while k%p==0:k//=p;power*=p
        F*=power**(1<<n)
        # independent full exponent check, not the C generator's derived check
        if pow(a,m,N)!=1 or math.gcd(pow(a,m//p,N)-1,N)!=1:return False
    return F*F>N and m%F==0

def run(case,mode):
    n,start,count,tmax=case
    t=time.perf_counter();cpu=time.process_time()
    qs=v4.divisors(n,tmax);flags,_=v4.sieve(start,count,n,qs,2)
    s=time.perf_counter()
    outcomes=[];witnesses=0;long_pows=0
    for i,flag in enumerate(flags):
        if not flag:continue
        r,c,lp=prove(2*(start+i),n,mode)
        if lp is not None:long_pows+=lp
        if r==1:
            assert verify(c)
            witnesses+=len(c['witnesses'])
        outcomes.append(r)
    import hashlib
    return dict(wall=time.perf_counter()-t,cpu=time.process_time()-cpu,
                sieve=s-t,tested=len(outcomes),proved=outcomes.count(1),
                composite=outcomes.count(0),unknown=outcomes.count(-1),
                witnesses=witnesses,long_pows=long_pows if mode!=4 else None,
                peak_rss_kib=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,
                outcome_sha256=hashlib.sha256(bytes(x+1 for x in outcomes)).hexdigest())

def main():
    if len(sys.argv)>2:
        print(json.dumps(run(cases[int(sys.argv[2])],int(sys.argv[3]))))
        return
    rng=random.Random(20261227)
    checks=0;prime_count=0;screened=0
    for n,start,count,tmax in cases:
        qs=v4.divisors(n,tmax);flags,_=v4.sieve(start,count,n,qs,2)
        for i in range(count):
            b=2*(start+i);N=b**(1<<n)+1;expected=int(isprime(N))
            assert bool(flags[i])==all(N==q or N%q for q in qs)
            if not flags[i]:assert expected==0;screened+=1
            prime_count+=expected
            for mode in range(5):
                r,c,_=prove(b,n,mode)
                assert r==expected,(n,i,mode,r,expected)
                if r==1:assert verify(c)
                checks+=1
    assert not verify(dict(b=2,n=2,witnesses={}))
    assert not verify(dict(b=2,n=2,witnesses={'2':1}))
    print(json.dumps(dict(validation=checks,inputs=sum(c[2] for c in cases),screened=screened,prime_count=prime_count,mutation_checks=2)),flush=True)
    for idx,case in enumerate(cases):
        rows=[[] for _ in names]
        for rep in range(5):
            order=list(range(5));rng.shuffle(order)
            for mode in order:
                raw=subprocess.check_output([sys.executable,__file__,str(root),str(idx),str(mode)],text=True)
                row=json.loads(raw);rows[mode].append(row)
                assert row['unknown']==0
                assert row['outcome_sha256']==next(r[0]['outcome_sha256'] for r in rows if r)
        med=[statistics.median(r['wall'] for r in rr) for rr in rows]
        print(json.dumps(dict(case=case,names=names,rows=rows,median_s=med,
                 ratios_vs_v4=[med[4]/x for x in med])),flush=True)
if __name__=='__main__':main()
