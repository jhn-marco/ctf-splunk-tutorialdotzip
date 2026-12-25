function hasScreenshot(text) {
  return /!\[[^\]]*\]\(screenshots\/[0-9]{2,}\.(?:png|jpg|gif|webp)\)/.test(text || '');
}

function shotNames(text) {
  return [...String(text || '').matchAll(/!\[[^\]]*\]\((screenshots\/([0-9]{2,}\.(?:png|jpg|gif|webp)))\)/g)].map(m => m[2]);
}

function allScreenshotNames() {
  const names = new Set();
  document.querySelectorAll('textarea[data-evidence-index]').forEach(el => {
    shotNames(el.value).forEach(n => names.add(n));
  });
  reportBlocks.forEach((b, bi) => {
    if (b.type !== 'spl_evidence') return;
    getBlockSets(bi).forEach(set => shotNames(set.evid || '').forEach(n => names.add(n)));
  });
  return names;
}

function anyScreenshot() { return allScreenshotNames().size > 0; }

function evidenceFor(blockIdx, setIdx) {
  const el = document.getElementById(`f_b${blockIdx}_evid_${setIdx}`);
  if (el) return el.value;
  const set = getBlockSets(blockIdx)[setIdx];
  return set ? (set.evid || '') : '';
}

function renderAllThumbs() {
  reportBlocks.forEach((b, bi) => {
    if (b.type !== 'spl_evidence') return;
    getBlockSets(bi).forEach((_, si) => {
      if (document.getElementById(`thumbs_b${bi}_${si}`)) renderThumbs(bi, si);
    });
  });
}

function renderThumbs(blockIdx, setIdx) {
  const box = document.getElementById(`thumbs_b${blockIdx}_${setIdx}`);
  if (!box) return;
  const value = evidenceFor(blockIdx, setIdx);
  const items = [...String(value || '').matchAll(/!\[[^\]]*\]\((screenshots\/([0-9]{2,}\.(?:png|jpg|gif|webp)))\)/g)]
    .map(m => ({ path: m[1], name: m[2] }));
  if (!items.length) {
    box.innerHTML = '<div class="thumb-empty">No screenshots attached yet.</div>';
    return;
  }
  const key = `${blockIdx}:${setIdx}`;
  box.innerHTML = items.map(item => `
    <div class="thumb">
      <div class="thumb-media">
        <a class="thumb-link" href="/files/${esc(currentKey)}/${esc(item.path)}" target="_blank" rel="noopener" title="Open ${esc(item.name)}">
          <img src="/files/${esc(currentKey)}/${esc(item.path)}" alt="${esc(item.name)}" loading="lazy">
        </a>
        <button type="button" class="thumb-x" data-remove-shot="${esc(item.name)}" data-remove-key="${esc(key)}" ${locked ? 'disabled' : ''} aria-label="Remove ${esc(item.name)}" title="Remove screenshot">×</button>
      </div>
      <div class="thumb-foot">
        <span class="thumb-name" title="${esc(item.name)}">${esc(item.name)}</span>
      </div>
    </div>`).join('');
  box.querySelectorAll('[data-remove-shot]').forEach(btn => {
    btn.addEventListener('click', () => removeScreenshot(btn.dataset.removeShot, btn.dataset.removeKey));
  });
}

async function onPasteEvidence(e, blockIdx, setIdx) {
  if (locked) return;
  const items = [...(e.clipboardData?.items || [])].filter(item => item.type.startsWith('image/'));
  if (!items.length) return;
  e.preventDefault();
  for (const item of items) {
    const file = item.getAsFile();
    if (file) await queueUploadScreenshot(file, blockIdx, setIdx);
  }
}

async function onDropEvidence(e, blockIdx, setIdx) {
  if (locked) return;
  e.preventDefault();
  document.getElementById(`dropZone_b${blockIdx}_${setIdx}`)?.classList.remove('drag');
  const files = [...(e.dataTransfer?.files || [])].filter(file => file.type.startsWith('image/'));
  for (const file of files) await queueUploadScreenshot(file, blockIdx, setIdx);
}

function queueUploadScreenshot(file, blockIdx, setIdx) {
  uploadChain = uploadChain.then(
    () => uploadScreenshot(file, blockIdx, setIdx),
    () => uploadScreenshot(file, blockIdx, setIdx)
  );
  return uploadChain;
}

function insertScreenshotRef(blockIdx, setIdx, name) {
  const ref = `screenshots/${name}`;
  const sets = getBlockSets(blockIdx);
  const set = sets[setIdx] || (sets[setIdx] = { spl: '', expl: '', evid: '' });
  const current = evidenceFor(blockIdx, setIdx) || set.evid || '';
  if (current.includes(`](${ref})`)) {
    if (!set.evid) set.evid = current;
    renderThumbs(blockIdx, setIdx);
    return false;
  }
  const snippet = current.trim()
    ? `${current.trimEnd()}\n![screenshot ${name}](${ref})\n`
    : `![screenshot ${name}](${ref})\n`;
  set.evid = snippet;
  const el = document.getElementById(`f_b${blockIdx}_evid_${setIdx}`);
  if (el) {
    el.value = set.evid;
    const pos = snippet.length;
    el.focus();
    el.setSelectionRange(pos, pos);
  }
  reportBlocks[blockIdx].content = serializeQuerySetsForBlock(sets);
  renderThumbs(blockIdx, setIdx);
  return true;
}

async function uploadScreenshot(file, blockIdx, setIdx) {
  const key = currentKey;
  if (locked || !key) return;
  try {
    setSaveState('Uploading…', 'saving');
    const result = await api('/api/screenshot?key=' + encodeURIComponent(key), {
      method: 'POST',
      headers: { 'Content-Type': file.type || 'application/octet-stream' },
      body: file
    });
    // The user may have switched tickets while the upload ran.
    if (currentKey !== key) return;
    const changed = insertScreenshotRef(blockIdx, setIdx, result.name);
    if (changed) {
      markMissing(validateForSubmit());
      scheduleSave();
      updateProgress();
      snapshotShotNames();
    } else {
      setSaveState('Saved', 'saved');
    }
  } catch (e) {
    setSaveState('Upload failed', 'error');
    showError(e.message || 'Upload failed.');
  }
}

function imgReName(name) { return /^[0-9]{2,}\.(png|jpg|gif|webp)$/.test(String(name || '')); }

async function deleteScreenshotFile(name) {
  if (!currentKey || !imgReName(name)) return false;
  await api('/api/screenshot-delete?key=' + encodeURIComponent(currentKey), { method: 'POST', body: JSON.stringify({ name }) });
  return true;
}

async function cleanupRemovedScreenshots() {
  if (locked || !currentKey) return;
  const current = allScreenshotNames();
  const removed = [...lastShotNames].filter(name => !current.has(name));
  if (!removed.length) {
    snapshotShotNames();
    return;
  }
  const failed = [];
  for (const name of removed) {
    try {
      await deleteScreenshotFile(name);
    } catch (e) {
      failed.push(name);
    }
  }
  snapshotShotNames();
  if (failed.length) {
    showError('Some removed screenshots could not be deleted from disk: ' + failed.join(', '));
  }
}

function scheduleScreenshotCleanup() {
  clearTimeout(cleanupTimer);
  cleanupTimer = setTimeout(() => { cleanupRemovedScreenshots(); }, 400);
}

async function removeScreenshot(name, key) {
  if (locked || !currentKey) return;
  const [blockIdx, setIdx] = String(key || '').split(':').map(Number);
  if (!reportBlocks[blockIdx]) return;
  const ok = await confirmDialog({
    title: 'Remove screenshot?',
    message: `This removes the reference from this query set and deletes ${name} from the ticket folder if it is no longer used.`,
    okText: 'Remove screenshot',
    danger: true
  });
  if (!ok) return;
  try {
    const sets = getBlockSets(blockIdx);
    const set = sets[setIdx] || (sets[setIdx] = { spl: '', expl: '', evid: '' });
    const current = evidenceFor(blockIdx, setIdx) || set.evid || '';
    const kept = current.split('\n').filter(line => !line.includes(`](screenshots/${name})`));
    set.evid = kept.join('\n').replace(/\n{3,}/g, '\n\n').trimEnd() + (kept.some(l => l.trim()) ? '\n' : '');
    const el = document.getElementById(`f_b${blockIdx}_evid_${setIdx}`);
    if (el) el.value = set.evid;
    reportBlocks[blockIdx].content = serializeQuerySetsForBlock(sets);
    renderThumbs(blockIdx, setIdx);
    markMissing(validateForSubmit());
    scheduleSave();
    updateProgress();
    const stillUsed = allScreenshotNames().has(name);
    if (!stillUsed) {
      await deleteScreenshotFile(name);
      snapshotShotNames();
      toast('Screenshot removed.', 'ok');
    } else {
      snapshotShotNames();
      toast('Screenshot reference removed.', 'ok');
    }
  } catch (e) {
    showError(e.message || 'Could not remove screenshot.');
  }
}
