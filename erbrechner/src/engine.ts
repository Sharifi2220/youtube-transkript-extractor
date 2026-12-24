/* ErbFlow 2.0 – Rechenkern. Reine Funktionen, keine Oberfläche, kein Netz, kein Speicher.
   Recht: Österreich, ABGB in der Fassung seit 01.01.2017 (BGBl. I Nr. 87/2015).
   §§ 731–741 Verwandte · § 744 Ehegatte · § 748 Lebensgefährte · § 750 Bund · §§ 757–759 Pflichtteil */

export type Partner = 'none' | 'married' | 'cohabit';
export type Side = 'both' | 'mother' | 'father';
export interface Family {
  partner: Partner;
  cohabit3y: boolean;
  children: number;
  /** Verstorbene Kinder mit eigenen Kindern: je Eintrag die Zahl dieser Enkelkinder. */
  lateChildren: number[];
  mother: boolean;
  father: boolean;
  siblings: { both: number; mother: number; father: number };
  lateSiblings: { side: Side; kids: number }[];
  /** Nur gefragt, wenn sonst niemand erbt. */
  wider: 'grand' | 'great' | 'none' | null;
}
export type Role = 'partner' | 'child' | 'grandchild' | 'mother' | 'father' | 'sibling' | 'nephew' | 'grand' | 'great' | 'cohabit' | 'state' | 'other';
export interface Heir { id: string; role: Role; no: number; parent?: string; share: Fraction; min: Fraction }
export interface Step { key: 'spouse13' | 'spouse23' | 'spouse56' | 'spouseAll' | 'stems' | 'stemsRest' | 'late' | 'parents' | 'halves' | 'oneSide' | 'grand' | 'great' | 'cohabit' | 'state' | 'childrenOnly'; parts: { ids: string[]; share: Fraction }[] }
export interface Result { heirs: Heir[]; steps: Step[]; line: 0 | 1 | 2 | 3 | 4 }

/* ---------- Exakte Brüche ---------- */
export class Fraction {
  readonly n: bigint; readonly d: bigint;
  constructor(n: bigint | number, d: bigint | number = 1n) {
    let a = BigInt(n), b = BigInt(d);
    if (b === 0n) throw new RangeError('Nenner 0');
    if (b < 0n) { a = -a; b = -b; }
    let x = a < 0n ? -a : a, y = b;
    while (y) [x, y] = [y, x % y];
    x ||= 1n;
    this.n = a / x; this.d = b / x;
  }
  add(o: Fraction) { return new Fraction(this.n * o.d + o.n * this.d, this.d * o.d); }
  sub(o: Fraction) { return new Fraction(this.n * o.d - o.n * this.d, this.d * o.d); }
  div(k: number) { return new Fraction(this.n, this.d * BigInt(k)); }
  cmp(o: Fraction) { const v = this.n * o.d - o.n * this.d; return v < 0n ? -1 : v > 0n ? 1 : 0; }
  get zero() { return this.n === 0n; }
  valueOf() { return Number(this.n) / Number(this.d); }
}
const ZERO = new Fraction(0), ONE = new Fraction(1);
export const sum = (list: Fraction[]) => list.reduce((a, b) => a.add(b), ZERO);

/* ---------- Welche Fragen sind nötig? ---------- */
export const hasDescendants = (f: Family) => f.children + f.lateChildren.length > 0;
export const needsParents = (f: Family) => !hasDescendants(f);
export const needsSiblings = (f: Family) => needsParents(f) && f.partner !== 'married' && !(f.mother && f.father);
const siblingCount = (f: Family) => f.siblings.both + f.siblings.mother + f.siblings.father + f.lateSiblings.length;
export const needsWider = (f: Family) => needsSiblings(f) && !f.mother && !f.father && siblingCount(f) === 0;

export const emptyFamily = (): Family => ({
  partner: 'none', cohabit3y: false, children: 0, lateChildren: [], mother: false, father: false,
  siblings: { both: 0, mother: 0, father: 0 }, lateSiblings: [], wider: null,
});

/* ---------- Gesetzliche Erbfolge ---------- */
export function inherit(f: Family): Result {
  const heirs: Heir[] = [], steps: Step[] = [];
  const give = (id: string, role: Role, no: number, share: Fraction, parent?: string) => {
    const known = heirs.find(h => h.id === id);
    if (known) known.share = known.share.add(share);
    else heirs.push({ id, role, no, parent, share, min: ZERO });
  };
  const finish = (line: Result['line']): Result => {
    // Pflichtteil: nur Nachkommen und Ehegatte, jeweils die Hälfte der gesetzlichen Quote (§§ 757, 759)
    for (const h of heirs) if (h.role === 'partner' || h.role === 'child' || h.role === 'grandchild') h.min = h.share.div(2);
    return { heirs, steps, line };
  };
  const married = f.partner === 'married';

  // 1. Linie: Nachkommen nach Stämmen (§§ 732–734), Ehegatte daneben ein Drittel (§ 744)
  if (hasDescendants(f)) {
    const pool = married ? new Fraction(2, 3) : ONE;
    if (married) give('partner', 'partner', 1, new Fraction(1, 3));
    const stems = f.children + f.lateChildren.length, each = pool.div(stems);
    const stemIds: string[][] = [];
    for (let i = 1; i <= f.children; i++) { give(`c${i}`, 'child', i, each); stemIds.push([`c${i}`]); }
    let no = 0;
    f.lateChildren.forEach((kids, s) => {
      const ids: string[] = [];
      for (let k = 0; k < kids; k++) { const id = `g${++no}`; give(id, 'grandchild', no, each.div(kids), `lc${s + 1}`); ids.push(id); }
      stemIds.push(ids);
    });
    const all = stemIds.flat();
    if (married) steps.push({ key: 'spouse13', parts: [{ ids: ['partner'], share: new Fraction(1, 3) }, { ids: all, share: pool }] });
    const lead = married ? [{ ids: ['partner'], share: new Fraction(1, 3) }] : [];
    if (stems > 1 || !married) steps.push({ key: married ? 'stemsRest' : 'stems', parts: [...lead, ...stemIds.map(ids => ({ ids, share: each }))] });
    if (stemIds.some(ids => ids.length > 1)) steps.push({ key: 'late', parts: heirs.map(h => ({ ids: [h.id], share: h.share })) });
    return finish(1);
  }

  // Ehegatte ohne Nachkommen (§ 744): zwei Drittel neben Eltern; Anteil eines verstorbenen Elternteils kommt dazu
  if (married) {
    const alive = (['mother', 'father'] as const).filter(p => f[p]);
    const sixth = new Fraction(1, 6);
    const mine = ONE.sub(new Fraction(alive.length, 6));
    give('partner', 'partner', 1, mine);
    alive.forEach(p => give(p, p, 1, sixth));
    steps.push({ key: alive.length === 2 ? 'spouse23' : alive.length === 1 ? 'spouse56' : 'spouseAll', parts: heirs.map(h => ({ ids: [h.id], share: h.share })) });
    return finish(alive.length ? 2 : 0);
  }

  // 2. Linie: Eltern, für einen verstorbenen Elternteil dessen Nachkommen (§§ 735–737)
  type Stem = { ids: string[]; role: Role; nos: number[]; parent?: string; side: Side };
  const stems: Stem[] = [];
  let no = 0;
  for (const side of ['both', 'mother', 'father'] as const)
    for (let i = 0; i < f.siblings[side]; i++) { no++; stems.push({ ids: [`s${no}`], role: 'sibling', nos: [no], side }); }
  let nn = 0;
  f.lateSiblings.forEach((l, i) => {
    const nos = Array.from({ length: l.kids }, () => ++nn);
    stems.push({ ids: nos.map(x => `n${x}`), role: 'nephew', nos, parent: `ls${i + 1}`, side: l.side });
  });
  const branch = (p: 'mother' | 'father') => stems.filter(s => s.side === 'both' || s.side === p);
  const has = (p: 'mother' | 'father') => f[p] || branch(p).length > 0;
  if (has('mother') || has('father')) {
    const half = new Fraction(1, 2);
    const parts: { ids: string[]; share: Fraction }[] = [];
    for (const p of ['mother', 'father'] as const) {
      if (!has(p)) continue;
      const pot = has('mother') && has('father') ? half : ONE;
      if (f[p]) { give(p, p, 1, pot); parts.push({ ids: [p], share: pot }); continue; }
      const list = branch(p);
      for (const s of list) s.ids.forEach((id, i) => give(id, s.role, s.nos[i], pot.div(list.length).div(s.ids.length), s.parent));
      parts.push({ ids: list.flatMap(s => s.ids), share: pot });
    }
    steps.push({ key: f.mother && f.father ? 'parents' : parts.length === 2 ? 'halves' : 'oneSide', parts });
    if (!(f.mother && f.father) && heirs.length > 1) steps.push({ key: 'late', parts: heirs.map(h => ({ ids: [h.id], share: h.share })) });
    return finish(2);
  }

  // 3. und 4. Linie als Gruppe, dann Lebensgefährte (§ 748), zuletzt der Bund (§ 750)
  const only = (role: 'grand' | 'great' | 'cohabit' | 'state', line: Result['line']) => {
    give(role, role, 1, ONE);
    steps.push({ key: role, parts: [{ ids: [role], share: ONE }] });
    return finish(line);
  };
  if (f.wider === 'grand') return only('grand', 3);
  if (f.wider === 'great') return only('great', 4);
  return f.partner === 'cohabit' && f.cohabit3y ? only('cohabit', 0) : only('state', 0);
}

/* ---------- Geld ---------- */
/** Teilt ganze Euro so auf, dass die Summe exakt stimmt (größter Rest zuerst). */
export function split(total: number, shares: Fraction[]): number[] {
  if (!Number.isSafeInteger(total) || total < 0) throw new RangeError('Betrag');
  const T = BigInt(total);
  const base = shares.map(s => (T * s.n) / s.d);
  const target = shares.length && sum(shares).cmp(ONE) === 0 ? T : base.reduce((a, b) => a + b, 0n);
  let rest = Number(target - base.reduce((a, b) => a + b, 0n));
  const order = shares.map((s, i) => ({ i, r: new Fraction((T * s.n) % s.d, s.d) })).sort((a, b) => b.r.cmp(a.r) || a.i - b.i);
  for (const o of order) { if (rest <= 0) break; base[o.i] += 1n; rest--; }
  return base.map(Number);
}

/** Liest Beträge wie „300.000“, „300 000,50“ oder „۳۰۰۰۰۰“. null = nicht lesbar. */
export function parseMoney(raw: string): number | null {
  const s = raw.replace(/[۰-۹]/g, c => String(c.charCodeAt(0) - 0x6f0)).replace(/[٠-٩]/g, c => String(c.charCodeAt(0) - 0x660))
    .replace(/[€\s'’\u00a0\u202f\u200e\u200f]|euro?/gi, '').replace(/[٬،]/g, '.').replace(/٫/g, ',');
  if (!s) return 0;
  const m = s.match(/^(\d{1,3}(?:[.,]\d{3})+|\d+)(?:[.,](\d{1,2}|-))?$/);
  if (!m) return null;
  const v = Math.round(Number(m[1].replace(/[.,]/g, '') + '.' + (m[2] && m[2] !== '-' ? m[2] : '0')));
  return v <= 1e12 ? v : null;
}

/* ---------- Eigene Verteilung ---------- */
export interface Gap { id: string; missing: Fraction; min: Fraction }
/** Wer bekommt weniger als den Pflichtteil? percent in ganzen Prozent. */
export function gaps(result: Result, percent: Record<string, number>): Gap[] {
  return result.heirs.filter(h => !h.min.zero).map(h => ({ id: h.id, min: h.min, missing: h.min.sub(new Fraction(percent[h.id] ?? 0, 100)) })).filter(g => g.missing.cmp(ZERO) > 0);
}
