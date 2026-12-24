let writeupsDocs = new Map();
let currentWriteupKind = 'assignments';
let writeupsLoadSeq = 0;

function writeupKindForMode() {
  return mode === 'ctf' ? 'ctf' : 'assignments';
}

function writeupTitle(kind) {
  return kind === 'ctf' ? 'CTF Write-up' : 'Assignment Write-up';
}

function prepareWriteupMarkdown(src) {
  return String(src || '')
    .replace(/!\[([^\]]*)\]\(\.\.\/tickets\/([^)]+)\)/g, (_, alt, path) => `![${alt}](/files/${path})`)
    .replace(/\[([^\]]+)\]\(\.\.\/tickets\/([^/)]+\/[^/)]+)\/[^)]*\)/g, (_, text, key) => `[${text}](#ticket:${key})`)
    .replace(/\[([^\]]+)\]\(CTF_WRITEUP\.md\)/g, '[$1](#writeup:ctf)')
    .replace(/\[([^\]]+)\]\(WRITEUP\.md\)/g, '[$1](#writeup:assignments)');
}

async function openWriteups(kind) {
  currentWriteupKind = kind || writeupKindForMode();
  const modal = $('writeupsModal');
  modal.classList.add('show');
  modal.setAttribute('aria-hidden', 'false');
  renderWriteupTabs();
  $('writeupUpdated').textContent = '';
  $('writeupCopyBtn').disabled = true;
  $('writeupDownloadBtn').disabled = true;
  $('writeupBody').innerHTML = '<div class="writeup-empty">Loading write-up…</div>';
  const seq = ++writeupsLoadSeq;
  try {
    const res = await api('/api/writeups');
    if (seq !== writeupsLoadSeq) return;
    writeupsDocs = new Map((res.docs || []).map(d => [d.kind, d]));
    renderWriteup();
  } catch (e) {
    if (seq !== writeupsLoadSeq) return;
    $('writeupBody').innerHTML = `<div class="writeup-empty"><strong>Could not load write-up</strong>${esc(e.message || 'Unknown error')}</div>`;
  }
}

function closeWriteups() {
  writeupsLoadSeq++;
  const modal = $('writeupsModal');
  if (!modal) return;
  modal.classList.remove('show');
  modal.setAttribute('aria-hidden', 'true');
}

function renderWriteupTabs() {
  document.querySelectorAll('[data-writeup-tab]').forEach(btn => {
    const active = btn.dataset.writeupTab === currentWriteupKind;
    btn.classList.toggle('active', active);
    btn.setAttribute('aria-selected', active ? 'true' : 'false');
  });
}

function renderWriteup() {
  renderWriteupTabs();
  const doc = writeupsDocs.get(currentWriteupKind);
  const body = $('writeupBody');
  const ready = Boolean(doc && doc.exists);
  $('writeupCopyBtn').disabled = !ready;
  $('writeupDownloadBtn').disabled = !ready;
  $('writeupUpdated').textContent = ready
    ? `${doc.file}${doc.updated ? ' · updated ' + doc.updated : ''}`
    : '';
  if (!ready) {
    const file = currentWriteupKind === 'ctf' ? 'docs/CTF_WRITEUP.md' : 'docs/WRITEUP.md';
    body.innerHTML = `<div class="writeup-empty"><strong>${esc(writeupTitle(currentWriteupKind))} has not been generated yet</strong>It appears in <code>${file}</code> after a ticket action or when you run <code>go run ./cmd/writeup</code>.</div>`;
    return;
  }
  body.innerHTML = `<article class="doc">${md(prepareWriteupMarkdown(doc.content || ''))}</article>`;
  body.scrollTop = 0;
}

function switchWriteup(kind) {
  if (kind !== 'assignments' && kind !== 'ctf') return;
  if (currentWriteupKind === kind) return;
  currentWriteupKind = kind;
  renderWriteup();
}

async function copyCurrentWriteup() {
  const doc = writeupsDocs.get(currentWriteupKind);
  if (!doc || !doc.exists) return;
  try {
    await navigator.clipboard.writeText(doc.content || '');
    toast(`${doc.title || writeupTitle(currentWriteupKind)} copied.`, 'ok');
  } catch (e) {
    showError('Could not copy: ' + (e.message || 'unknown error'));
  }
}

function downloadCurrentWriteup() {
  const doc = writeupsDocs.get(currentWriteupKind);
  if (!doc || !doc.exists) return;
  const name = String(doc.file || '').split('/').pop() || 'writeup.md';
  saveBlob(name, doc.content || '');
  toast(`${doc.title || writeupTitle(currentWriteupKind)} downloaded.`, 'ok');
}

async function openWriteupTicket(key) {
  closeWriteups();
  if (key.startsWith('ctf/')) {
    if (mode !== 'ctf') await setMode('ctf');
    await openCTFQuestion(key.replace(/^ctf\/q/, ''));
  } else {
    if (mode !== 'assignments') await setMode('assignments');
    await openTicket(key);
  }
}

async function handleWriteupContentClick(e) {
  const a = e.target.closest('a');
  if (!a) return;
  const href = a.getAttribute('href') || '';
  if (href.startsWith('#ticket:')) {
    e.preventDefault();
    await openWriteupTicket(href.slice('#ticket:'.length));
  } else if (href.startsWith('#writeup:')) {
    e.preventDefault();
    switchWriteup(href.slice('#writeup:'.length));
  } else if (href && !/^(https?:|#|\/)/i.test(href)) {
    e.preventDefault();
    toast(`Open docs/${href} in the repository.`, 'info');
  }
}
