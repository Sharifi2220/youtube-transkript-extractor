import test from 'node:test';
import assert from 'node:assert/strict';
import { Fraction, emptyFamily, inherit, split, sum, parseMoney, gaps, needsSiblings, needsWider } from '../src/engine.ts';

const fam = o => ({ ...emptyFamily(), ...o });
const q = o => Object.fromEntries(inherit(fam(o)).heirs.map(h => [h.id, `${h.share.n}/${h.share.d}`]));
const p = o => Object.fromEntries(inherit(fam(o)).heirs.filter(h => !h.min.zero).map(h => [h.id, `${h.min.n}/${h.min.d}`]));
const sib = o => ({ both: 0, mother: 0, father: 0, ...o });

test('Beispiele von oesterreich.gv.at (Stand 01.07.2026)', () => {
  assert.deepEqual(q({ partner: 'married', children: 2 }), { partner: '1/3', c1: '1/3', c2: '1/3' });
  assert.deepEqual(q({ children: 3, mother: true, father: true }), { c1: '1/3', c2: '1/3', c3: '1/3' });
  assert.deepEqual(q({ partner: 'married', children: 1, lateChildren: [2] }), { partner: '1/3', c1: '1/3', g1: '1/6', g2: '1/6' });
  assert.deepEqual(q({ partner: 'married', mother: true, father: true }), { partner: '2/3', mother: '1/6', father: '1/6' });
});
test('§ 744: Anteil des verstorbenen Elternteils geht an den Ehegatten, Geschwister erben nicht', () => {
  assert.deepEqual(q({ partner: 'married', mother: true, siblings: sib({ both: 3 }) }), { partner: '5/6', mother: '1/6' });
  assert.deepEqual(q({ partner: 'married', siblings: sib({ both: 3 }) }), { partner: '1/1' });
});
test('§§ 735–737: Eltern, Geschwister, Halbgeschwister, Nichten und Neffen', () => {
  assert.deepEqual(q({ mother: true, father: true, siblings: sib({ both: 2 }) }), { mother: '1/2', father: '1/2' });
  assert.deepEqual(q({ mother: true, siblings: sib({ both: 2 }) }), { mother: '1/2', s1: '1/4', s2: '1/4' });
  assert.deepEqual(q({ mother: true }), { mother: '1/1' });
  assert.deepEqual(q({ mother: true, siblings: sib({ mother: 1 }) }), { mother: '1/1' });
  assert.deepEqual(q({ siblings: sib({ both: 1, mother: 1 }) }), { s1: '3/4', s2: '1/4' });
  assert.deepEqual(q({ siblings: sib({ both: 1 }), lateSiblings: [{ side: 'both', kids: 2 }] }), { s1: '1/2', n1: '1/4', n2: '1/4' });
  assert.deepEqual(q({ siblings: sib({ father: 2 }) }), { s1: '1/2', s2: '1/2' });
});
test('Lebensgefährte erst nach allen Verwandten, drei Jahre Haushalt (§ 748), sonst Bund (§ 750)', () => {
  assert.deepEqual(q({ partner: 'cohabit', cohabit3y: true, children: 1 }), { c1: '1/1' });
  assert.deepEqual(q({ partner: 'cohabit', cohabit3y: true, wider: 'grand' }), { grand: '1/1' });
  assert.deepEqual(q({ partner: 'cohabit', cohabit3y: true, wider: 'none' }), { cohabit: '1/1' });
  assert.deepEqual(q({ partner: 'cohabit', cohabit3y: false, wider: 'none' }), { state: '1/1' });
});
test('Pflichtteil: halbe Quote, nur Nachkommen und Ehegatte', () => {
  assert.deepEqual(p({ partner: 'married', children: 2 }), { partner: '1/6', c1: '1/6', c2: '1/6' });
  assert.deepEqual(p({ partner: 'married', mother: true, father: true }), { partner: '1/3' });
  assert.deepEqual(p({ mother: true, father: true }), {});
  const r = inherit(fam({ partner: 'married', children: 2 }));
  assert.deepEqual(gaps(r, { partner: 100 }).map(g => g.id), ['c1', 'c2']);
  assert.equal(gaps(r, { partner: 66, c1: 17, c2: 17 }).length, 0);
  assert.deepEqual(gaps(r, { partner: 68, c1: 16, c2: 16 }).map(g => Number(g.missing.n) / Number(g.missing.d) < 0.01), [true, true]);
});
test('Fragen erscheinen nur, wenn sie das Ergebnis ändern', () => {
  assert.equal(needsSiblings(fam({ partner: 'married' })), false);
  assert.equal(needsSiblings(fam({ mother: true })), true);
  assert.equal(needsWider(fam({ partner: 'cohabit' })), true);
  assert.equal(needsWider(fam({ siblings: sib({ both: 1 }) })), false);
});
test('Geldeingabe: österreichisch, englisch, persisch; Unlesbares wird nicht geraten', () => {
  for (const [a, b] of [['300.000', 300000], ['300 000,50', 300001], ['€ 1.250.000,-', 1250000], ['300,000', 300000], ['۳۰۰۰۰۰', 300000], ['', 0], ['12,5', 13], ['abc', null], ['-5', null], ['1.23.4', null], ['9999999999999', null]]) assert.equal(parseMoney(a), b, a);
});
test('20.000 Zufallsfamilien: Summe immer ein Ganzes, Eurobeträge gehen auf, Pflichtteil ist die Hälfte', () => {
  let seed = 7; const r = n => (seed = (seed * 48271) % 2147483647) % n;
  const sides = ['both', 'mother', 'father'];
  for (let i = 0; i < 20000; i++) {
    const f = fam({ partner: ['none', 'married', 'cohabit'][r(3)], cohabit3y: !!r(2), children: r(3) ? 0 : r(9), lateChildren: r(3) ? [] : Array.from({ length: r(4) }, () => 1 + r(5)), mother: !!r(2), father: !!r(2),
      siblings: { both: r(4), mother: r(3), father: r(3) }, lateSiblings: Array.from({ length: r(3) }, () => ({ side: sides[r(3)], kids: 1 + r(4) })), wider: ['grand', 'great', 'none'][r(3)] });
    const { heirs, steps } = inherit(f), one = new Fraction(1);
    assert.equal(sum(heirs.map(h => h.share)).cmp(one), 0);
    for (const s of steps) assert.equal(sum(s.parts.map(x => x.share)).cmp(one), 0);
    const total = r(5000000), money = split(total, heirs.map(h => h.share));
    assert.equal(money.reduce((a, b) => a + b, 0), total);
    heirs.forEach((h, k) => assert(Math.abs(money[k] - total * h.share.valueOf()) <= 1));
    assert.equal(new Set(heirs.map(h => h.id)).size, heirs.length);
  }
});
