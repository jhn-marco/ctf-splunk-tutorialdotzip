function ctfSeries(n) {
  const num = Number(n);
  if (num < 100) return { key:'Warm-up', label:'Warm-up' };
  const base = Math.floor(num / 100) * 100;
  return { key: base + (base === 200 ? ' · Cloud / AWS' : base === 300 ? ' · Endpoint / AD' : ' series'), label: String(base) };
}
function ctfAvailablePoints() {
  const s = ctfScoreData || {};
  return Math.max(0, (s.earned || 0) - (s.hintSpent || 0));
}
function ctfNextHint(q) {
  return ((q && q.hints) || []).find(h => !h.purchased) || null;
}
function renderCTFScore() {
  const s = ctfScoreData || { earned:0, max:0, solved:0, total:0, hintSpent:0 };
  const pct = s.max ? Math.round((s.earned / s.max) * 100) : 0;
  $('ctfScore').innerHTML = `
    <div class="ctf-score-top"><span>Solved points (net)</span><span class="ctf-score-val">${s.earned} / ${s.max}</span></div>
    <div class="ctf-score-bar"><div class="ctf-score-fill" style="width:${pct}%"></div></div>
    <div class="ctf-score-sub">${s.solved} / ${s.total} solved · ${pct}%<br>Hint spend ${s.hintSpent} pts · Available to spend ${ctfAvailablePoints()} pts</div>`;
}
function updateCTFCounts() {
  const solved = ctfQuestions.filter(t => t.status === 'solved').length;
  $('ctfCountAll').textContent = ctfQuestions.length;
  $('ctfCountUnsolved').textContent = ctfQuestions.length - solved;
  $('ctfCountSolved').textContent = solved;
}
function setCTFTab(tab) {
  if (!['all', 'unsolved', 'solved'].includes(tab)) return;
  ctfTab = tab;
  document.querySelectorAll('[data-ctf-tab]').forEach(btn => btn.classList.toggle('active', btn.dataset.ctfTab === tab));
  renderCTFList();
}
function ctfMatchesTab(t) {
  if (ctfTab === 'unsolved') return t.status !== 'solved';
  if (ctfTab === 'solved') return t.status === 'solved';
  return true;
}
function renderCTFList() {
  renderCTFScore();
  updateCTFCounts();
  document.querySelectorAll('[data-ctf-tab]').forEach(btn => btn.classList.toggle('active', btn.dataset.ctfTab === ctfTab));
  const q = $('search').value.trim().toLowerCase();
  const rows = ctfQuestions
    .filter(ctfMatchesTab)
    .filter(t => !q || String(t.number).includes(q) || (t.question || '').toLowerCase().includes(q));
  if (!rows.length) {
    const empty = ctfQuestions.length
      ? (ctfTab === 'solved' ? 'No solved questions yet. Submit a correct flag to see it here.'
        : ctfTab === 'unsolved' ? 'No unsolved questions left.'
        : 'No questions match this filter.')
      : (ctfLoadError || 'CTF content is not loaded.');
    $('list').innerHTML = `<div class="empty-list">${esc(empty)}</div>`;
    return;
  }
  const groups = [];
  const byGroup = new Map();
  rows.forEach(t => {
    const name = ctfSeries(t.number).key;
    if (!byGroup.has(name)) { const g = { level:name, items:[] }; byGroup.set(name, g); groups.push(g); }
    byGroup.get(name).items.push(t);
  });
  let html = '';
  groups.forEach(g => {
    const collapsed = collapsedLevels.has('ctf:' + g.level);
    const panelId = 'group-ctf-' + g.level.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
    html += `<div class="group">
      <button type="button" class="group-toggle" data-ctf-toggle="${esc(g.level)}" aria-expanded="${collapsed ? 'false' : 'true'}" aria-controls="${esc(panelId)}" title="${esc(g.level)}">
        <span class="group-chevron" aria-hidden="true">${collapsed ? '▸' : '▾'}</span>
        <span class="group-name">${esc(g.level)}</span>
        <span class="group-count">${g.items.length}</span>
      </button>
      <div class="group-items" id="${esc(panelId)}" ${collapsed ? 'hidden' : ''}>`;
    g.items.forEach(t => {
      const solved = t.status === 'solved';
      const meta = solved
        ? `Solved · +${t.points} pts${t.hintSpent ? ` (−${t.hintSpent} hints)` : ''}`
        : `${t.basePoints} pts${t.bonusPoints ? ` (+${t.bonusPoints} optional)` : ''}${t.hintSpent ? ` · ${t.hintSpent} hint pts spent` : ''}`;
      html += `
        <button type="button" class="nav-item ${currentKey === 'ctf/q' + t.number ? 'selected' : ''}" data-key="ctf/q${esc(t.number)}" title="${esc('CTF ' + t.number + ' — ' + t.question)}">
          <span class="nav-status ${solved ? 'closed' : esc(t.status || 'open')}" aria-hidden="true"></span>
          <div class="nav-main">
            <span class="nav-id">CTF ${esc(t.number)}</span>
            <span class="nav-title" title="${esc(t.question)}">${esc(t.question)}</span>
            <span class="nav-meta">${esc(meta)}</span>
          </div>
        </button>`;
    });
    html += `</div></div>`;
  });
  $('list').innerHTML = html;
  $('list').querySelectorAll('[data-ctf-toggle]').forEach(btn => btn.addEventListener('click', () => {
    const key = 'ctf:' + btn.dataset.ctfToggle;
    if (collapsedLevels.has(key)) collapsedLevels.delete(key); else collapsedLevels.add(key);
    saveCollapsedLevels();
    renderCTFList();
  }));
  $('list').querySelectorAll('[data-key]').forEach(btn => btn.addEventListener('click', async () => {
    const key = btn.dataset.key;
    if (key === currentKey) { await closeTicket(); return; }
    await openCTFQuestion(key.replace(/^ctf\/q/, ''));
  }));
}
async function loadCTF() {
  ctfLoadError = '';
  try {
    const res = await api('/api/ctf/questions');
    ctfQuestions = res.questions || [];
    ctfScoreData = res.score || null;
  } catch (e) {
    ctfLoadError = e.message || 'CTF content not loaded.';
    ctfQuestions = [];
    ctfScoreData = null;
  }
  renderCTFList();
}

function ctfHasReport(d) {
  return Object.values(d || {}).some(v => String(v || '').trim());
}
function ctfBonusEligible() {
  for (let i = 0; i < reportBlocks.length; i++) {
    const b = reportBlocks[i];
    if ((b.type || '') !== 'spl_evidence') continue;
    const sets = getBlockSets(i);
    if (sets.some(s => (s.spl || '').trim() || (s.expl || '').trim())) return true;
    if (/#{2,3}\s*Query Explanation\s*\n\s*\S/i.test(b.content || '') || /```spl\s*\n\s*\S/i.test(b.content || '')) return true;
  }
  const d = (ctfCurrent && ctfCurrent.data) || {};
  return Boolean(String(d.spl || '').trim() || String(d.expl || '').trim());
}
function applyCTFReportVisibility() {
  const isCTF = mode === 'ctf';
  $('workspace').classList.toggle('ctf-mode', isCTF);
  $('reportPanel').style.display = !isCTF || ctfReportOpen ? '' : 'none';
  const btn = $('ctfReportToggleBtn');
  if (btn && isCTF) {
    const bonus = (ctfCurrent && ctfCurrent.question && ctfCurrent.question.bonusPoints) || 0;
    btn.textContent = ctfReportOpen ? 'Hide report' : `Add report${bonus ? ` (+${bonus} bonus)` : ''}`;
    btn.setAttribute('aria-expanded', ctfReportOpen ? 'true' : 'false');
  }
}
function toggleCTFReport() {
  ctfReportOpen = !ctfReportOpen;
  applyCTFReportVisibility();
  updateCTFBarNote();
  if (ctfReportOpen) $('reportPanel').scrollIntoView({ behavior: 'smooth', block: 'start' });
}
function ctfBarNoteText() {
  const c = ctfCurrent;
  if (!c) return '';
  const q = c.question || {};
  if (q.status === 'solved') return 'Solved. The report is locked; use Copy report or Download to export your work.';
  const bonus = ctfBonusEligible() ? (q.bonusPoints || 0) : 0;
  const net = Math.max(0, q.basePoints - (q.hintSpent || 0)) + bonus;
  const reportHint = ctfReportOpen
    ? `A report is optional: an SPL query or technique description earns the +${q.bonusPoints || 0} bonus.`
    : `A report is optional: choose Add report and write an SPL query or technique description to earn the +${q.bonusPoints || 0} bonus.`;
  const next = ctfNextHint(q);
  const available = ctfAvailablePoints();
  const blocked = next && next.cost > available
    ? ` Earn ${next.cost - available} more point${next.cost - available === 1 ? '' : 's'} by solving questions to afford hint ${next.number} (${next.cost} pts).`
    : '';
  return `Exact match required (case-sensitive). ${reportHint} ${q.basePoints} base${q.hintSpent ? ` − ${q.hintSpent} hint pts` : ''}${bonus ? ` + ${bonus} bonus` : ''} = ${net} pts if solved now.${blocked}`;
}
function updateCTFBarNote() {
  const el = $('ctfBarNote');
  if (el && ctfCurrent) el.textContent = ctfBarNoteText();
}
function renderCTFBar() {
  const c = ctfCurrent;
  if (!c) { $('ctfBar').style.display = 'none'; return; }
  const q = c.question || {};
  const hints = q.hints || [];
  const next = ctfNextHint(q);
  const available = ctfAvailablePoints();
  const canAffordHint = Boolean(next) && next.cost <= available;
  const solved = q.status === 'solved';
  const bonus = solved ? (q.bonus || 0) : (ctfBonusEligible() ? (q.bonusPoints || 0) : 0);
  const toggle = `<button type="button" class="btn" id="ctfReportToggleBtn" aria-expanded="false"></button>`;
  const reset = `<button type="button" class="btn btn-ghost" id="ctfResetBtn" title="Clear report, hints, and score for this question">Reset</button>`;
  let row = '';
  if (solved) {
    row = `<span class="ctf-solved">Solved · +${q.points} pts</span>
      <span class="ctf-bar-note" style="margin:0">Base ${q.basePoints} + bonus ${bonus} − hints ${q.hintSpent}</span>
      ${(ctfReportOpen || ctfHasReport(c.data)) ? toggle : ''}
      ${reset}`;
  } else {
    const hintLabel = !next ? 'No hints left'
      : canAffordHint ? `Buy hint ${next.number} (−${next.cost} pts)`
      : `Hint ${next.number}: need ${next.cost - available} more pts`;
    row = `<input class="input" id="flagInput" type="text" autocomplete="off" spellcheck="false" placeholder="Enter exact flag..." aria-label="Flag answer">
      <button type="button" class="btn btn-primary" id="flagBtn">Submit flag</button>
      <button type="button" class="btn" id="hintBtn" ${canAffordHint ? '' : 'disabled'} title="${next ? `Hint ${next.number} costs ${next.cost} pts; solve questions to earn points.` : ''}">${hintLabel}</button>
      ${toggle}
      ${reset}`;
  }
  $('ctfBar').innerHTML = `<div class="ctf-bar-row">${row}</div><div class="ctf-bar-note" id="ctfBarNote">${esc(ctfBarNoteText())}</div>`;
  $('ctfBar').style.display = '';
  applyCTFReportVisibility();
  const toggleBtn = $('ctfReportToggleBtn');
  if (toggleBtn) toggleBtn.onclick = toggleCTFReport;
  const resetBtn = $('ctfResetBtn');
  if (resetBtn) resetBtn.onclick = resetCTFQuestion;
  if (!solved) {
    const input = $('flagInput');
    const btn = $('flagBtn');
    btn.onclick = submitCTFFlag;
    input.oninput = () => input.classList.remove('missing');
    input.onkeydown = (e) => { if (e.key === 'Enter') { e.preventDefault(); submitCTFFlag(); } };
    const hintBtn = $('hintBtn');
    if (hintBtn) hintBtn.onclick = buyCTFHint;
  }
}

async function openCTFQuestion(n) {
  await flushSave();
  let res;
  try {
    res = await api('/api/ctf/question?n=' + encodeURIComponent(n));
  } catch (e) {
    showError(e.message);
    return;
  }
  currentKey = 'ctf/q' + n;
  currentTicket = null;
  ctfCurrent = res;
  locked = res.question.status === 'solved';
  clearBanner();
  const series = ctfSeries(n).key;
  const collapsedKey = 'ctf:' + series;
  if (collapsedLevels.has(collapsedKey)) { collapsedLevels.delete(collapsedKey); saveCollapsedLevels(); }
  $('emptyState').style.display = 'none';
  $('workspace').style.display = '';
  applyCTFReportVisibility();
  $('breadcrumb').textContent = 'Capture the Flag / ' + series;
  $('pageTitle').textContent = 'CTF ' + n + ' · ' + res.question.question.split('.')[0].slice(0, 90);
  $('statusPill').style.display = 'inline-flex';
  $('statusPill').className = 'status-pill ' + (locked ? 'closed' : 'open');
  $('statusPill').textContent = locked ? 'Solved' : statusLabel(res.question.status);
  renderMeta({ level: 'CTF ' + n + ' — ' + series, category: 'BOTSv3', query: '' }, { status: res.question.status, submitted: res.question.solvedAt });
  const purchased = (res.question.hints || []).filter(h => h.purchased);
  const brief = res.question.question + (purchased.length
    ? '\n\n### Hints purchased\n\n' + purchased.map(h => `**Hint ${h.number} (−${h.cost} pts):** ${h.text}`).join('\n\n')
    : '');
  $('assignmentDoc').innerHTML = md(brief);
  $('briefTitle').textContent = 'CTF question ' + n;
  $('briefSub').textContent = 'BOTSv3 question and hints you have purchased.';
  $('reportTitle').textContent = 'Investigation report';
  $('reportSub').textContent = `Optional. Add an SPL query or technique description for +${res.question.bonusPoints || 0} bonus points. Changes are saved automatically.`;
  ctfReportOpen = ctfHasReport(res.data);
  renderReport(res);
  renderCTFBar();
  $('submitBtn').style.display = 'none';
  $('reopenBtn').style.display = 'none';
  $('deleteBtn').style.display = 'none';
  $('copyBtn').style.display = 'inline-flex';
  $('downloadBtn').style.display = 'inline-flex';
  $('footerNote').textContent = locked
    ? `Solved${res.question.solvedAt ? ' on ' + fmtDateTime(res.question.solvedAt) : ''}. +${res.question.points} pts. The report is locked.`
    : `Optional: an SPL query or technique description before submitting earns +${res.question.bonusPoints || 0} bonus points.`;
  setSaveState(locked ? 'Locked' : 'Ready', '');
  clearGitWarning();
  snapshotShotNames();
  renderList();
}

async function submitCTFFlag() {
  if (!ctfCurrent || locked) return;
  const input = $('flagInput');
  const flag = input ? input.value : '';
  if (!flag.trim()) { showError('Enter a flag first.'); return; }
  clearBanner();
  try {
    const res = await api('/api/ctf/flag?n=' + encodeURIComponent(ctfCurrent.question.number), {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ flag })
    });
    if (!res.correct) {
      toast('Incorrect flag.', 'error');
      input.classList.add('missing');
      input.focus();
      input.select();
      return;
    }
    toast(`Flag accepted · +${res.points} pts`, 'ok');
    await loadCTF();
    await openCTFQuestion(ctfCurrent.question.number);
    if (res.git_warning) showGitWarning(res.git_warning);
  } catch (e) {
    showError(e.message || 'Could not submit flag.');
  }
}

async function resetCTFQuestion() {
  if (!ctfCurrent) return;
  const n = ctfCurrent.question.number;
  const ok = await confirmDialog({
    title: `Reset CTF ${n}?`,
    message: 'This clears the report, screenshots, purchased hints, and solved score for this question so you can start over.',
    okText: 'Reset question',
    danger: true
  });
  if (!ok) return;
  await flushSave();
  try {
    const res = await api('/api/ctf/reset?n=' + encodeURIComponent(n), { method: 'POST' });
    toast(`CTF ${n} reset.`, 'ok');
    await loadCTF();
    await openCTFQuestion(n);
    if (res.git_warning) showGitWarning(res.git_warning);
  } catch (e) {
    showError(e.message || 'Could not reset question.');
  }
}

async function buyCTFHint() {
  if (!ctfCurrent || locked) return;
  const hints = ctfCurrent.question.hints || [];
  const next = hints.find(h => !h.purchased);
  if (!next) return;
  const ok = await confirmDialog({
    title: `Buy hint ${next.number}?`,
    message: next.cost > 0
      ? `This reveals hint ${next.number} and deducts ${next.cost} points from this question's maximum score.`
      : `This reveals hint ${next.number} at no point cost.`,
    okText: `Buy hint (−${next.cost} pts)`
  });
  if (!ok) return;
  try {
    const res = await api('/api/ctf/hint?n=' + encodeURIComponent(ctfCurrent.question.number), { method: 'POST' });
    await loadCTF();
    await openCTFQuestion(ctfCurrent.question.number);
    toast(`Hint ${res.number} revealed (−${res.cost} pts)`, 'ok');
    if (res.git_warning) showGitWarning(res.git_warning);
  } catch (e) {
    showError(e.message || 'Could not buy hint.');
  }
}
