/* Creator panel: connects the pure functions in creator.js with the page. */
'use strict';
(() => {
const C = Creator, PAGE = 60;
const REASONS = {question: 'Beginnt mit einer Frage', hook: 'Starker Einstieg', number: 'Konkrete Zahl', topic: 'Trifft das Hauptthema', pace: 'Hohes Tempo', ending: 'Klares Ende'};
const PROBLEMS = {few: 'YouTube braucht mindestens drei Kapitel.', start: 'Das erste Kapitel muss bei 00:00 beginnen.', order: 'Die Zeiten müssen aufsteigend sein.', short: 'Jedes Kapitel muss mindestens 10 Sekunden dauern.', title: 'Ein Kapitel hat noch keinen Titel.'};
let source = null, cues = [], undo = [], page = 0, tab = 'captions', chapters = [], clips = [], stale = {}, language = '';
const say = key => put('creator-status', key);
const el = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text !== undefined) n.textContent = text; return n; };
const button = (label, cls, title) => { const b = el('button', cls, label); b.type = 'button'; if (title) { b.title = title; b.setAttribute('aria-label', title); } return b; };
const videoId = () => resultRequest?.mode === 'url' ? (source?.video_id || youtubeKey(resultRequest.url)) : '';
const watch = ms => 'https://www.youtube.com/watch?v=' + videoId() + '&t=' + Math.floor(ms / 1000) + 's';
const end = () => cues.length ? cues[cues.length - 1].e : 0;
const name = () => (source?.title || 'TranscriptFlow').replace(/\.[a-z0-9]{2,4}$/i, '').replace(/[^\p{L}\p{M}\p{N} _-]+/gu, ' ').replace(/\s+/g, ' ').trim().slice(0, 70) || 'TranscriptFlow';
function download(suffix, text) {
  const u = URL.createObjectURL(new Blob([text], {type: 'text/plain;charset=utf-8'})), a = document.createElement('a');
  a.href = u; a.download = name() + suffix; document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(u), 5000);
  say('Datei zum Speichern bereit.');
}
const copy = text => text && copyText(text, null, 'creator-status');

function load() {
  source = data; cues = C.parse(data?.cues); undo = []; page = 0; chapters = []; clips = [];
  language = data ? (C.lang(data.language) || C.detect(cues.length ? cues : textCues(), '')) : '';
  stale = {chapters: true, clips: true, publish: true, prompts: true};
  $('find').value = ''; $('replace').value = ''; say('');
  if (!cues.length && !['publish', 'prompts'].includes(tab)) tab = data ? 'publish' : 'captions';
  else if (cues.length && source.fresh !== false) tab = 'captions';
  if (language && [...$('prompt-language').options].some(o => o.value === language)) $('prompt-language').value = language;
  render();
}
/* Documents have no times: paragraphs feed keyword analysis only, never subtitle exports. */
const textCues = () => (data?.content || '').split(/\n+/).filter(t => t.trim()).map(t => ({s: 0, e: 1, t, w: null}));
const analysed = () => cues.length ? cues : textCues();

function render() {
  const timed = cues.length > 0;
  $('go-creator').hidden = !data; $('creator-empty').hidden = !!data; $('ctabs').hidden = !data; $('stats').hidden = !timed;
  for (const b of $('ctabs').children) {
    const t = b.dataset.tab, needs = ['captions', 'chapters', 'clips'].includes(t);
    b.disabled = needs && !timed; b.title = b.disabled ? tr('Dieser Text hat keine Zeitmarken.') : '';
    b.setAttribute('aria-pressed', String(t === tab)); $('c-' + t).hidden = !data || t !== tab;
  }
  $('marker-panel').hidden = !data || !['chapters', 'clips'].includes(tab);
  if (!data) return;
  if (timed) renderStats();
  if (tab === 'captions') { renderCues(); renderPreview(); }
  if (tab === 'chapters') { if (stale.chapters) suggest(); else renderChapters(); }
  if (tab === 'clips') { if (stale.clips) findClips(); renderClips(); }
  if (tab === 'publish') { if (stale.publish) draft(); }
  if (tab === 'prompts') renderPrompt();
}
function renderStats() {
  const s = C.stats(cues, language), n = v => v.toLocaleString(TF.locale);
  $('stat-duration').textContent = C.stamp(s.duration); $('stat-wpm').textContent = n(s.wpm); $('stat-fillers').textContent = n(s.fillers);
  $('stat-pause').textContent = n(Math.round(s.pause / 100) / 10) + ' s'; $('stat-pause').title = tr('Beginnt bei') + ' ' + C.stamp(s.pauseAt);
  $('stat-reading').textContent = n(s.reading) + ' min'; $('remove-fillers').disabled = !s.fillers; $('undo').disabled = !undo.length;
}

// ---- captions ----
/* Every edit goes through here, so transcript, SRT, VTT and creator tools never disagree. */
function apply(next, message, keepRows) {
  undo.push(cues); if (undo.length > 60) undo.shift();
  commit(next, message, keepRows);
}
function commit(next, message, keepRows) {
  cues = next; stale = {chapters: stale.chapters || !chapters.touched, clips: true, publish: true, prompts: true};
  const list = C.format(cues, 'original'), head = data.text.split('\n\n', 1)[0];
  data.cues = cues.map(c => [c.s, c.e, c.t, c.w || 0]); data.content = C.content(cues);
  data.text = data.text.includes('\n\n') ? head + '\n\n' + data.content : data.content;
  data.srt = C.toSrt(list); data.vtt = C.toVtt(list);
  $('output').value = data.text; $('count').textContent = wordCount(data.text); dirty = true;
  if (translation) transStatus('Das Original wurde geändert. Übersetzung bei Bedarf neu erstellen.');
  updateExport(); say(message || 'Änderung übernommen.');
  if (keepRows) { renderStats(); renderPreview(); } else render();
}
function visible() {
  const q = $('find').value.toLocaleLowerCase();
  const rows = cues.map((c, i) => i);
  return q ? rows.filter(i => cues[i].t.toLocaleLowerCase().includes(q)) : rows;
}
function renderCues(focus) {
  const rows = visible(), pages = Math.max(1, Math.ceil(rows.length / PAGE)), box = $('cue-list');
  page = Math.min(page, pages - 1); box.replaceChildren();
  for (const i of rows.slice(page * PAGE, page * PAGE + PAGE)) {
    const c = cues[i], row = el('div', 'cue'); row.setAttribute('role', 'listitem');
    let t;
    if (videoId()) { t = el('a', 'cue-time', C.stamp(c.s)); t.href = watch(c.s); t.target = '_blank'; t.rel = 'noopener noreferrer'; t.title = tr('Stelle auf YouTube öffnen'); }
    else t = el('span', 'cue-time', C.stamp(c.s));
    const input = el('input'); input.type = 'text'; input.dir = 'auto'; input.value = c.t.replace(/\s+/g, ' '); input.dataset.i = i; input.spellcheck = true; input.lang = language; input.setAttribute('aria-label', tr('Untertitel bei') + ' ' + C.stamp(c.s));
    input.onchange = () => { if (input.value.replace(/\s+/g, ' ').trim() !== cues[i].t.replace(/\s+/g, ' ')) apply(C.setText(cues, i, input.value), '', !!input.value.trim()); };
    input.onkeydown = e => { if (e.key === 'Enter') { e.preventDefault(); const all = [...box.querySelectorAll('input')], n = all[all.indexOf(input) + (e.shiftKey ? -1 : 1)]; if (n) n.focus(); else input.blur(); } };
    const cut = button('✂', 'icon', tr('An der Schreibmarke teilen')), join = button('⤵', 'icon', tr('Mit nächster Zeile verbinden')), del = button('×', 'icon', tr('Zeile löschen'));
    let caret = 0; input.addEventListener('blur', () => { caret = input.selectionStart; });
    cut.onclick = () => { const next = C.split(cues, i, caret); if (next) { apply(next); renderCues(i + 1); } else say('Setze die Schreibmarke zuerst zwischen zwei Wörter.'); };
    join.disabled = i + 1 >= cues.length; join.onclick = () => { apply(C.merge(cues, i)); renderCues(i); };
    del.onclick = () => { apply(C.setText(cues, i, '')); renderCues(Math.min(i, cues.length - 1)); };
    row.append(t, input, cut, join, del); box.append(row);
  }
  if (!rows.length) box.append(el('p', 'hint', tr('Keine passende Zeile gefunden.')));
  $('pager').hidden = pages < 2; $('page-info').textContent = (page + 1) + ' / ' + pages; $('page-prev').disabled = !page; $('page-next').disabled = page + 1 >= pages;
  $('replace-all').disabled = !$('find').value || !rows.length;
  if (focus !== undefined) box.querySelector('input[data-i="' + focus + '"]')?.focus();
}
const preset = () => C.format(cues, $('preset').value);
function renderPreview() {
  const list = preset(), box = $('caption-preview'), p = $('preset').value; box.replaceChildren();
  for (const c of list.slice(0, 4)) { const d = el('div', 'sample'); d.append(el('span', 'cue-time', C.stamp(c.s))); const text = el('span', '', c.lines.join('\n')); text.dir = 'auto'; d.append(text); box.append(d); }
  $('preset-hint').textContent = list.length.toLocaleString(TF.locale) + ' ' + tr('Untertitel') + (p === 'original' ? '' : ' · ' + tr(C.exactTiming(cues) ? 'Echte Wortzeiten' : 'Wortzeiten geschätzt'));
}
$('find').oninput = () => { page = 0; renderCues(); };
$('replace-all').onclick = () => { const r = C.replaceAll(cues, $('find').value, $('replace').value); if (r.count) { apply(r.cues); $('creator-status').textContent = r.count + ' × ' + tr('ersetzt'); } };
$('remove-fillers').onclick = () => { const r = C.removeFillers(cues, language); if (r.count) { apply(r.cues); $('creator-status').textContent = r.count + ' ' + tr('Fülllaute entfernt. Rückgängig ist möglich.'); } };
$('undo').onclick = () => { if (undo.length) commit(undo.pop(), 'Rückgängig gemacht.'); };
$('page-prev').onclick = () => { page--; renderCues(); $('cue-list').scrollTop = 0; }; $('page-next').onclick = () => { page++; renderCues(); $('cue-list').scrollTop = 0; };
$('preset').onchange = () => { renderPreview(); saveSetting('caption_preset', $('preset').value); };
const captionFile = () => $('caption-format').value === 'vtt' ? C.toVtt(preset()) : C.toSrt(preset());
$('save-captions').onclick = () => download(({original: '', youtube: ' - YouTube', shorts: ' - Shorts', word: ' - Wort'})[$('preset').value] + '.' + $('caption-format').value, captionFile());
$('copy-captions').onclick = () => copy(captionFile());

// ---- chapters ----
function suggest() {
  chapters = C.chapters(cues, language, Number($('chapter-count').value) || 0); stale.chapters = false; stale.publish = true;
  if (chapters.length && !chapters[0].title) chapters[0].title = tr('Einleitung');
  renderChapters();
}
function touched() { chapters.touched = true; stale.publish = true; notice(); }
function notice() {
  const p = C.chapterProblems(chapters, end()), box = $('chapter-notice');
  box.textContent = cues.length && end() < 30000 ? tr('Für Kapitel ist dieses Video zu kurz (mindestens 30 Sekunden).') : p.length ? p.map(k => tr(PROBLEMS[k])).join(' ') : tr('Die Kapitel erfüllen die Vorgaben von YouTube.');
  box.classList.toggle('ok', !p.length); $('copy-chapters').disabled = !chapters.length;
}
function renderChapters() {
  const box = $('chapter-list'), long = end() >= 3600000; box.replaceChildren();
  chapters.forEach((c, i) => {
    const row = el('div', 'chapter'), t = el('input', 'time'), title = el('input'), del = button('×', 'icon', tr('Kapitel löschen'));
    t.value = C.stamp(c.s, long); t.setAttribute('aria-label', tr('Beginn')); t.inputMode = 'numeric'; title.value = c.title; title.dir = 'auto'; title.maxLength = 100; title.setAttribute('aria-label', tr('Titel'));
    t.onchange = () => { const v = C.parseStamp(t.value); if (v === null || v > end()) { t.value = C.stamp(c.s, long); say('Bitte eine Zeit im Format 01:30 eingeben.'); return; } c.s = v; const keep = chapters.sort((a, b) => a.s - b.s); chapters = keep; touched(); renderChapters(); };
    title.oninput = () => { c.title = title.value; touched(); };
    del.onclick = () => { chapters.splice(i, 1); touched(); renderChapters(); };
    row.append(t, title, del); box.append(row);
  });
  notice();
}
$('suggest-chapters').onclick = $('chapter-count').onchange = () => { if (chapters.touched && !confirm(tr('Deine geänderten Kapitel durch neue Vorschläge ersetzen?'))) return; suggest(); };
$('add-chapter').onclick = () => { let at = 0, gap = -1; const s = chapters.map(c => c.s).concat(end()); for (let i = 0; i + 1 < s.length; i++) if (s[i + 1] - s[i] > gap) { gap = s[i + 1] - s[i]; at = Math.floor((s[i] + gap / 2) / 1000) * 1000; } const c = {s: chapters.length ? at : 0, title: ''}; chapters.push(c); chapters.sort((a, b) => a.s - b.s); touched(); renderChapters(); $('chapter-list').children[chapters.indexOf(c)]?.querySelectorAll('input')[1].focus(); };
$('copy-chapters').onclick = () => copy(C.chapterText(chapters));

// ---- clips ----
function findClips() { const [a, b] = $('clip-length').value.split('-').map(Number); clips = C.clips(cues, language, a, b); stale.clips = false; }
function renderClips() {
  const box = $('clip-list'); box.replaceChildren();
  if (!clips.length) box.append(el('p', 'hint', tr('Kein passender Ausschnitt in dieser Länge gefunden.')));
  clips.forEach((c, i) => {
    const card = el('article', 'clip'), head = el('div', 'clip-head'), text = el('p', '', c.text), row = el('div', 'button-row');
    head.append(el('strong', '', C.stamp(c.s) + ' – ' + C.stamp(c.e)), el('span', 'hint', Math.round((c.e - c.s) / 1000) + ' s'));
    for (const r of c.reasons) head.append(el('span', 'chip', tr(REASONS[r])));
    text.dir = 'auto';
    if (videoId()) { const a = el('a', 'linkbutton', tr('Auf YouTube ansehen')); a.href = watch(c.s); a.target = '_blank'; a.rel = 'noopener noreferrer'; row.append(a); }
    const srt = button(tr('Untertitel für den Ausschnitt (.srt)'), 'secondary'), txt = button(tr('Text kopieren'), 'secondary');
    srt.onclick = () => download(' - Short ' + (i + 1) + '.srt', C.toSrt(C.format(C.cut(cues, c.s, c.e), 'shorts'))); txt.onclick = () => copy(c.text);
    row.append(txt, srt); card.append(head, text, row); box.append(card);
  });
}
$('clip-length').onchange = () => { findClips(); renderClips(); };
function markers() {
  if (stale.chapters) { chapters = C.chapters(cues, language, 0); stale.chapters = false; }
  if (stale.clips) findClips();
  return chapters.map(c => ({s: c.s, title: c.title || tr('Kapitel')})).concat(clips.map((c, i) => ({s: c.s, e: c.e, clip: true, title: 'Short ' + (i + 1) + ': ' + c.text.slice(0, 60)}))).sort((a, b) => a.s - b.s);
}
$('save-edl').onclick = () => download(' - Marken.edl', C.edl(markers(), Number($('fps').value), name()));
$('save-csv').onclick = () => download(' - Marken.csv', C.csv(markers()));
$('fps').onchange = () => saveSetting('frame_rate', $('fps').value);

// ---- publish and prompts ----
function draft() {
  if (cues.length && stale.chapters) { chapters = C.chapters(cues, language, 0); stale.chapters = false; if (chapters.length && !chapters[0].title) chapters[0].title = tr('Einleitung'); }
  const list = C.keywords(analysed(), language, 20), usable = chapters.length && !C.chapterProblems(chapters, end()).length;
  $('tags').value = C.tags(list); tagsHint();
  $('description').value = [tr('[Worum geht es? Was hat man davon?]'), usable ? tr('Kapitel') + ':\n' + C.chapterText(chapters) : '', C.hashtags(list.filter(k => !/\s/.test(k.text)).concat(list.filter(k => /\s/.test(k.text))))].filter(Boolean).join('\n\n');
  stale.publish = false;
}
function tagsHint() { const n = $('tags').value.length; $('tags-hint').textContent = n + ' / 500 ' + tr('Zeichen'); $('tags-hint').classList.toggle('warn', n > 500); }
$('tags').oninput = tagsHint;
$('copy-tags').onclick = () => copy($('tags').value); $('copy-description').onclick = () => copy($('description').value);
function renderPrompt() {
  const o = $('prompt-language').selectedOptions[0], ok = chapters.length && !C.chapterProblems(chapters, end()).length;
  const text = C.prompt($('task').value, {ui: TF.locale, output: TF.locale === 'de' ? o?.textContent.split(' · ')[0] : o?.dataset.en, audience: $('audience').value, title: source?.title, chapters: ok ? C.chapterText(chapters) : '', text: data.content || data.text});
  $('prompt').value = text;
  $('prompt-hint').textContent = text.length.toLocaleString(TF.locale) + ' ' + tr('Zeichen') + (text.length > 120000 ? ' · ' + tr('Sehr lang: Manche KI-Dienste kürzen den Text.') : '');
}
$('task').onchange = $('prompt-language').onchange = $('audience').oninput = renderPrompt;
$('copy-prompt').onclick = () => copy($('prompt').value);

$('go-creator').onclick = () => { $('creator').scrollIntoView({behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth'}); $('ctabs').querySelector('[aria-pressed=true]').focus({preventScroll: true}); };
for (const b of $('ctabs').children) b.onclick = () => { tab = b.dataset.tab; say(''); render(); };
for (let n = 3; n <= 20; n++) $('chapter-count').add(new Option(String(n), String(n)));
function promptLanguages() {
  const s = $('prompt-language'), v = s.value || TF.locale; s.replaceChildren();
  for (const code of languages) { const o = new Option(languageName(code), code); try { o.dataset.en = new Intl.DisplayNames(['en'], {type: 'language'}).of(code); } catch (e) { o.dataset.en = code; } s.add(o); }
  s.value = v;
}
promptLanguages();
document.addEventListener('tf-data', load);
document.addEventListener('tf-locale-changed', () => { promptLanguages(); if (data) render(); });
document.addEventListener('tf-settings', e => { if (e.detail.caption_preset) $('preset').value = e.detail.caption_preset; if (e.detail.frame_rate) $('fps').value = e.detail.frame_rate; });
render();
})();
