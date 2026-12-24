/* ErbFlow 2.0 – Oberfläche. Eine Frage je Bildschirm; alles bleibt im Arbeitsspeicher dieses Fensters. */
import { emptyFamily, Fraction, gaps, hasDescendants, inherit, needsParents, needsSiblings, needsWider, parseMoney, split, type Family, type Heir, type Result, type Role } from './engine';
import { dicts, type Dict, type Lang } from './i18n';
import { people as peopleText } from './people';
import { avatar, riverSvg, treeSvg, type Look, type Person, type Tree, type Unit } from './pictures';

type Screen = 'start' | 'partner' | 'children' | 'parents' | 'siblings' | 'wider' | 'money' | 'result';
interface Money { home: string; own: number; cash: string; other: string; debt: string }
interface State { screen: Screen; mode: 0 | 1; f: Family; answered: Partial<Record<Screen, boolean>>; money: Money; amount: number | null; names: Record<string, string>; view: 'law' | 'wish'; wish: Record<string, number> | null; extra: string[]; big: boolean; lang: Lang;
  sex: Record<string, Look>; touched: string[]; ask: { late: boolean; half: boolean; lateSib: boolean }; undo: { text: string; back: Partial<State> } | null }

const fresh = (lang: Lang, big = false): State => ({ screen: 'start', mode: 0, f: emptyFamily(), answered: {}, money: { home: '', own: 1, cash: '', other: '', debt: '' }, amount: null, names: {}, view: 'law', wish: null, extra: [], big, lang, sex: {}, touched: [], ask: { late: false, half: false, lateSib: false }, undo: null });
let s = fresh('de');
let t: Dict = dicts.de;
let root: HTMLElement;
let printing = false;
const P = () => peopleText[s.lang];
/** Für die Rechnung zählen Verstorbene nur, wenn sie eigene Kinder haben. */
const fam = (): Family => ({ ...s.f, lateChildren: s.f.lateChildren.filter(n => n > 0), lateSiblings: s.f.lateSiblings.filter(l => l.kids > 0) });

/* ---------- Hilfen ---------- */
const esc = (v: string) => v.replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`);
const fill = (text: string, v: Record<string, string>) => text.replace(/\{(\w+)\}/g, (_, k) => v[k] ?? '');
const num = (n: number) => n.toLocaleString(t.locale);
const euro = (n: number) => t.dir === 'rtl' ? `${num(n)} یورو` : s.lang === 'de' ? `€\u00a0${num(n).replace(/\u00a0/g, '.')}` : `€${num(n)}`;
const pct = (x: number) => (x / 100).toLocaleString(t.locale, { style: 'percent', maximumFractionDigits: 1 });
const share = (f: Fraction) => pct(f.valueOf() * 100);
const COLORS = ['#963327', '#23645E', '#70501A', '#57466F', '#37586B', '#405A44', '#7A3E5D', '#8A4B14'];
const single: Role[] = ['partner', 'mother', 'father', 'grand', 'great', 'cohabit', 'state'];
const range = (prefix: string, n: number) => Array.from({ length: n }, (_, i) => `${prefix}${i + 1}`);
const total = (list: number[]) => list.reduce((a, b) => a + b, 0);
const sibCount = () => s.f.siblings.both + s.f.siblings.mother + s.f.siblings.father;
/** Alle Personen einer Rolle, in der Reihenfolge des Baums. */
const mates = (role: Role): string[] => role === 'child' ? [...range('c', s.f.children), ...range('lc', s.f.lateChildren.length)] : role === 'grandchild' ? range('g', total(s.f.lateChildren)) : role === 'sibling' ? [...range('s', sibCount()), ...range('ls', s.f.lateSiblings.length)] : role === 'nephew' ? range('n', total(s.f.lateSiblings.map(l => l.kids))) : [];
/** „Tochter“, „Sohn 2“ oder „Kind 3“: eine Nummer nur, wenn sie zum Unterscheiden nötig ist. */
function roleName(id: string, role: Role, no: number): string {
  const sex = s.sex[id], pair = P().sex[role as 'child'], list = mates(role);
  if (sex && sex !== 'x' && pair) { const same = list.filter(x => s.sex[x] === sex), word = pair[sex === 'f' ? 0 : 1]; return same.length > 1 ? t.numbered(word, same.indexOf(id) + 1) : word; }
  return single.includes(role) || list.length === 1 ? t.role[role] : t.numbered(t.role[role], list.length ? list.indexOf(id) + 1 : no);
}
const label = (h: { id: string; role: Role; no: number }) => s.names[h.id]?.trim() || roleName(h.id, h.role, h.no);
const color = (id: string, order: string[]) => id === 'partner' || id === 'cohabit' ? '#245A91' : COLORS[order.filter(x => x !== 'partner' && x !== 'cohabit').indexOf(id) % COLORS.length] ?? '#4F5962';
const order = (): Screen[] => {
  const list: Screen[] = ['partner', 'children'];
  if (needsParents(fam())) list.push('parents');
  if (needsSiblings(fam())) list.push('siblings');
  if (needsWider(fam())) list.push('wider');
  return [...list, 'money', 'result'];
};

/* ---------- Bausteine ---------- */
const tile = (act: string, title: string, sub = '', on = false, cls = '') => `<button type="button" class="ef-tile ${cls}" data-act="${act}"${on ? ' aria-pressed="true"' : ''}><span><strong>${title}</strong>${sub ? `<small>${sub}</small>` : ''}</span><i aria-hidden="true"></i></button>`;
const stepper = (key: string, text: string, value: number, hint = '', min = 0) => `<div class="ef-stepper"><p id="l-${key}">${text}${hint ? `<small>${hint}</small>` : ''}</p><div role="group" aria-labelledby="l-${key}"><button type="button" data-act="dec:${key}" aria-label="${t.ui.less}"${value <= min ? ' disabled' : ''}>−</button><output aria-live="polite">${num(value)}</output><button type="button" data-act="inc:${key}" aria-label="${t.ui.more}"${value >= 12 ? ' disabled' : ''}>+</button></div></div>`;
const nav = (next: string | null, text = t.ui.next) => `<div class="ef-nav"><button type="button" class="ef-back" data-act="back">${t.ui.back}</button>${next ? `<button type="button" class="ef-main" data-act="${next}">${text}</button>` : ''}</div>`;
const heading = (text: string, hint = '') => `<h2 class="ef-h" tabindex="-1">${text}</h2>${hint ? `<p class="ef-hint">${hint}</p>` : ''}`;

/* ---------- Familienbaum ---------- */
const TONE: Record<string, [string, string]> = { old: ['#E9E4DB', '#4F5962'], sib: ['#DAE8E5', '#23645E'], mate: ['#DCE7F2', '#245A91'], kid: ['#F3E0DC', '#963327'], grand: ['#EFE3CB', '#70501A'], me: ['#1E2328', '#1E2328'], out: ['#FFFFFF', '#626970'] };
const plus = '<svg width="20" height="20" viewBox="0 0 20 20" aria-hidden="true"><path d="M10 3v14M3 10h14" stroke="currentColor" stroke-width="3" stroke-linecap="round"/></svg>';
const bin = '<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7h16M9.500 7V4.500h5V7M6.500 7l.8 12.500h9.400L17.500 7M10.300 11v5M13.700 11v5"/></svg>';
const pen = '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.200" stroke-linejoin="round" aria-hidden="true"><path d="M4 20l1-4.500L16 4.500 19.500 8 8.500 19z"/></svg>';
function familyTree(r: Result | null): Tree {
  const f = s.f, ids = r?.heirs.map(h => h.id) ?? [], asked = needsParents(fam()) && !!s.answered.parents;
  const make = (id: string, name: string, look: Look, tone: string, late = false): Person => {
    const h = r?.heirs.find(x => x.id === id), c = h ? color(id, ids) : '', text = esc(s.names[id]?.trim() || name);
    return { id, name: text, look: s.sex[id] ?? look, late, note: late ? t.ui.late : undefined, share: h ? share(h.share) : undefined, tone: h ? [c, c] : id === 'me' ? TONE.me : r ? TONE.out : TONE[tone], aria: `${text}${late ? `, ${t.ui.late}` : ''}${h ? `, ${share(h.share)}` : ''}. ${P().edit}` };
  };
  const role = (id: string, x: Role, tone: string, late = false) => make(id, roleName(id, x, 1), 'x', tone, late);
  const g = r?.heirs[0], wide = g && (g.role === 'grand' || g.role === 'great' || g.role === 'state') ? g : null;
  const grand = ['gf1', 'gm1', 'gf2', 'gm2'].map((id, i) => { const p = make(id, P().grand[i % 2 ? 0 : 1], i % 2 ? 'f' : 'm', 'old'); return wide?.role === 'grand' ? { ...p, tone: [color('grand', ids), color('grand', ids)] as [string, string] } : p; });
  let a = 0, b = 0;
  const sibs: Unit[] = [...range('s', sibCount()).map(id => ({ p: role(id, 'sibling', 'sib'), kids: [] })), ...f.lateSiblings.map((l, i) => ({ p: role(`ls${i + 1}`, 'sibling', 'sib', true), kids: Array.from({ length: l.kids }, () => role(`n${++a}`, 'nephew', 'grand')) }))];
  const kids: Unit[] = [...range('c', f.children).map(id => ({ p: role(id, 'child', 'kid'), kids: [] })), ...f.lateChildren.map((n, i) => ({ p: role(`lc${i + 1}`, 'child', 'kid', true), kids: Array.from({ length: n }, () => role(`g${++b}`, 'grandchild', 'grand')) }))];
  const mate = s.answered.partner && f.partner !== 'none' ? (f.partner === 'married' ? 'partner' : 'cohabit') : null;
  return {
    top: wide ? `${esc(label(wide))}: ${share(wide.share)}` : undefined, grand,
    parents: [make('father', t.role.father, 'm', 'old', asked && !f.father), make('mother', t.role.mother, 'f', 'old', asked && !f.mother)],
    me: make('me', s.mode ? t.ui.gone : t.ui.you, 'x', 'me'), mate: mate && role(mate, mate, 'mate'), sibs, kids,
  };
}
const adder = (act: string, text: string) => `<button type="button" class="ef-plus" data-act="${act}">${plus}${text}</button>`;
const treeBlock = (result: boolean) => `<p class="ef-hint">${result ? P().tapResult : P().tap}</p><div class="ef-pic" data-tree></div><div class="ef-row ef-adders">${s.answered.partner && s.f.partner !== 'none' ? '' : adder('go:partner', P().addPartner)}${adder('add-kid', P().addChild)}${adder('add-sib', P().addSib)}</div>`;
const sideTree = () => `<aside class="ef-side" aria-label="${P().title}"><h3>${P().title}</h3>${treeBlock(false)}</aside>`;
/** Bilder erst zeichnen, wenn ihre Breite bekannt ist. */
function pictures() {
  const width = (el: Element) => printing ? 700 : Math.max(280, el.clientWidth), rtl = t.dir === 'rtl', big = s.big && !printing;
  const box = root.querySelector('[data-tree]');
  if (box) box.innerHTML = treeSvg(familyTree(s.screen === 'result' ? inherit(fam()) : null), width(box), rtl, P().title, big);
  const flow = root.querySelector<HTMLElement>('[data-river]');
  if (!flow) return;
  const r = inherit(fam()), wish = flow.dataset.river === 'wish', list = wish ? wishPeople(r) : r.heirs, ids = list.map(h => h.id);
  const parts = list.map(h => wish ? new Fraction(s.wish![h.id] ?? 0, 100) : h.share), money = s.amount ? split(s.amount, parts) : null;
  const items = list.map((h, i) => ({ name: esc(label(h)), value: parts[i].valueOf() * 100, text: money ? `${euro(money[i])} · ${share(parts[i])}` : share(parts[i]), color: color(h.id, ids) }));
  flow.innerHTML = riverSvg(items, width(flow), rtl, P().estate, s.amount ? euro(s.amount) : pct(100), esc(`${P().river}: ${items.filter(x => x.value > 0).map(x => `${x.name} ${x.text}`).join(', ')}`).replace(/&#38;#/g, '&#'), big);
}

/* ---------- Diagramme ---------- */
interface Slice { id: string; name: string; value: number; color: string; no: number }
function pie(list: Slice[], center: string): string {
  const total = 100, R = 96, r = 56;
  let a = 0, out = '';
  const pt = (rad: number, v: number) => { const w = (v / total) * 2 * Math.PI - Math.PI / 2; return `${(110 + rad * Math.cos(w)).toFixed(2)} ${(110 + rad * Math.sin(w)).toFixed(2)}`; };
  for (const x of list) {
    if (x.value <= 0) continue;
    const b = Math.min(a + x.value, 100), big = b - a > 50 ? 1 : 0;
    out += b - a > 99.99 ? `<circle cx="110" cy="110" r="76" fill="none" stroke="${x.color}" stroke-width="40"/>`
      : `<path d="M${pt(R, a)}A${R} ${R} 0 ${big} 1 ${pt(R, b)}L${pt(r, b)}A${r} ${r} 0 ${big} 0 ${pt(r, a)}Z" fill="${x.color}" stroke="#FAFAF8" stroke-width="3"/>`;
    if (b - a >= 5) { const [cx, cy] = pt(76, (a + b) / 2).split(' '); out += `<text x="${cx}" y="${cy}" dy=".36em" text-anchor="middle" fill="#fff" font-size="17" font-weight="600">${num(x.no)}</text>`; }
    a = b;
  }
  if (a < 99.99) out += `<path d="M${pt(R, a)}A${R} ${R} 0 ${100 - a > 50 ? 1 : 0} 1 ${pt(R, 99.999)}L${pt(r, 99.999)}A${r} ${r} 0 ${100 - a > 50 ? 1 : 0} 0 ${pt(r, a)}Z" fill="#fff" stroke="#626970" stroke-width="1.5" stroke-dasharray="4 4"/>`;
  const size = center.length > 13 ? 12 : center.length > 9 ? 15 : 19;
  return `<svg class="ef-pie" viewBox="0 0 220 220" role="img" aria-label="${esc(`${t.ui.pieAlt}: ${list.filter(x => x.value > 0).map(x => `${x.name} ${pct(x.value)}`).join(', ')}`)}">${out}<text x="110" y="110" dy=".36em" text-anchor="middle" font-size="${size}" font-weight="600" fill="#1E2328">${center}</text></svg>`;
}
function bars(r: Result): string {
  const ids = r.heirs.map(h => h.id), names = new Map(r.heirs.map(h => [h.id, esc(label(h))]));
  const bar = (parts: { x: number; w: number; c: string; text: string }[]) => `<svg class="ef-bar" width="100%" height="46" aria-hidden="true">${parts.map(p => { const x = t.dir === 'rtl' ? 100 - p.x - p.w : p.x; return `<svg x="${x}%" width="${p.w}%" height="46"><rect width="100%" height="46" fill="${p.c}" stroke="#FAFAF8" stroke-width="3"/>${p.w >= 14 ? `<text x="50%" y="50%" dy=".36em" text-anchor="middle" fill="#fff" font-size="16" font-weight="600">${p.text}</text>` : ''}</svg>`; }).join('')}</svg>`;
  const list = r.steps.map(st => {
    let x = 0;
    const parts = st.parts.map(p => { const w = p.share.valueOf() * 100, o = { x, w, c: p.ids.length === 1 ? color(p.ids[0], ids) : '#4F5962', text: share(p.share) }; x += w; return o; });
    return `<li><p>${t.step[st.key]}</p>${bar(parts)}<ul class="ef-legend">${st.parts.map((p, i) => `<li><svg width="16" height="16" aria-hidden="true"><rect width="16" height="16" rx="4" fill="${parts[i].c}"/></svg><span>${p.ids.map(i2 => names.get(i2)).join(t.dir === 'rtl' ? '، ' : ', ')}: ${t.words(p.share)}</span></li>`).join('')}</ul></li>`;
  }).join('');
  return `<details class="ef-why"><summary>${t.ui.why}</summary><p class="ef-hint">${t.ui.whySub}</p><ol><li><p>${t.ui.whole}</p>${bar([{ x: 0, w: 100, c: '#1E2328', text: s.amount ? euro(s.amount) : pct(100) }])}</li>${list}</ol></details>`;
}

function sample(): string {
  const r = inherit({ ...emptyFamily(), partner: 'married', children: 2 }), ids = r.heirs.map(h => h.id);
  const name = (h: Heir) => single.includes(h.role) ? t.role[h.role] : t.numbered(t.role[h.role], h.no);
  return `<aside class="ef-side" aria-label="${t.ui.sample}"><h3>${t.ui.sample}</h3>${pie(r.heirs.map((h, i) => ({ id: h.id, name: name(h), value: h.share.valueOf() * 100, color: color(h.id, ids), no: i + 1 })), pct(100))}<ul class="ef-legend">${r.heirs.map(h => `<li><svg width="16" height="16" aria-hidden="true"><rect width="16" height="16" rx="4" fill="${color(h.id, ids)}"/></svg>${name(h)}: ${t.words(h.share)}</li>`).join('')}</ul></aside>`;
}

/* ---------- Fragen ---------- */
const yesNo = (key: 'late' | 'half' | 'lateSib', text: string, hint = '') => `<fieldset class="ef-yn"><legend>${text}${hint ? `<small>${hint}</small>` : ''}</legend><button type="button" data-act="ask:${key}-0" aria-pressed="${!s.ask[key]}">${t.ui.no}</button><button type="button" data-act="ask:${key}-1" aria-pressed="${s.ask[key]}">${t.ui.yes}</button></fieldset>`;
const screens: Record<Exclude<Screen, 'result'>, () => string> = {
  start: () => `${heading(t.ui.title)}<p class="ef-lead">${t.ui.intro}</p>${tile('mode:0', t.ui.planBtn, t.ui.planSub, false, 'ef-first')}${tile('mode:1', t.ui.deathBtn, t.ui.deathSub)}<p><button type="button" class="ef-link-btn" data-act="example">${t.ui.example}</button></p><p class="ef-privacy">${t.ui.privacy}</p>`,
  partner: () => {
    const on = (p: string) => !!s.answered.partner && s.f.partner === p, ask = s.f.partner === 'cohabit' && 'partner' in s.answered;
    return `${heading(t.q.partner[s.mode])}${(['married', 'cohabit', 'none'] as const).map((p, i) => tile(`partner:${p}`, t.q.partnerOpts[i], t.q.partnerSub[i], on(p) || (p === 'cohabit' && ask))).join('')}${ask ? `<div class="ef-more"><h3 id="since" tabindex="-1">${t.q.since[s.mode]}</h3><p class="ef-hint">${t.q.sinceHint}</p><div class="ef-two">${tile('since:1', t.ui.yes, '', on('cohabit') && s.f.cohabit3y)}${tile('since:0', t.ui.no, '', on('cohabit') && !s.f.cohabit3y)}</div></div>` : ''}${nav(null)}`;
  },
  children: () => `${heading(t.q.children[s.mode], t.q.childrenHint)}${stepper('children', t.q.childrenLiving, s.f.children)}${yesNo('late', t.q.childrenLate[s.mode])}${s.ask.late ? `${s.f.lateChildren.map((n, i) => `<div class="ef-more"><h4>${t.q.lateChild}${s.f.lateChildren.length > 1 ? ` ${num(i + 1)}` : ''}</h4>${stepper(`kids-${i}`, t.q.kidsOf, n, n || !i ? t.q.childrenLateHint[s.mode] : '')}</div>`).join('')}<p>${adder('inc:late', t.q.moreLate)}</p>` : ''}${nav('next')}`,
  parents: () => { const cur = `${s.f.mother ? 1 : 0}${s.f.father ? 1 : 0}`; return `${heading(t.q.parents[s.mode], t.q.parentsHint)}${['11', '10', '01', '00'].map((v, i) => tile(`parents:${v}`, t.q.parentsOpts[i], '', !!s.answered.parents && cur === v)).join('')}${nav(null)}`; },
  siblings: () => `${heading(t.q.siblings[s.mode], t.q.sibHint)}${stepper('sib-both', t.q.sibBoth, s.f.siblings.both)}${yesNo('half', t.q.half, t.q.halfHint)}${s.ask.half ? `<div class="ef-more">${stepper('sib-mother', t.q.sibMother, s.f.siblings.mother)}${stepper('sib-father', t.q.sibFather, s.f.siblings.father)}</div>` : ''}${yesNo('lateSib', t.q.sibLate)}${s.ask.lateSib ? `${s.f.lateSiblings.map((l, i) => `<div class="ef-more"><h4>${t.q.lateSib}${s.f.lateSiblings.length > 1 ? ` ${num(i + 1)}` : ''}</h4>${stepper(`sibkids-${i}`, t.q.kidsOfSib, l.kids, t.q.sibLateHint[s.mode])}${s.ask.half ? `<label class="ef-field"><span>${t.q.sideLabel}</span><select data-side="${i}">${(['both', 'mother', 'father'] as const).map((v, k) => `<option value="${v}"${l.side === v ? ' selected' : ''}>${t.q.sides[k]}</option>`).join('')}</select></label>` : ''}</div>`).join('')}<p>${adder('inc:lateSib', t.q.moreLateSib)}</p>` : ''}${nav('next')}`,
  wider: () => `${heading(t.q.wider[s.mode], t.q.widerHint)}${(['grand', 'great', 'none'] as const).map((v, i) => tile(`wider:${v}`, t.q.widerOpts[i], '', s.f.wider === v)).join('')}${nav(null)}`,
  money: () => {
    const field = (k: 'home' | 'cash' | 'other' | 'debt', name: string, hint: string) => `<div class="ef-field"><label for="m-${k}">${name}<small id="h-${k}">${hint}</small></label><div class="ef-euro"><span aria-hidden="true">€</span><input id="m-${k}" data-money="${k}" inputmode="decimal" autocomplete="off" dir="ltr" maxlength="22" placeholder="0" value="${esc(s.money[k])}" aria-describedby="h-${k} e-${k}"></div><p class="ef-err" id="e-${k}" role="alert"></p></div>`;
    return `${heading(t.q.money[s.mode], t.q.moneyHint)}${field('home', t.q.home, t.q.homeHint)}<label class="ef-field ef-own"><span>${t.q.own[s.mode]}</span><select data-own>${[1, 2, 3, 4].map((v, i) => `<option value="${v}"${s.money.own === v ? ' selected' : ''}>${t.q.ownOpts[i]}</option>`).join('')}</select></label>${field('cash', t.q.cash, t.q.cashHint)}${field('other', t.q.other, t.q.otherHint)}${field('debt', t.q.debt, t.q.debtHint)}<p class="ef-net" aria-live="polite"><span>${t.q.net}</span><strong data-net>${euro(Math.max(0, net() ?? 0))}</strong></p>${nav('show', t.q.show)}<p class="ef-skip"><button type="button" class="ef-link-btn" data-act="skip">${t.q.skip}</button></p>`;
  },
};
function net(): number | null {
  const v = (['home', 'cash', 'other', 'debt'] as const).map(k => parseMoney(s.money[k]));
  if (v.some(x => x === null)) return null;
  const [home, cash, other, debt] = v as number[];
  return Math.round(home / s.money.own) + cash + other - debt;
}

/* ---------- Ergebnis ---------- */
const nameButton = (h: { id: string; role: Role; no: number }) => h.role === 'state' || h.role === 'grand' || h.role === 'great' ? `<strong>${esc(label(h))}</strong>` : `<button type="button" class="ef-name" data-act="person:${h.id}"><strong>${esc(label(h))}</strong>${pen}<span class="ef-sr"> ${P().edit}</span></button>`;
function cards(list: { h: Heir; pc: number; amount: number | null; words: string; wish?: boolean }[], colors: string[]): string {
  return `<ol class="ef-cards">${list.map(({ h, pc, amount, words: w }, i) => {
    const m = h.min.zero ? '' : `<small>${t.ui.min}: ${s.amount ? euro(Math.ceil(s.amount * h.min.valueOf() - 1e-6)) : share(h.min)}</small>`;
    return `<li><svg class="ef-no" viewBox="0 0 40 40" aria-hidden="true"><circle cx="20" cy="20" r="20" fill="${colors[i]}"/><text x="20" y="20" dy=".36em" text-anchor="middle" fill="#fff" font-size="18" font-weight="600">${num(i + 1)}</text></svg><div>${nameButton(h)}${amount !== null ? `<span>${pct(pc)}</span>` : w ? `<span>${w}</span>` : ''}${m}</div><b>${amount === null ? pct(pc) : euro(amount)}</b></li>`;
  }).join('')}</ol>`;
}
function lawView(r: Result): string {
  const ids = r.heirs.map(h => h.id), money = s.amount ? split(s.amount, r.heirs.map(h => h.share)) : null;
  const colors = ids.map(i => color(i, ids));
  return `<section class="ef-flow"><h3>${P().river}</h3><div class="ef-pic" data-river="law"></div></section><div class="ef-duo"><div>${pie(r.heirs.map((h, i) => ({ id: h.id, name: label(h), value: h.share.valueOf() * 100, color: colors[i], no: i + 1 })), s.amount ? euro(s.amount) : pct(100))}</div><div><h3>${t.ui.cards}</h3>${cards(r.heirs.map((h, i) => ({ h, pc: h.share.valueOf() * 100, amount: money && money[i], words: t.words(h.share) })), colors)}</div></div><section class="ef-family"><h3>${P().title}</h3>${treeBlock(true)}</section>${bars(r)}`;
}
const wishPeople = (r: Result): Heir[] => {
  const zero = new Fraction(0), list = r.heirs.filter(h => h.role !== 'state' && h.role !== 'grand' && h.role !== 'great');
  if (s.f.partner === 'cohabit' && !list.some(h => h.id === 'cohabit')) list.push({ id: 'cohabit', role: 'cohabit', no: 1, share: zero, min: zero });
  return [...list, ...s.extra.map((id, i) => ({ id, role: 'other' as const, no: i + 1, share: zero, min: zero }))];
};
function lawPercent(r: Result): Record<string, number> {
  const p = wishPeople(r), v = split(100, p.map(h => h.share));
  return Object.fromEntries(p.map((h, i) => [h.id, v[i]]));
}
function wishView(r: Result): string {
  const people = wishPeople(r), w = (s.wish ??= lawPercent(r)), ids = people.map(h => h.id), colors = ids.map(i => color(i, ids));
  return `<p class="ef-hint">${s.mode ? t.w.introDeath : t.w.intro}</p><div class="ef-sliders">${people.map((h, i) => `<div class="ef-slide"><div class="ef-slide-top"><svg width="20" height="20" aria-hidden="true"><rect width="20" height="20" rx="5" fill="${colors[i]}"/></svg>${nameButton(h)}<output data-out="${h.id}"></output>${h.role === 'other' ? `<button type="button" class="ef-bin" data-act="remove:${h.id}" aria-label="${esc(label(h))}: ${t.w.remove}" title="${t.w.remove}">${bin}</button>` : ''}</div><div class="ef-slide-row"><button type="button" data-act="w-:${h.id}" aria-label="${esc(label(h))}: ${t.ui.less}">−</button><input type="range" min="0" max="100" step="1" value="${w[h.id] ?? 0}" data-wish="${h.id}" aria-label="${esc(fill(t.w.percentOf, { who: label(h) }))}"><button type="button" data-act="w+:${h.id}" aria-label="${esc(label(h))}: ${t.ui.more}">+</button></div></div>`).join('')}</div><p class="ef-left" data-left aria-live="polite"></p><p class="ef-hint">${P().moved}</p><div class="ef-row"><button type="button" class="ef-ghost" data-act="even" hidden>${t.w.even}</button><button type="button" class="ef-ghost" data-act="reset">${t.w.reset}</button></div><div class="ef-add"><label for="ef-extra">${t.w.add}</label><div><input id="ef-extra" maxlength="40" autocomplete="off" placeholder="${t.w.addName}"><button type="button" class="ef-ghost" data-act="add">${t.w.addBtn}</button></div></div><div data-wishout></div>${s.mode ? '' : `<p class="ef-box">${t.w.will}</p>`}`;
}
/** Mehr für eine Person heißt weniger für die anderen: zuerst bei jenen, die noch nicht eingestellt wurden. */
function setWish(id: string, value: number) {
  const w = s.wish!, others = wishPeople(inherit(fam())).map(h => h.id).filter(x => x !== id), v = Math.min(100, Math.max(0, value));
  let over = total(others.map(x => w[x] ?? 0)) + v - 100;
  for (const touched of [false, true]) {
    const group = others.filter(x => (w[x] ?? 0) > 0 && s.touched.includes(x) === touched), sum = total(group.map(x => w[x])), take = Math.min(over, sum);
    if (take <= 0) continue;
    split(sum - take, group.map(x => new Fraction(w[x], sum))).forEach((n, i) => { w[group[i]] = n; });
    over -= take;
  }
  w[id] = v;
  if (!s.touched.includes(id)) s.touched.push(id);
}
function wishOut(r: Result) {
  const out = root.querySelector('[data-wishout]');
  if (!out || !s.wish) return;
  const people = wishPeople(r), w = s.wish, ids = people.map(h => h.id), colors = ids.map(i => color(i, ids));
  const sum = people.reduce((a, h) => a + (w[h.id] ?? 0), 0);
  const money = s.amount ? split(s.amount, people.map(h => new Fraction(w[h.id] ?? 0, 100))) : null;
  people.forEach((h, i) => {
    const o = root.querySelector(`[data-out="${h.id}"]`); if (o) o.textContent = pct(w[h.id] ?? 0) + (money && sum <= 100 ? ` · ${euro(money[i])}` : '');
    const inp = root.querySelector<HTMLInputElement>(`[data-wish="${h.id}"]`); if (inp) { if (inp !== document.activeElement || Number(inp.value) !== (w[h.id] ?? 0)) inp.value = String(w[h.id] ?? 0); inp.style.setProperty('--v', `${w[h.id] ?? 0}%`); }
  });
  const left = root.querySelector('[data-left]')!;
  left.textContent = sum === 100 ? t.w.full : fill(sum < 100 ? t.w.left : t.w.over, { x: pct(Math.abs(100 - sum)) });
  left.className = `ef-left ${sum === 100 ? 'is-ok' : sum > 100 ? 'is-bad' : ''}`;
  root.querySelector<HTMLElement>('[data-act=even]')!.hidden = sum >= 100;
  const g = gaps(r, w), hasMin = r.heirs.some(h => !h.min.zero), shown = people.map((h, i) => ({ h, pc: w[h.id] ?? 0, amount: money && money[i], words: '' }));
  const val = (f: Fraction) => s.amount ? euro(Math.ceil(s.amount * f.valueOf() - 1e-6)) : `${t.words(f)} (${share(f)})`;
  const check = !hasMin ? `<p class="ef-box">${t.w.free}</p>` : g.length ? `<div class="ef-box is-warn"><h4>${t.w.gapTitle}</h4><ul>${g.map(x => `<li>${fill(s.amount ? t.w.gap : t.w.gapNoMoney, { who: esc(label(r.heirs.find(h => h.id === x.id)!)), min: val(x.min), miss: val(x.missing) })}</li>`).join('')}</ul></div>` : `<div class="ef-box is-ok"><h4>${t.w.okTitle}</h4><p>${t.w.ok}</p></div>`;
  out.innerHTML = `${sum <= 100 ? `<section class="ef-flow"><h3>${P().river}</h3><div class="ef-pic" data-river="wish"></div></section><div class="ef-duo"><div>${pie(people.map((h, i) => ({ id: h.id, name: label(h), value: w[h.id] ?? 0, color: colors[i], no: i + 1 })), s.amount ? euro(s.amount) : pct(100))}</div><div><h3>${t.ui.cards}</h3>${cards(shown, colors)}</div></div>` : ''}${sum === 100 ? check : ''}`;
  pictures();
}
function notes(r: Result): string {
  const f = s.f, k: (keyof Dict['note'])[] = [];
  if (f.partner === 'married') k.push('spouse', 'flat');
  if (f.partner === 'cohabit') { if (!r.heirs.some(h => h.id === 'cohabit') && r.heirs[0].role !== 'state') k.push('cohabitNo'); if (f.cohabit3y) k.push('cohabit3'); else if (r.heirs[0].role === 'state') k.push('cohabitShort'); }
  if (r.heirs.some(h => !h.min.zero)) k.push('min');
  if (r.line === 1) k.push('siblingsNo', 'step');
  if (r.line === 3) k.push('wider');
  if (r.heirs[0].role === 'state') k.push('state');
  if (r.heirs.some(h => !h.min.zero)) k.push('gifts');
  k.push('care', ...(s.mode ? ['debts' as const] : []), 'abroad');
  return `<section class="ef-notes"><h3>${t.ui.good}</h3>${k.map(x => `<details><summary>${t.note[x][0]}</summary><p>${t.note[x][1]}</p></details>`).join('')}</section>`;
}
const headline = (r: Result) => r.heirs[0].role === 'state' ? t.head.state : r.heirs.length === 1 ? t.head.one(esc(label(r.heirs[0]))) : t.head.many(r.heirs.length);
function answers(): string {
  const f = s.f, i = f.partner === 'married' ? 0 : f.partner === 'cohabit' ? 1 : 2, rows: [Screen, string, string][] = [];
  rows.push(['partner', t.q.partner[s.mode], t.q.partnerOpts[i]]);
  rows.push(['children', t.q.children[s.mode], hasDescendants(fam()) ? [f.children ? `${t.ui.childrenRow}: ${num(f.children)}` : '', total(f.lateChildren) ? `${t.q.kidsOfUnit}: ${num(total(f.lateChildren))}` : ''].filter(Boolean).join(', ') : t.ui.no]);
  if (needsParents(fam())) rows.push(['parents', t.q.parents[s.mode], t.q.parentsOpts[f.mother ? (f.father ? 0 : 1) : f.father ? 2 : 3]]);
  if (needsSiblings(fam())) { const n = f.siblings.both + f.siblings.mother + f.siblings.father + f.lateSiblings.length; rows.push(['siblings', t.q.siblings[s.mode], n ? `${t.ui.yes}, ${num(n)}` : t.ui.no]); }
  if (needsWider(fam())) rows.push(['wider', t.q.wider[s.mode], t.q.widerOpts[f.wider === 'grand' ? 0 : f.wider === 'great' ? 1 : 2]]);
  rows.push(['money', t.ui.total, s.amount === null ? t.ui.none : euro(s.amount)]);
  return `<section class="ef-answers"><h3>${t.ui.answers}</h3><dl>${rows.map(([k, a, b]) => `<div><dt>${a}</dt><dd>${b}</dd><dd><button type="button" class="ef-link-btn" data-act="go:${k}">${t.ui.change}<span class="ef-sr">: ${a}</span></button></dd></div>`).join('')}</dl></section>`;
}
function resultScreen(): string {
  const r = inherit(fam()), wish = s.view === 'wish';
  return `<div class="ef-print-head"><img src="${root?.dataset.logo ?? '/brand/logo.svg'}" alt="Grätzl Haustechnik" width="180" height="82"><p lang="de" dir="ltr"><strong>Technik, die hält.</strong></p><p>${t.ui.printed} ${new Date().toLocaleDateString(t.locale, { dateStyle: 'long' })}</p></div>${heading(headline(r))}${s.amount === 0 ? `<p class="ef-box is-warn">${t.ui.debtOnly}</p>` : ''}<div class="ef-tabs" role="group" aria-label="${t.ui.views}"><button type="button" data-act="view:law" aria-pressed="${!wish}">${t.ui.law}</button><button type="button" data-act="view:wish" aria-pressed="${wish}">${s.mode ? t.ui.wishDeath : t.ui.wish}</button></div>${wish ? wishView(r) : lawView(r)}<div class="ef-row ef-tools"><button type="button" class="ef-main" data-act="print">${t.ui.print}</button><button type="button" class="ef-ghost" data-act="read" hidden>${t.ui.read}</button></div>${notes(r)}<section class="ef-next"><h3>${t.next.title}</h3><ol>${(s.mode ? t.next.death : t.next.plan).map(x => `<li>${x}</li>`).join('')}</ol></section>${answers()}<p class="ef-legal">${t.ui.notAdvice} ${t.ui.source}</p><p class="ef-print-foot" lang="de" dir="ltr"><strong>Technik, die hält.</strong> Ein kostenloses Angebot von Grätzl Haustechnik e.U. · graetzl-haustechnik.at</p><p class="ef-skip"><button type="button" class="ef-link-btn" data-act="restart">${t.ui.restart}</button></p>`;
}

/* ---------- Rahmen ---------- */
function frame(): string {
  const at = s.screen === 'result' ? 3 : s.screen === 'money' ? 2 : 1, body = s.screen === 'result' ? resultScreen() : screens[s.screen]();
  const progress = s.screen === 'start' ? '' : `<div class="ef-progress"><p>${fill(t.ui.stepOf, { n: num(at) })}</p><ol>${[t.ui.s1, t.ui.s2, t.ui.s3].map((x, i) => `<li${i + 1 === at ? ' aria-current="step"' : i + 1 < at ? ' class="is-done"' : ''}>${x}</li>`).join('')}</ol></div>`;
  const side = s.screen === 'start' ? sample() : s.screen === 'result' ? '' : sideTree();
  return `<div class="ef-top"><div role="group" aria-label="${t.ui.lang}" class="ef-langs">${([['de', 'Deutsch'], ['en', 'English'], ['fa', 'فارسی']] as const).map(([k, n]) => `<button type="button" lang="${k}" data-act="lang:${k}" aria-pressed="${s.lang === k}">${n}</button>`).join('')}</div><button type="button" class="ef-size" data-act="size" aria-pressed="${s.big}">${s.big ? t.ui.normal : t.ui.bigger}</button></div>${progress}<div class="ef-stage${side ? ' has-side' : ''}${s.screen === 'result' ? ' is-result' : ''}"><div class="ef-card">${body}</div>${side}</div>${s.undo ? `<p class="ef-undo" role="status"><span>${s.undo.text}</span><button type="button" data-act="undo">${P().undo}</button></p>` : ''}`;
}
export const startHtml = () => { s = fresh('de'); t = dicts.de; return frame(); };

function paint(focus = true) {
  t = dicts[s.lang];
  root.lang = s.lang; root.dir = t.dir; root.classList.toggle('is-big', s.big);
  root.style.minHeight = `${root.offsetHeight}px`; // Höhe halten, damit die Seite beim Tausch nicht springt
  root.innerHTML = frame();
  pictures();
  if (s.screen === 'result') { if (s.view === 'wish') wishOut(inherit(fam())); voiceButton(); }
  if (focus) {
    const head = document.querySelector<HTMLElement>('.site-header')?.offsetHeight ?? 0;
    scrollTo({ top: Math.max(0, root.getBoundingClientRect().top + scrollY - head - 8), behavior: 'instant' });
    root.querySelector<HTMLElement>('.ef-h')?.focus({ preventScroll: true });
  }
  root.style.minHeight = '';
}
/** Neu zeichnen, Fokus und Bildlage behalten. */
function repaint(key?: string) {
  const y = scrollY; paint(false); if (Math.abs(scrollY - y) > 1) scrollTo({ top: y, behavior: 'instant' });
  if (!key) return;
  const el = root.querySelector<HTMLButtonElement>(`[data-act="${key}"]`);
  if (el && !el.disabled) el.focus({ preventScroll: true });
  else el?.parentElement?.querySelector<HTMLButtonElement>('button:not(:disabled)')?.focus({ preventScroll: true });
}
function go(to: Screen, push = true) {
  stopVoice(); s.screen = to;
  if (push) try { history.pushState({ ef: to }, ''); } catch { /* eingebettete Ansicht ohne Verlauf */ }
  paint();
}
const next = () => { s.answered[s.screen] = true; s.wish = null; s.touched = []; const o = order(); go(o[o.indexOf(s.screen) + 1]); };
const back = () => { const o = order(), i = o.indexOf(s.screen); go(i > 0 ? o[i - 1] : 'start'); };

/* ---------- Vorlesen: nur Stimmen, die auf dem Gerät liegen ---------- */
const synth = () => ('speechSynthesis' in globalThis ? speechSynthesis : null);
const voice = () => synth()?.getVoices().filter(v => v.localService && v.lang.toLowerCase().startsWith(s.lang)).sort((a, b) => Number(b.lang === 'de-AT') - Number(a.lang === 'de-AT'))[0];
const voiceButton = () => { const b = root.querySelector<HTMLElement>('[data-act=read]'); if (b) b.hidden = !voice(); };
function stopVoice() { synth()?.cancel(); }
function read() {
  const b = root.querySelector('[data-act=read]')!, sp = synth()!;
  if (sp.speaking) { sp.cancel(); b.textContent = t.ui.read; return; }
  const r = inherit(fam()), wish = s.view === 'wish' && s.wish, people = wish ? wishPeople(r) : r.heirs;
  const money = s.amount ? split(s.amount, people.map(h => wish ? new Fraction(s.wish![h.id] ?? 0, 100) : h.share)) : null;
  const lines = [headline(r), ...people.map((h, i) => `${label(h)}: ${wish ? pct(s.wish![h.id] ?? 0) : t.words(h.share)}${money ? `, ${num(money[i])} Euro` : ''}.`), ...(wish ? [] : r.steps.map(x => t.step[x.key])), t.ui.notAdvice];
  lines.forEach((x, i) => { const u = new SpeechSynthesisUtterance(x); u.voice = voice()!; u.lang = u.voice.lang; u.rate = .92; if (i === lines.length - 1) u.onend = () => { b.textContent = t.ui.read; }; sp.speak(u); });
  b.textContent = t.ui.stop;
}

/* ---------- Eingaben ---------- */
/** Namen und Geschlecht mitführen, wenn vor einer Person jemand dazukommt (n > 0) oder wegfällt (n < 0). */
function shift(prefix: string, at: number, n: number) {
  for (const map of [s.names, s.sex] as Record<string, string>[]) {
    const old = Object.entries(map).filter(([k]) => k.startsWith(prefix) && /^\d+$/.test(k.slice(prefix.length)));
    old.forEach(([k]) => { delete map[k]; });
    for (const [k, v] of old) { const i = Number(k.slice(prefix.length)); if (i < at) map[k] = v; else if (n > 0 || i >= at - n) map[`${prefix}${i + n}`] = v; }
  }
}
const before = (list: number[], i: number) => total(list.slice(0, i));
const sibKids = () => s.f.lateSiblings.map(l => l.kids);
const SIDES = ['both', 'mother', 'father'] as const;
function count(key: string, d: number) {
  const f = s.f, [k, i] = key.split('-'), n = Number(i);
  s.wish = null; s.touched = [];
  if (key === 'children') { if (d > 0 ? f.children < 12 : f.children > 0) { if (d < 0) shift('c', f.children, -1); f.children += d; } }
  else if (key === 'late') { if (d > 0) f.lateChildren.push(0); else if (f.lateChildren.length) dropLate(f.lateChildren.length - 1); }
  else if (k === 'kids') { const end = before(f.lateChildren, n + 1); if (d > 0 ? f.lateChildren[n] < 12 : f.lateChildren[n] > 0) { shift('g', d > 0 ? end + 1 : end, d); f.lateChildren[n] += d; } }
  else if (k === 'sib') { const side = i as 'both', end = before(SIDES.map(x => f.siblings[x]), SIDES.indexOf(side) + 1); if (d > 0 ? f.siblings[side] < 12 : f.siblings[side] > 0) { shift('s', d > 0 ? end + 1 : end, d); f.siblings[side] += d; } }
  else if (key === 'lateSib') { if (d > 0) f.lateSiblings.push({ side: 'both', kids: 0 }); else if (f.lateSiblings.length) dropLateSib(f.lateSiblings.length - 1); }
  else if (k === 'sibkids') { const l = f.lateSiblings[n], end = before(sibKids(), n + 1); if (d > 0 ? l.kids < 12 : l.kids > 0) { shift('n', d > 0 ? end + 1 : end, d); l.kids += d; } }
}
function dropLate(i: number) { const n = s.f.lateChildren[i]; if (n) shift('g', before(s.f.lateChildren, i) + 1, -n); shift('lc', i + 1, -1); s.f.lateChildren.splice(i, 1); s.ask.late = s.f.lateChildren.length > 0; }
function dropLateSib(i: number) { const n = s.f.lateSiblings[i].kids; if (n) shift('n', before(sibKids(), i) + 1, -n); shift('ls', i + 1, -1); s.f.lateSiblings.splice(i, 1); s.ask.lateSib = s.f.lateSiblings.length > 0; }
/** Eine Person samt ihren Angaben aus der Familie nehmen. */
function drop(id: string) {
  const [, kind, digits] = /^([a-z]+?)(\d*)$/.exec(id)!, i = Number(digits), f = s.f;
  s.wish = null; s.touched = [];
  if (kind === 'c') { shift('c', i, -1); f.children--; }
  else if (kind === 'lc') dropLate(i - 1);
  else if (kind === 'ls') dropLateSib(i - 1);
  else if (kind === 's') { let n = i; for (const x of SIDES) { if (n <= f.siblings[x]) { f.siblings[x]--; break; } n -= f.siblings[x]; } shift('s', i, -1); }
  else if (kind === 'g') { let n = i, k = 0; while (n > f.lateChildren[k]) n -= f.lateChildren[k++]; shift('g', i, -1); f.lateChildren[k]--; }
  else if (kind === 'n') { let n = i, k = 0; while (n > f.lateSiblings[k].kids) n -= f.lateSiblings[k++].kids; shift('n', i, -1); f.lateSiblings[k].kids--; }
  else if (kind === 'partner' || kind === 'cohabit') { f.partner = 'none'; delete s.names[id]; delete s.sex[id]; }
}
const snapshot = (): Partial<State> => structuredClone({ f: s.f, names: s.names, sex: s.sex, extra: s.extra, wish: s.wish, touched: s.touched, ask: s.ask, answered: s.answered });
/** Nach einer Änderung im Baum: fehlt jetzt eine Antwort, dorthin gehen, sonst neu zeichnen. */
function changed(focus?: string) {
  const o = order(), at = s.screen === 'result' ? o.length : o.indexOf(s.screen), open = at < 0 ? o[0] : o.slice(0, at).find(x => x !== 'money' && x !== 'result' && !s.answered[x]);
  if (open) go(open); else repaint(focus);
}

/* ---------- Personenfenster ---------- */
let dialog: HTMLDialogElement | null = null;
function person(id: string) {
  const [, kind] = /^([a-z]+?)(\d*)$/.exec(id)!, other = s.extra.includes(id), i = Number(id.replace(/\D/g, ''));
  const roles: Record<string, Role> = { c: 'child', lc: 'child', g: 'grandchild', s: 'sibling', ls: 'sibling', n: 'nephew', partner: 'partner', cohabit: 'cohabit', mother: 'mother', father: 'father' };
  const role = other ? 'other' : roles[kind], free = !(s.screen === 'result' && s.view === 'wish'), p = P(), pair = role === 'other' ? null : p.sex[(id === 'me' ? 'me' : role) as 'child'] ?? null;
  const title = id === 'me' ? (s.mode ? t.ui.gone : t.ui.you) : kind === 'gm' ? p.grand[0] : kind === 'gf' ? p.grand[1] : role ? roleName(id, role, i) : '';
  const late = kind === 'lc' || kind === 'ls', kids = kind === 'lc' ? s.f.lateChildren[i - 1] : kind === 'ls' ? s.f.lateSiblings[i - 1].kids : 0;
  const removable = free && role && !['mother', 'father', 'other'].includes(role) && (role !== 'partner' && role !== 'cohabit' || s.screen === 'result' || s.screen !== 'partner');
  const parent = (id === 'mother' || id === 'father') && free && s.answered.parents && needsParents(fam()) ? id : null;
  const d = dialog ??= root.parentElement!.appendChild(document.createElement('dialog'));
  d.className = `ef ef-dialog${s.big ? ' is-big' : ''}`; d.lang = s.lang; d.dir = t.dir; d.setAttribute('aria-labelledby', 'ef-dt');
  d.innerHTML = `<h2 id="ef-dt" class="ef-h" tabindex="-1">${esc(title)}</h2>${pair ? `<div class="ef-two ef-sex" role="group" aria-label="${p.who}">${(['f', 'm'] as const).map((x, k) => `<button type="button" data-sex="${x}" aria-pressed="${s.sex[id] === x}"><svg viewBox="0 0 24 24" width="56" height="56" aria-hidden="true">${avatar(x, '#245A91', '#E8F0F8')}</svg>${pair[k]}</button>`).join('')}</div>` : ''}<div class="ef-field"><label for="ef-pname">${p.name}<small>${p.nameHint}</small></label><input id="ef-pname" maxlength="40" autocomplete="off" enterkeyhint="done" value="${esc(s.names[id] ?? '')}"></div>${parent ? `<fieldset class="ef-yn"><legend>${p.status}</legend><button type="button" data-life="1" aria-pressed="${s.f[parent]}">${p.alive}</button><button type="button" data-life="0" aria-pressed="${!s.f[parent]}">${p.dead}</button></fieldset>` : ''}<button type="button" class="ef-main" data-do="done">${p.done}</button>${free && late ? `<button type="button" class="ef-plus" data-do="kid"${kids >= 12 ? ' disabled' : ''}>${plus}${kind === 'lc' ? p.addGrandchild : p.addNephew}</button>` : ''}${free && (kind === 'c' || kind === 's') ? `<button type="button" class="ef-plain" data-do="late">${p.died}</button>` : ''}${removable ? `<button type="button" class="ef-plain ef-del" data-do="drop">${bin}${p.del}</button>` : ''}`;
  const keep = () => { const v = d.querySelector<HTMLInputElement>('#ef-pname')!.value.trim().slice(0, 40); if (v) s.names[id] = v; else if (!other) delete s.names[id]; };
  const shut = (then: () => void) => { d.onclose = null; d.close(); then(); };
  d.onclose = () => { keep(); changed(`person:${id}`); };
  d.onclick = e => {
    if (e.target === d) { d.close(); return; }
    const b = (e.target as Element).closest<HTMLElement>('button'); if (!b) return;
    if (b.dataset.sex) { const x = b.dataset.sex as Look; if (s.sex[id] === x) delete s.sex[id]; else s.sex[id] = x; d.querySelectorAll<HTMLElement>('[data-sex]').forEach(o => o.setAttribute('aria-pressed', String(s.sex[id] === o.dataset.sex))); }
    else if (b.dataset.life && parent) { s.f[parent] = b.dataset.life === '1'; s.wish = null; d.querySelectorAll<HTMLElement>('[data-life]').forEach(o => o.setAttribute('aria-pressed', String((o.dataset.life === '1') === s.f[parent]))); }
    else if (b.dataset.do === 'done') d.close();
    else if (b.dataset.do === 'kid') shut(() => { keep(); count(kind === 'lc' ? `kids-${i - 1}` : `sibkids-${i - 1}`, 1); changed(`person:${id}`); person(`${kind === 'lc' ? 'g' : 'n'}${kind === 'lc' ? before(s.f.lateChildren, i) : before(sibKids(), i)}`); });
    else if (b.dataset.do === 'late') shut(() => {
      keep(); const name = s.names[id], sex = s.sex[id]; drop(id);
      const child = kind === 'c'; count(child ? 'late' : 'lateSib', 1); s.ask[child ? 'late' : 'lateSib'] = true;
      const to = child ? `lc${s.f.lateChildren.length}` : `ls${s.f.lateSiblings.length}`; if (name) s.names[to] = name; if (sex) s.sex[to] = sex;
      changed(`person:${to}`); person(to);
    });
    else if (b.dataset.do === 'drop') shut(() => { const back = snapshot(), text = fill(p.removed, { who: esc(s.names[id]?.trim() || title) }); drop(id); s.undo = { text, back }; changed(); });
  };
  d.onkeydown = e => { if (e.key === 'Enter' && (e.target as Element).id === 'ef-pname') { e.preventDefault(); d.close(); } };
  d.showModal(); d.querySelector<HTMLElement>('.ef-h')!.focus();
}
function checkMoney(): boolean {
  let first: HTMLInputElement | null = null;
  root.querySelectorAll<HTMLInputElement>('[data-money]').forEach(inp => {
    const bad = parseMoney(inp.value) === null;
    inp.setAttribute('aria-invalid', String(bad)); root.querySelector(`#e-${inp.dataset.money}`)!.textContent = bad ? t.q.bad : '';
    if (bad) first ??= inp;
  });
  (first as HTMLInputElement | null)?.focus();
  return !first;
}
function click(e: Event) {
  const b = (e.target as Element).closest<HTMLElement>('[data-act]');
  if (!b || !root.contains(b)) return;
  const act = b.dataset.act!, [cmd, arg = ''] = act.split(':');
  if (cmd !== 'undo' && s.undo) { s.undo = null; root.querySelector('.ef-undo')?.remove(); }
  switch (cmd) {
    case 'lang': s.lang = arg as Lang; stopVoice(); repaint(act); break;
    case 'size': s.big = !s.big; repaint(act); break;
    case 'mode': s = { ...fresh(s.lang, s.big), mode: arg === '1' ? 1 : 0 }; go('partner'); break;
    case 'example': s = { ...fresh(s.lang, s.big), f: { ...emptyFamily(), partner: 'married', children: 2 }, sex: { partner: 'f', c1: 'f', c2: 'm' }, answered: { partner: true, children: true, money: true }, money: { home: num(400000), own: 2, cash: num(110000), other: '', debt: num(10000) }, amount: 300000 }; go('result'); break;
    case 'partner': s.f.partner = arg as Family['partner']; if (arg === 'cohabit') { s.answered.partner = false; repaint(act); root.querySelector<HTMLElement>('#since')?.focus(); root.querySelector('.ef-more')?.scrollIntoView({ block: 'nearest' }); } else next(); break;
    case 'since': s.f.cohabit3y = arg === '1'; next(); break;
    case 'parents': s.f.mother = arg[0] === '1'; s.f.father = arg[1] === '1'; next(); break;
    case 'wider': s.f.wider = arg as Family['wider']; next(); break;
    case 'inc': count(arg, 1); s.answered[s.screen] = true; repaint(act); break;
    case 'dec': count(arg, -1); repaint(act); break;
    case 'ask': { const [k, v] = arg.split('-') as ['late' | 'half' | 'lateSib', string], on = v === '1'; if (s.ask[k] === on) break; if (on) { if (k !== 'half') count(k, 1); } else if (k === 'late') while (s.f.lateChildren.length) dropLate(0); else if (k === 'lateSib') while (s.f.lateSiblings.length) dropLateSib(0); else { for (const x of ['father', 'mother'] as const) while (s.f.siblings[x]) count(`sib-${x}`, -1); s.f.lateSiblings.forEach(l => { l.side = 'both'; }); } s.ask[k] = on; repaint(act); break; }
    case 'person': person(arg); break;
    case 'add-kid': if (s.f.children < 12) { count('children', 1); s.answered.children = true; changed(`person:c${s.f.children}`); person(`c${s.f.children}`); } break;
    case 'add-sib': if (s.f.siblings.both < 12) { count('sib-both', 1); s.answered.siblings = true; changed(`person:s${s.f.siblings.both}`); person(`s${s.f.siblings.both}`); } break;
    case 'undo': if (s.undo) { Object.assign(s, s.undo.back); s.undo = null; changed(); } break;
    case 'next': next(); break;
    case 'back': back(); break;
    case 'show': if (checkMoney()) { const any = (['home', 'cash', 'other', 'debt'] as const).some(k => s.money[k].trim()); s.amount = any ? Math.max(0, net()!) : null; next(); } break;
    case 'skip': s.money = { home: '', own: 1, cash: '', other: '', debt: '' }; s.amount = null; next(); break;
    case 'go': go(arg as Screen); break;
    case 'view': s.view = arg as State['view']; stopVoice(); repaint(act); break;
    case 'w+': case 'w-': setWish(arg, (s.wish![arg] ?? 0) + (cmd === 'w+' ? 1 : -1)); wishOut(inherit(fam())); break;
    case 'even': { const p = wishPeople(inherit(fam())), w = s.wish!, left = 100 - p.reduce((a, h) => a + (w[h.id] ?? 0), 0); if (left > 0) { const open = p.filter(h => !w[h.id]), to = open.length ? open : p, v = split(left, to.map(() => new Fraction(1, to.length))); to.forEach((h, i) => { w[h.id] = (w[h.id] ?? 0) + v[i]; }); } wishOut(inherit(fam())); break; }
    case 'reset': s.touched = []; s.wish = lawPercent(inherit(fam())); wishOut(inherit(fam())); break;
    case 'add': { const inp = root.querySelector<HTMLInputElement>('#ef-extra')!, name = inp.value.trim(); if (!name) { inp.focus(); break; } const id = `x${Date.now()}`; s.extra.push(id); s.names[id] = name; s.wish![id] = 0; repaint(); root.querySelector<HTMLElement>(`[data-wish="${id}"]`)?.focus(); break; }
    case 'remove': s.undo = { text: fill(P().removed, { who: esc(s.names[arg]) }), back: snapshot() }; s.extra = s.extra.filter(x => x !== arg); delete s.names[arg]; delete s.wish![arg]; repaint(); root.querySelector<HTMLElement>('[data-act=undo]')?.focus({ preventScroll: true }); break;
    case 'print': print(); break;
    case 'read': read(); break;
    case 'restart': s = fresh(s.lang, s.big); go('start'); break;
  }
}
function input(e: Event) {
  const el = e.target as HTMLInputElement;
  if (el.dataset.money) { s.money[el.dataset.money as 'home'] = el.value; if (parseMoney(el.value) !== null) { el.removeAttribute('aria-invalid'); root.querySelector(`#e-${el.dataset.money}`)!.textContent = ''; } showNet(); }
  if (el.dataset.wish) { setWish(el.dataset.wish, Number(el.value)); wishOut(inherit(fam())); }
}
const showNet = () => { const n = net(), o = root.querySelector('[data-net]'); if (o) o.textContent = n === null ? '–' : euro(Math.max(0, n)); };
function change(e: Event) {
  const el = e.target as HTMLInputElement;
  if (el.dataset.money) { const v = parseMoney(el.value); if (v === null) setTimeout(() => { const e = root.querySelector(`#e-${el.dataset.money}`); if (e && el.isConnected && parseMoney(el.value) === null) e.textContent = t.q.bad; }, 250); else if (el.value.trim()) { el.value = num(v).replace(/\u00a0/g, '.'); s.money[el.dataset.money as 'home'] = el.value; } }
  if ('own' in el.dataset) { s.money.own = Number(el.value); showNet(); }
  if (el.dataset.side) s.f.lateSiblings[+el.dataset.side].side = el.value as 'both';
}
export function mount(el: HTMLElement) {
  root = el; s = fresh('de');
  root.addEventListener('click', click); root.addEventListener('input', input); root.addEventListener('change', change);
  root.addEventListener('keydown', e => { const g = (e.target as Element).closest<SVGElement>('g[data-act]'); if (g && (e.key === 'Enter' || e.key === ' ')) { e.preventDefault(); person(g.dataset.act!.split(':')[1]); return; } if (e.key === 'Enter' && (e.target as Element).matches('[data-money]')) root.querySelector<HTMLElement>('[data-act=show]')?.click(); if (e.key === 'Enter' && (e.target as Element).id === 'ef-extra') root.querySelector<HTMLElement>('[data-act=add]')?.click(); });
  try { history.scrollRestoration = 'manual'; } catch { /* eingebettete Ansicht */ }
  let seen = root.clientWidth, timer = 0;
  new ResizeObserver(() => { if (printing || Math.abs(root.clientWidth - seen) < 4) return; seen = root.clientWidth; clearTimeout(timer); timer = window.setTimeout(pictures, 120); }).observe(root);
  addEventListener('popstate', e => { dialog?.close(); const to = (e.state?.ef ?? 'start') as Screen; if (s.screen === 'start' && to === 'start') return; stopVoice(); s.screen = to === 'start' || order().includes(to) ? to : 'start'; paint(); });
  if (synth()) synth()!.onvoiceschanged = () => { if (s.screen === 'result') voiceButton(); };
  addEventListener('pagehide', stopVoice);
  const print0: HTMLDetailsElement[] = [];
  addEventListener('beforeprint', () => { printing = true; pictures(); root.querySelectorAll<HTMLDetailsElement>('.ef-notes details:not([open])').forEach(d => { d.open = true; print0.push(d); }); });
  addEventListener('afterprint', () => { printing = false; pictures(); print0.splice(0).forEach(d => { d.open = false; }); });
  paint(false);
}
