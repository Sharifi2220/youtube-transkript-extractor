/* Bounded synthetic GFN proof prototype, GMP. Pocklington with F > sqrt(N).
 * Returns 1 with sufficient prime-power witnesses, 0 composite, -1 unresolved.
 * Caller must independently verify certificate. No candidate discovery claims. */
#include <gmp.h>
#include <stdint.h>
int ablation_prove(unsigned long b, unsigned n, unsigned mode, unsigned long *fac,
                  unsigned long *wit, unsigned *nf, unsigned *long_pows) {
    if (mode>3 || b<2 || b>20000000 || b%2 || n<1 || n>13) return -1;
    unsigned long p[32], powers[32], k=b;
    unsigned len=0;
    for(unsigned long d=2;d<=k/d;d++) if(k%d==0){
        unsigned long v=1; do { k/=d; v*=d; } while(k%d==0);
        p[len]=d; powers[len++]=v;
    }
    if(k>1){p[len]=k; powers[len++]=k;}
    for(unsigned i=0;i<len;i++) for(unsigned j=i+1;j<len;j++)
        if(powers[j]>powers[i]){
            unsigned long t=p[i];p[i]=p[j];p[j]=t;
            t=powers[i];powers[i]=powers[j];powers[j]=t;
        }
    mpz_t N,M,x,a,e,y,g;
    mpz_inits(N,M,x,a,e,y,g,NULL);
    mpz_set_ui(M,b); for(unsigned i=0;i<n;i++) mpz_mul(M,M,M);
    mpz_add_ui(N,M,1);
    unsigned long f=1; int out=-1; *nf=0; *long_pows=0;
    /* bit 0: partial factorization; bit 1: omit separate base-2 Fermat precheck. */
    if (!(mode & 2)) {
        mpz_set_ui(a,2); mpz_powm(x,a,M,N); ++*long_pows;
        if(mpz_cmp_ui(x,1)){out=0;goto done;}
    }
    for(unsigned i=0;i<len;i++){
        mpz_divexact_ui(e,M,p[i]);
        int found=0;
        for(unsigned long z=2;z<=100;z++){
            mpz_set_ui(a,z);
            /* One full Fermat check, derived from the partial exponent. */
            mpz_powm(y,a,e,N); ++*long_pows;
            mpz_powm_ui(x,y,p[i],N);
            if(mpz_cmp_ui(x,1)){out=0;goto done;}
            mpz_sub_ui(g,y,1); mpz_gcd(g,g,N);
            if(mpz_cmp_ui(g,1)==0){fac[*nf]=p[i];wit[*nf]=z; ++*nf;found=1;break;}
            if(mpz_cmp(g,N)!=0){out=0;goto done;}
        }
        if(!found)goto done;
        f*=powers[i];
        /* If f^2>b then F=f^(2^n) has F^2>N for integer b>=2. */
        if((mode & 1) && f>b/f){out=1;goto done;}
    }
    out=1;
done:
    mpz_clears(N,M,x,a,e,y,g,NULL);return out;
}
