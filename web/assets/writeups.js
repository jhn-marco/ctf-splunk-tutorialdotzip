let writeupsDocs = new Map();
let currentWriteupKind = 'assignments';
let writeupsLoadSeq = 0;

function writeupKindForMode() {
  return mode === 'ctf' ? 'ctf' : 'assignments';
}

function writeupTitle(kind) {
  return kind === 'ctf' ? 'CTF Write-up' : 'Assignment Write-up';
}

function writeupTicketRel(href) {
  const path = String(href || '')
    .replace(/^\.\.\/tickets\//, '')
    .replace(/^assignments\//, '');
  return /^(?:level-0[1-5]\/[^/]+\/|ctf\/q[0-9]+\/)/.test(path) ? path : '';
}

function prepareWriteupMarkdown(src) {
  return String(src || '')
    .replace(/!\[([^\]]*)\]\(([^)\s]+)\)/g, (match, alt, href) => {
      const rel = writeupTicketRel(href);
      return rel ? `![${alt}](/files/${rel})` : match;
    })
    .replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (match, text, href) => {
      const rel = writeupTicketRel(href);
      return rel ? `[${text}](#ticket:${rel.replace(/\/[^/]*$/, '')})` : match;
    })
    .replace(/\[([^\]]+)\]\((?:CTF_WRITEUP\.md|\.\.\/splunkbotsv3\/botsv3-write-up\.md)\)/g, '[$1](#writeup:ctf)')
    .replace(/\[([^\]]+)\]\((?:WRITEUP\.md|\.\.\/splunktutorial\/tutorial-write-up\.md)\)/g, '[$1](#writeup:assignments)');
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
  closeImageLightbox();
  writeupsLoadSeq++;
  const modal = $('writeupsModal');
  if (!modal) return;
  modal.classList.remove('show');
  modal.setAttribute('aria-hidden', 'true');
}

let imageLightboxTrigger = null;

function decorateWriteupImages(root) {
  root.querySelectorAll('.doc img').forEach(img => {
    if (img.closest('.shot-open') || img.closest('a')) return;
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'shot-open';
    btn.title = 'Open screenshot';
    btn.setAttribute('aria-label', `Open screenshot${img.alt ? ': ' + img.alt : ''}`);
    btn.dataset.zoomSrc = img.getAttribute('src') || '';
    btn.dataset.zoomAlt = img.alt || '';
    img.replaceWith(btn);
    btn.appendChild(img);
  });
}

function openImageLightbox(src, alt, trigger) {
  if (!src) return;
  imageLightboxTrigger = trigger || null;
  const box = $('imageLightbox');
  const img = $('imageLightboxImg');
  const label = alt || String(src).split('/').pop() || 'Screenshot';
  img.src = src;
  img.alt = alt || '';
  $('imageLightboxCaption').textContent = label;
  $('imageLightboxCaption').title = label;
  $('imageLightboxOpen').href = src;
  $('imageLightboxOpen').setAttribute('aria-label', `Open ${label} in a new tab`);
  box.classList.add('show');
  box.setAttribute('aria-hidden', 'false');
  $('imageLightboxClose').focus();
}

function closeImageLightbox() {
  const box = $('imageLightbox');
  if (!box || !box.classList.contains('show')) return;
  box.classList.remove('show');
  box.setAttribute('aria-hidden', 'true');
  $('imageLightboxImg').src = '';
  if (imageLightboxTrigger && document.contains(imageLightboxTrigger)) imageLightboxTrigger.focus();
  imageLightboxTrigger = null;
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
  body.innerHTML = `<article class="doc doc-${esc(currentWriteupKind)}">${md(prepareWriteupMarkdown(doc.content || ''))}</article>`;
  decorateWriteupImages(body);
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
  const shot = e.target.closest('.shot-open');
  if (shot && e.currentTarget.contains(shot)) {
    e.preventDefault();
    openImageLightbox(shot.dataset.zoomSrc, shot.dataset.zoomAlt, shot);
    return;
  }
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
