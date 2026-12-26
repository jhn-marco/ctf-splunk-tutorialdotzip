const $ = (id) => document.getElementById(id);
const esc = (s) => String(s ?? '').replace(/[&<>"]/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const SHOT_RE = /!\[[^\]]*\]\((screenshots\/([0-9]{2,}\.(?:png|jpg|gif|webp)))\)/g;

const BLOCK_PRESETS = [
  { type:'objective', label:'Investigation objective *', heading:'Investigation Objective' },
  { type:'spl_evidence', label:'SPL queries & evidence', heading:'SPL Queries & Evidence' },
  { type:'findings', label:'Findings and conclusion', heading:'Findings and Conclusion' },
  { type:'verdict', label:'Verdict (optional)', heading:'Verdict' },
  { type:'recommendations', label:'Recommendations *', heading:'Recommendations' },
  { type:'custom', label:'Custom markdown section', heading:'Custom section' }
];
let tickets = [];
let activeTab = 'all';
let currentKey = null;
let currentTicket = null;
let mode = localStorage.getItem('spl-ticketing.mode.v1') === 'ctf' ? 'ctf' : 'assignments';
let ctfQuestions = [];
let ctfScoreData = null;
let ctfCurrent = null;
let ctfReportOpen = false;
let ctfLoadError = '';
let ctfTab = 'all';
const COLLAPSED_LEVELS_KEY = 'spl-ticketing.collapsedLevels.v1';
let collapsedLevels = loadCollapsedLevels();
function loadCollapsedLevels() {
  try {
    const raw = localStorage.getItem(COLLAPSED_LEVELS_KEY);
    const arr = raw ? JSON.parse(raw) : [];
    return new Set(Array.isArray(arr) ? arr.filter(x => typeof x === 'string') : []);
  } catch (e) {
    return new Set();
  }
}
function saveCollapsedLevels() {
  try { localStorage.setItem(COLLAPSED_LEVELS_KEY, JSON.stringify([...collapsedLevels])); } catch (e) { /* fallback: keep in-memory only */ }
}
const LIST_SORT_KEY = 'spl-ticketing.sort.v1';
const LIST_SORTS = [
  { id: 'id', label: 'ID', hint: 'ID (A–Z)' },
  { id: 'title', label: 'Title', hint: 'title (A–Z)' },
  { id: 'recent', label: 'New', hint: 'newest first' }
];
let listSort = loadListSort();
function loadListSort() {
  try {
    const raw = localStorage.getItem(LIST_SORT_KEY);
    return LIST_SORTS.some(s => s.id === raw) ? raw : 'id';
  } catch (e) {
    return 'id';
  }
}
function setListSort(id) {
  listSort = id;
  try { localStorage.setItem(LIST_SORT_KEY, id); } catch (e) { /* fallback: keep in-memory only */ }
}
function sortTicketRows(rows) {
  const cmp = (a, b) => String(a ?? '').localeCompare(String(b ?? ''), undefined, { numeric: true, sensitivity: 'base' });
  const list = rows.slice();
  if (listSort === 'title') list.sort((a, b) => cmp(a.title, b.title) || cmp(a.id, b.id));
  else if (listSort === 'recent') list.sort((a, b) => cmp(b.updated, a.updated) || cmp(a.id, b.id));
  else list.sort((a, b) => cmp(a.id, b.id));
  return list;
}
function setLevelCollapsed(level, collapsed) {
  if (collapsed) collapsedLevels.add(level); else collapsedLevels.delete(level);
  saveCollapsedLevels();
}
function expandLevelForKey(key) {
  const t = tickets.find(x => x.key === key);
  if (!t) return;
  const level = t.level || 'Uncategorized';
  if (collapsedLevels.has(level)) { collapsedLevels.delete(level); saveCollapsedLevels(); }
}
let locked = false;
let saveTimer = null;
let saving = false;
let queuedSave = false;
let uploadChain = Promise.resolve();
let cleanupTimer = null;
let lastShotNames = new Set();

function snapshotShotNames() {
  lastShotNames = new Set(allScreenshotNames());
}

function toast(msg, kind='info') {
  const el = $('toast');
  el.textContent = msg;
  el.style.background = kind === 'error' ? '#A94444' : kind === 'ok' ? '#5E7F45' : '#2B343D';
  el.classList.add('show');
  clearTimeout(toast._t);
  toast._t = setTimeout(() => el.classList.remove('show'), 2200);
}
function setSaveState(text, cls='') {
  const el = $('saveState');
  el.textContent = text;
  el.className = 'save-indicator ' + cls;
}
function setButtonLoading(btn, loading, label='Working…') {
  if (!btn) return;
  if (loading) {
    if (btn.dataset.idleHtml === undefined) btn.dataset.idleHtml = btn.innerHTML;
    btn.disabled = true;
    btn.classList.add('is-loading');
    btn.setAttribute('aria-busy', 'true');
    btn.innerHTML = `<span class="btn-spinner" aria-hidden="true"></span><span>${esc(label)}</span>`;
    return;
  }
  btn.disabled = false;
  btn.classList.remove('is-loading');
  btn.removeAttribute('aria-busy');
  if (btn.dataset.idleHtml !== undefined) {
    btn.innerHTML = btn.dataset.idleHtml;
    delete btn.dataset.idleHtml;
  }
}
function showBanner(msg, kind='warn') {
  const el = $('banner');
  el.textContent = msg || '';
  el.className = 'banner show ' + (kind === 'error' ? 'error' : '');
}
function clearBanner() { $('banner').textContent = ''; $('banner').className = 'banner'; }
function showError(msg) { showBanner(msg, 'error'); }
function showGitWarning(msg) {
  const el = $('gitNotice');
  if (!el) return;
  if (!msg) { el.style.display = 'none'; el.textContent = ''; el.title = ''; return; }
  el.style.display = 'inline';
  const pushFailure = msg.startsWith('committed locally, but push failed:');
  el.textContent = pushFailure
    ? 'Committed locally, but not pushed: ' + msg.slice('committed locally, but push failed:'.length).trim()
    : 'Saved, but not committed: ' + msg;
  el.title = msg;
}
function clearGitWarning() { showGitWarning(''); }

async function api(path, options={}) {
  const res = await fetch(path, { ...options, headers: { 'X-Requested-With': 'ticketing', ...(options.headers || {}) } });
  const text = await res.text();
  let data = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = null; }
  if (!res.ok) throw new Error((data && data.error) || text || `Request failed (${res.status})`);
  return data;
}

function safeInlineUrl(url) {
  const u = String(url || '').trim();
  if (/^(?:javascript|data|vbscript):/i.test(u)) return '#';
  return u;
}
function escInline(s) {
  return esc(s)
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
    .replace(/\*([^*]+)\*/g, '<em>$1</em>')
    .replace(/!\[([^\]]*)\]\(([^)\s]+)\)/g, (_, alt, src) => `<img src="${safeInlineUrl(src)}" alt="${alt}" loading="lazy">`)
    .replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (_, text, href) => {
      const safe = safeInlineUrl(href);
      const ticketKey = safe.startsWith('#ticket:') ? safe.slice('#ticket:'.length) : '';
      const external = /^https?:\/\//i.test(safe);
      const attrs = [
        `href="${safe}"`,
        ticketKey ? `data-ticket-key="${ticketKey}"` : '',
        external ? 'target="_blank" rel="noopener"' : ''
      ].filter(Boolean).join(' ');
      return `<a ${attrs}>${text}</a>`;
    });
}
function md(src) {
  const lines = String(src || '').replace(/\r\n/g, '\n').split('\n');
  let html = '';
  let i = 0;
  while (i < lines.length) {
    const line = lines[i];
    const fenceMatch = line.match(/^(`{3,})/);
    if (fenceMatch) {
      const fence = fenceMatch[1];
      const closeRe = new RegExp('^`{' + fence.length + ',}\\s*$');
      const code = [];
      i++;
      while (i < lines.length && !closeRe.test(lines[i])) { code.push(lines[i]); i++; }
      if (i < lines.length) i++;
      html += '<pre><code>' + esc(code.join('\n')) + '</code></pre>';
      continue;
    }
    if (/^\|/.test(line)) {
      const rows = [];
      while (i < lines.length && /^\|/.test(lines[i])) { rows.push(lines[i]); i++; }
      const body = rows.filter(r => !/^\|[\s\-:|]+\|?$/.test(r));
      html += '<table>' + body.map((row, idx) => {
        const cells = row.replace(/^\||\|\s*$/g, '').split('|').map(c => escInline(c.trim()));
        const tag = idx === 0 ? 'th' : 'td';
        return '<tr>' + cells.map(c => `<${tag}>${c}</${tag}>`).join('') + '</tr>';
      }).join('') + '</table>';
      continue;
    }
    const heading = line.match(/^(#{1,5})\s+(.*)/);
    if (heading) {
      const level = Math.min(6, heading[1].length + 1);
      html += `<h${level}>${escInline(heading[2].trim())}</h${level}>`;
      i++; continue;
    }
    if (/^\s*([-*]|\d+\.)\s+/.test(line)) {
      const ordered = /^\s*\d+\.\s+/.test(line);
      html += ordered ? '<ol>' : '<ul>';
      while (i < lines.length && (ordered ? /^\s*\d+\.\s+/.test(lines[i]) : /^\s*[-*]\s+/.test(lines[i]))) {
        html += '<li>' + escInline(lines[i].replace(/^\s*([-*]|\d+\.)\s+/, '')) + '</li>';
        i++;
      }
      html += ordered ? '</ol>' : '</ul>';
      continue;
    }
    if (/^-{3,}$/.test(line.trim())) { html += '<hr>'; i++; continue; }
    if (!line.trim()) { i++; continue; }
    const para = [];
    while (i < lines.length && lines[i].trim() && !lines[i].startsWith('```') && !/^\|/.test(lines[i]) && !/^(#{1,5})\s+/.test(lines[i]) && !/^\s*([-*]|\d+\.)\s+/.test(lines[i]) && !/^-{3,}$/.test(lines[i].trim())) {
      para.push(lines[i].trim()); i++;
    }
    html += '<p>' + escInline(para.join(' ')) + '</p>';
  }
  return html || '<p class="muted">No assignment content.</p>';
}

function statusLabel(status) {
  if (status === 'closed') return 'Closed';
  return 'Open';
}
function fmtDate(s) {
  if (!s) return '—';
  const d = new Date(String(s).replace(' ', 'T'));
  if (isNaN(d.getTime())) return s;
  return d.toLocaleDateString([], { month:'short', day:'numeric', year:'numeric' });
}
function fmtDateTime(s) {
  if (!s) return '—';
  const d = new Date(String(s).replace(' ', 'T'));
  if (isNaN(d.getTime())) return s;
  return d.toLocaleDateString([], { month:'short', day:'numeric', year:'numeric' }) + ' ' + d.toLocaleTimeString([], { hour:'2-digit', minute:'2-digit' });
}


function confirmDialog({ title, message, okText='Confirm', cancelText='Cancel', danger=false }) {
  return new Promise(resolve => {
    $('modalTitle').textContent = title;
    $('modalMsg').textContent = message;
    $('modalOk').textContent = okText;
    $('modalCancel').textContent = cancelText;
    $('modalOk').className = 'btn ' + (danger ? 'btn-danger' : 'btn-primary');
    const modal = $('modal');
    modal.classList.add('show');
    modal.setAttribute('aria-hidden', 'false');

    const cleanup = (value) => {
      modal.classList.remove('show');
      modal.setAttribute('aria-hidden', 'true');
      $('modalOk').onclick = null;
      $('modalCancel').onclick = null;
      modal.onclick = null;
      document.removeEventListener('keydown', onKey);
      resolve(value);
    };
    const onKey = (e) => {
      if (e.key === 'Escape') cleanup(false);
      if (e.key === 'Enter' && document.activeElement !== $('modalCancel')) { e.preventDefault(); cleanup(true); }
    };
    $('modalCancel').onclick = () => cleanup(false);
    $('modalOk').onclick = () => cleanup(true);
    modal.onclick = (e) => { if (e.target === modal) cleanup(false); };
    document.addEventListener('keydown', onKey);
    setTimeout(() => $('modalOk').focus(), 0);
  });
}
