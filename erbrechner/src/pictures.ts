/* Familienbaum und Erbfluss als SVG. Reine Funktionen: Daten hinein, Text heraus. Alle Texte kommen bereits maskiert. */
export type Look = 'f' | 'm' | 'x';
export interface Person { id: string; name: string; note?: string; share?: string; look: Look; tone: [string, string]; late?: boolean; aria: string }
export interface Unit { p: Person; kids: Person[] }
export interface Tree { top?: string; grand: Person[]; parents: Person[]; me: Person; mate: Person | null; sibs: Unit[]; kids: Unit[] }

const LINE = '#8A959D', R = 26;
/** Kopf und Schultern, in einem Feld von 24 mal 24. */
export function avatar(look: Look, ink: string, skin: string): string {
  const body = `<path d="M3.6 22c.5-5.2 3.8-7.6 8.4-7.6s7.900 2.400 8.400 7.600z" fill="${ink}"/>`;
  if (look === 'f') return `<path d="M6.300 15.600C5.400 9.500 6.300 2.900 12 2.900s6.600 6.600 5.700 12.700z" fill="${ink}"/>${body}<path d="M8.700 8.700c1.900-.2 3.400-1 4.300-2.200.6 1 1.300 1.700 2.300 2.100.1 3-1.300 4.900-3.300 4.900s-3.400-1.800-3.300-4.800z" fill="${skin}"/>`;
  if (look === 'm') return `${body}<circle cx="12" cy="8.300" r="4.900" fill="${ink}"/><path d="M8.600 8.500c2.300.1 4-.5 5-1.700.5.8 1 1.200 1.800 1.500.2 2.900-1.400 4.700-3.400 4.700s-3.500-1.700-3.400-4.500z" fill="${skin}"/>`;
  return `${body}<circle cx="12" cy="8.300" r="4.700" fill="${ink}"/>`;
}
const wrap = (text: string, max: number): string[] => {
  const out: string[] = [''];
  for (const w of (text.length > max ? text.replace('Lebensgefähr', 'Lebens-gefähr') : text).split(/(?<=[\s/-])/)) { const i = out.length - 1; if (out[i] && (out[i] + w).trim().length > max) out.push(w); else out[i] += w; }
  const lines = out.map(x => x.trim()).filter(Boolean).slice(0, 2), cut = (x: string) => x.length > max + 2 ? `${x.slice(0, max)}…` : x;
  return lines.map(cut);
};
const unmask = (v: string) => v.replace(/&#(\d+);/g, (_, n) => String.fromCharCode(Number(n)));
const mask = (v: string) => v.replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`);

export function treeSvg(t: Tree, width: number, rtl: boolean, label: string, big = false): string {
  const W = Math.round(Math.min(width, 860) / (big ? 1.18 : 1)), cols = Math.max(3, Math.floor(W / 94)), cw = Math.min(W / cols, 124);
  let lines = '', nodes = '', y = 2;
  const fx = (x: number) => (rtl ? W - x : x).toFixed(1);
  const line = (...pts: [number, number][]) => { lines += `<path d="M${pts.map(([x, v]) => `${fx(x)} ${v.toFixed(1)}`).join('L')}"/>`; };
  const nameLines = (p: Person, w: number) => wrap(unmask(p.name), Math.floor(w / 7.9));
  const height = (p: Person, w: number) => R * 2 + 6 + nameLines(p, w).length * 18 + (p.note ? 17 : 0) + (p.share ? 22 : 0);
  const node = (p: Person, x: number, top: number, w: number) => {
    let v = top + R * 2 + 19;
    const row = (text: string, cls: string, step: number) => { const o = `<text class="${cls}" x="${fx(x)}" y="${v}" text-anchor="middle">${text}</text>`; v += step; return o; };
    const text = nameLines(p, w).map(l => row(mask(l), 'n', 18)).join('') + (p.note ? row(p.note, 'o', 17) : '') + (p.share ? (v += 3, row(p.share, 's', 20)) : '');
    const h = height(p, w);
    nodes += `<g class="ef-p" role="button" tabindex="0" data-act="person:${p.id}" aria-label="${p.aria}"><rect class="hit" x="${(Number(fx(x)) - w / 2 + 2).toFixed(1)}" y="${top - 2}" width="${(w - 4).toFixed(1)}" height="${h + 6}" rx="12"/><circle cx="${fx(x)}" cy="${top + R}" r="${R}" fill="${p.tone[0]}" stroke="${p.tone[1]}" stroke-width="2"${p.late ? ' stroke-dasharray="5 4"' : ''}/><g transform="translate(${(Number(fx(x)) - 18).toFixed(1)} ${top + 6}) scale(1.5)">${avatar(p.look, p.tone[1] === p.tone[0] ? '#fff' : p.tone[1], p.tone[0])}</g><g class="ef-pen" transform="translate(${(Number(fx(x)) + (rtl ? -21 : 21)).toFixed(1)} ${top + R + 18})"><circle r="10" fill="#245A91" stroke="#fff" stroke-width="2"/><path d="M-4 4l.8-3L2-4.200 4.200-2-1 3.200z" fill="#fff"/></g>${text}</g>`;
  };
  const rowH = (list: Person[], w: number) => Math.max(...list.map(p => height(p, w)));
  if (t.top) { nodes += wrap(unmask(t.top), Math.floor(W / 8.4)).map((l, i) => `<text class="s" x="${W / 2}" y="${y + 18 + i * 22}" text-anchor="middle">${mask(l)}</text>`).join(''); y += 34 + (unmask(t.top).length > W / 8.4 ? 22 : 0); }
  /* Großeltern und Eltern */
  const dx = Math.min(W / 4, 150), px = [W / 2 - dx, W / 2 + dx], gw = Math.min(dx, cw), gh = rowH(t.grand, gw), yg = y, yp = y + gh + 22;
  t.grand.forEach((p, i) => node(p, px[i >> 1] + (i % 2 ? 1 : -1) * dx / 2, yg, gw));
  px.forEach(x => { line([x - dx / 2 + R, yg + R], [x + dx / 2 - R, yg + R]); line([x, yg + R], [x, yp]); });
  t.parents.forEach((p, i) => node(p, px[i], yp, Math.min(dx * 1.6, 150)));
  line([px[0] + R, yp + R], [px[1] - R, yp + R]);
  y = yp + rowH(t.parents, Math.min(dx * 1.6, 150)) + 14;
  const span = (u: Unit) => Math.max(1, u.kids.length), size = (list: Unit[]) => list.reduce((a, u) => a + span(u), 0);

  /** Eine Gruppe unter einer Sammellinie; passt sie nicht in eine Reihe, führt links eine Schiene zu jeder Reihe. */
  const group = (units: Unit[], ox: number, oy: number, tail: Person[] = []): { x: number; mid: number; row: number; rowEnd: number } => {
    const total = size(units) + tail.length;
    if (total <= cols) {
      const top = y + 14; let c = (W - total * cw) / 2, sub = 0; const xs: number[] = [];
      const heads = [...units.map(u => u.p), ...tail], h = rowH(heads, cw), yk = top + h + 26;
      for (const u of units) {
        const x = c + span(u) * cw / 2; xs.push(x); node(u.p, x, top, cw); line([x, y], [x, top]);
        if (u.kids.length) { line([x, top + height(u.p, cw) + 2], [x, yk - 12]); u.kids.forEach((k, i) => { const kx = x + (i - (u.kids.length - 1) / 2) * cw; node(k, kx, yk, cw); line([kx, yk - 12], [kx, yk]); }); line([x - (u.kids.length - 1) / 2 * cw, yk - 12], [x + (u.kids.length - 1) / 2 * cw, yk - 12]); sub = Math.max(sub, rowH(u.kids, cw) + 26); }
        c += span(u) * cw;
      }
      tail.forEach((p, i) => { const x = c + cw / 2 + i * cw; if (!i) { xs.push(x); line([x, y], [x, top]); } node(p, x, top, cw); });
      line([ox, oy], [ox, y]); line([Math.min(ox, ...xs), y], [Math.max(ox, ...xs), y]);
      const me = c + cw / 2; y = top + h + sub + 14;
      return { x: me, mid: tail.length > 1 ? me + cw / 2 : me, row: top, rowEnd: top + h };
    }
    const rail = 4, L = 12, per = Math.max(2, Math.floor((W - L) / 88)), cc = (W - L) / per, at = (i: number) => L + cc * (i + .5), start = y;
    line([ox, oy], [ox, y], [rail, y]);
    const alive = units.filter(u => !u.kids.length).map(u => u.p); let end = y, me = 0, row = 0, rowEnd = 0;
    const put = (list: Person[], bus: number) => { const top = y + 14, h = rowH(list, cc); list.forEach((p, i) => { node(p, at(i), top, cc); if (i <= bus) line([at(i), y], [at(i), top]); }); line([rail, y], [at(bus), y]); end = y; const o = [top, top + h]; y = top + h + 14; return o; };
    for (let i = 0; i < alive.length; i += per) { const l = alive.slice(i, i + per); put(l, l.length - 1); }
    for (const u of units.filter(x => x.kids.length)) {
      const bend = L + cc;
      for (let i = 0; i < u.kids.length; i += per - 1) {
        const k = u.kids.slice(i, i + per - 1), first = !i, top = y + 14, list = first ? [u.p, ...k] : k, h = rowH(list, cc);
        if (first) { node(u.p, at(0), top, cc); line([rail, y], [at(0), y], [at(0), top]); end = y; line([at(0) + R, top + R], [bend, top + R], [bend, top - 8]); } else line([bend, start], [bend, start]);
        k.forEach((p, j) => { node(p, at(j + 1), top, cc); line([at(j + 1), top - 8], [at(j + 1), top]); });
        line([bend, top - 8], [at(k.length), top - 8]);
        if (i + per - 1 < u.kids.length) line([bend, top + R], [bend, top + h + 14 + 14 - 8]);
        y = top + h + 14;
      }
    }
    if (tail.length) { const o = put(tail, 0); me = at(0); row = o[0]; rowEnd = o[1]; }
    line([rail, start], [rail, end]);
    return { x: me, mid: tail.length > 1 ? me + cc / 2 : me, row, rowEnd };
  };
  const self = group(t.sibs, W / 2, yp + R, t.mate ? [t.me, t.mate] : [t.me]);
  if (t.mate) line([self.x + R, self.row + R], [self.mid * 2 - self.x - R, self.row + R]);
  if (t.kids.length) { y += 8; group(t.kids, self.mid, t.mate ? self.row + R : self.rowEnd + 2); }
  const H = Math.ceil(y);
  return `<svg class="ef-tree${big ? ' is-large' : ''}" viewBox="0 0 ${W} ${H}" width="${Math.round(W * (big ? 1.18 : 1))}" height="${Math.round(H * (big ? 1.18 : 1))}" role="group" aria-label="${label}"><g fill="none" stroke="${LINE}" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${lines}</g>${nodes}</svg>`;
}

export interface Stream { name: string; value: number; text: string; color: string }
/** Buchstabe und Punkte aus dem Originalsignet (public/brand/signet.svg), unverändert eingebettet; die dunkle Fläche ist hier der Kreis im Ring, damit es auch im Druck sofort da ist. */
const SIGNET = '<g transform="translate(312.50 774.00) scale(0.75002)"><path d="M468.0 -349.0V-12.0Q468.0 -7.0 464.5 -3.5Q461.0 0.0 456.0 0.0H364.0Q359.0 0.0 355.5 -3.5Q352.0 -7.0 352.0 -12.0V-44.0Q352.0 -47.0 350.0 -47.5Q348.0 -48.0 346.0 -46.0Q297.0 8.0 204.0 8.0Q129.0 8.0 80.5 -30.0Q32.0 -68.0 32.0 -143.0Q32.0 -221.0 86.5 -264.5Q141.0 -308.0 240.0 -308.0H347.0Q352.0 -308.0 352.0 -313.0V-337.0Q352.0 -376.0 329.0 -397.5Q306.0 -419.0 260.0 -419.0Q222.0 -419.0 198.5 -405.5Q175.0 -392.0 169.0 -368.0Q166.0 -356.0 155.0 -358.0L58.0 -370.0Q53.0 -371.0 49.5 -373.5Q46.0 -376.0 47.0 -380.0Q55.0 -441.0 112.5 -480.0Q170.0 -519.0 257.0 -519.0Q320.0 -519.0 368.0 -497.0Q416.0 -475.0 442.0 -436.5Q468.0 -398.0 468.0 -349.0ZM352.0 -176.0V-223.0Q352.0 -228.0 347.0 -228.0H263.0Q210.0 -228.0 179.5 -208.0Q149.0 -188.0 149.0 -151.0Q149.0 -119.0 172.5 -101.5Q196.0 -84.0 233.0 -84.0Q282.0 -84.0 317.0 -110.0Q352.0 -136.0 352.0 -176.0Z" fill="#FAFAF8"/><circle cx="155.5" cy="-657.0" r="81.65" fill="#D8412A"/><circle cx="344.5" cy="-657.0" r="81.65" fill="#2266B2"/></g>';
/** Das Erbe als Fluss, wie in ErbFlow 0.17: links der Ring mit dem Signet, rechts die Personen. Jeder Arm ist genau so breit wie der Anteil. */
export function riverSvg(list: Stream[], width: number, rtl: boolean, head: string, total: string, label: string, big = false): string {
  const k = big ? 1.18 : 1, W = Math.round(Math.min(width, 760) / k), items = list.filter(x => x.value > 0);
  if (!items.length) return '';
  const S = 108, ring = 41, src = 92, from = src + 6, text = Math.min(W * .47, 250), to = W - text;
  const thick = items.map(x => S * x.value / 100), rows = thick.map(h => Math.max(56, h + 14)), H = Math.max(142, rows.reduce((a, b) => a + b, 0));
  const fx = (x: number) => (rtl ? W - x : x).toFixed(1), m = (from + to) / 2, cx = src / 2, top = (H - 134) / 2, cy = top + ring + 2;
  let a = (H - S) / 2, b = (H - rows.reduce((x, r) => x + r, 0)) / 2, angle = 0, out = '', arcs = '', words = '';
  const at = (v: number) => { const w = v / 50 * Math.PI - Math.PI / 2; return `${(Number(fx(cx)) + (ring - 4) * Math.cos(w)).toFixed(2)} ${(cy + (ring - 4) * Math.sin(w)).toFixed(2)}`; };
  items.forEach((x, i) => {
    const h = Math.max(thick[i], 1.5), c = b + rows[i] / 2, e = c - h / 2;
    out += `<path d="M${fx(from)} ${a.toFixed(1)}C${fx(m)} ${a.toFixed(1)} ${fx(m)} ${e.toFixed(1)} ${fx(to)} ${e.toFixed(1)}v${h.toFixed(1)}C${fx(m)} ${(e + h).toFixed(1)} ${fx(m)} ${(a + h).toFixed(1)} ${fx(from)} ${(a + h).toFixed(1)}z" fill="${x.color}"/>`;
    arcs += x.value > 99.99 ? `<circle cx="${fx(cx)}" cy="${cy}" r="${ring - 4}" stroke="${x.color}"/>` : `<path d="M${at(angle)}A${ring - 4} ${ring - 4} 0 ${x.value > 50 ? 1 : 0} 1 ${at(angle + x.value)}" stroke="${x.color}"/>`;
    const max = Math.floor((text - 12) / 8.2), n = unmask(x.name), short = n.length > max ? `${n.slice(0, max - 1)}…` : n;
    words += `${i ? `<path d="M${fx(to + 10)} ${b.toFixed(1)}H${fx(W)}" stroke="#686F75" stroke-width="1"/>` : ''}<text class="n" x="${fx(to + 10)}" y="${(c - 3).toFixed(1)}">${mask(short)}</text><text class="o" x="${fx(to + 10)}" y="${(c + 16).toFixed(1)}">${x.text}</text>`;
    a += thick[i]; b += rows[i]; angle += x.value;
  });
  const source = `<circle cx="${fx(cx)}" cy="${cy}" r="${ring - 4}" fill="none" stroke="#D8D2C7" stroke-width="8"/><g fill="none" stroke-width="8">${arcs}</g><circle cx="${fx(cx)}" cy="${cy}" r="${ring - 8}" fill="#1E2328"/><svg x="${(Number(fx(cx)) - 29).toFixed(1)}" y="${cy - 29}" width="58" height="58" viewBox="0.00 0.00 1000.00 1000.00" aria-hidden="true">${SIGNET}</svg><text class="n" x="${fx(cx)}" y="${top + 106}" text-anchor="middle">${head}</text><text class="t" x="${fx(cx)}" y="${top + 126}" text-anchor="middle">${total}</text>`;
  return `<svg class="ef-river" viewBox="0 0 ${W} ${H.toFixed(0)}" width="${Math.round(W * k)}" height="${Math.round(H * k)}" role="img" aria-label="${label}">${out}${source}${words}</svg>`;
}
