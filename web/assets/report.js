let collapsedQuerySets = new Set();
let reportBlocks = [];
let pendingPickKey = null;

function showEmpty() {
  $('emptyState').style.display = 'flex';
  $('workspace').style.display = 'none';
  $('ctfBar').style.display = 'none';
  $('breadcrumb').textContent = mode === 'ctf' ? 'Capture the Flag' : 'Assignments';
  $('pageTitle').textContent = mode === 'ctf' ? 'BOTSv3 CTF' : 'No assignment selected';
  $('statusPill').style.display = 'none';
  $('submitBtn').style.display = 'none';
  $('reopenBtn').style.display = 'none';
  $('copyBtn').style.display = 'none';
  $('downloadBtn').style.display = 'none';
  $('deleteBtn').style.display = 'none';
  if (mode === 'ctf') {
    $('emptyCard').innerHTML = `<h2>BOTSv3 Capture the Flag</h2>
      <p>Select a question from the sidebar and enter the exact flag below it. A report is optional — use Add report to document your SPL query or technique for bonus points below the answer. Hints can be purchased at a point cost.</p>`;
  } else {
    $('emptyCard').innerHTML = `<h2>No assignment selected</h2>
      <p>Import an assignment brief (Part 1) to create a local ticket. The app creates a separate report template (Part 2) automatically.</p>
      <div class="empty-steps">
        <div class="empty-step"><span class="step-num">1</span><span>Import assignment Part 1 markdown.</span></div>
        <div class="empty-step"><span class="step-num">2</span><span>Add report sections and document your investigation.</span></div>
        <div class="empty-step"><span class="step-num">3</span><span>Submit when the report and evidence are ready.</span></div>
      </div>`;
  }
  setSaveState('Ready', '');
  clearBanner();
}

async function closeTicket() {
  await flushSave();
  currentKey = null;
  currentTicket = null;
  locked = false;
  showEmpty();
  renderList();
}

function defaultHeadingForType(type) {
  const p = BLOCK_PRESETS.find(x => x.type === type);
  return p ? p.heading : 'Custom section';
}

function normalizeBlock(b) {
  return {
    type: b.type || 'custom',
    heading: b.heading || defaultHeadingForType(b.type || 'custom'),
    content: (b.content || '').toString()
  };
}

function ensureReportBlocks(blocks) {
  return Array.isArray(blocks) ? blocks.map(normalizeBlock) : [];
}

function blockTemplate(type) {
  const preset = BLOCK_PRESETS.find(p => p.type === type) || BLOCK_PRESETS[BLOCK_PRESETS.length - 1];
  if (type === 'verdict') {
    return { type, heading: preset.heading, content: '', _verdict: '', _explanation: '' };
  }
  if (type === 'spl_evidence') {
    return { type, heading: preset.heading, content: '', _sets: [{ spl: '', expl: '', evid: '' }] };
  }
  return { type, heading: preset.heading, content: '' };
}

function parseBlocksFromTicket(ticket) {
  const src = ticket || {};
  if (Array.isArray(src.blocks) && src.blocks.length) return ensureReportBlocks(src.blocks);
  // Fallback for legacy flat data payloads.
  const d = src.data || {};
  const blocks = [];
  if ((d.obj || '').trim()) blocks.push({ type: 'objective', heading: 'Investigation Objective', content: d.obj });
  if ((d.spl || '').trim() || (d.expl || '').trim() || (d.evid || '').trim()) {
    const sets = parseQuerySets(d);
    const content = serializeQuerySetsForBlock(sets);
    if (content) blocks.push({ type: 'spl_evidence', heading: 'SPL Queries & Evidence', content });
  }
  if ((d.find || '').trim()) blocks.push({ type: 'findings', heading: 'Findings and Conclusion', content: d.find });
  if ((d.verdict || '').trim() || (d.vexp || '').trim()) {
    const v = (d.verdict || '').trim();
    const e = (d.vexp || '').trim();
    blocks.push({
      type: 'verdict', heading: 'Verdict',
      content: `### Verdict\n${v}\n\n### Explanation\n${e}`.trim(),
      _verdict: v, _explanation: e
    });
  }
  if ((d.rec || '').trim()) blocks.push({ type: 'recommendations', heading: 'Recommendations', content: d.rec });
  return blocks;
}

function escapeHtmlAttr(s) { return esc(s).replace(/'/g, '&#39;'); }

function renderMeta(meta, status) {
  const items = [
    ['Level', meta.level],
    ['Category', meta.category],
    ['Query file', meta.query, true],
    ['Status', statusLabel(status.status)],
    ['Closed', status.submitted ? fmtDateTime(status.submitted) : null]
  ].filter(([, value]) => value);
  $('metaGrid').innerHTML = items.map(([label, value, mono]) => `
    <div class="meta-item">
      <span class="meta-label">${esc(label)}</span>
      <span class="meta-value ${mono ? 'mono' : ''}">${esc(value)}</span>
    </div>`).join('') || '<div class="meta-item"><span class="meta-label">Assignment</span><span class="meta-value">No metadata</span></div>';
}

function renderReport(ticket) {
  reportBlocks = parseBlocksFromTicket(ticket || {});
  collapsedQuerySets = new Set();
  pendingPickKey = null;
  renderReportBlocks();
}

function renderReportBlocks() {
  const quickAdd = !locked
    ? `<div style="display:flex;gap:6px;flex-wrap:wrap;margin-top:10px">${BLOCK_PRESETS.map(p => `<button type="button" class="btn btn-sm" data-add-block="${p.type}">+ ${esc(p.label)}</button>`).join('')}</div>`
    : '';
  let html = `
    <div class="report-section" style="padding:14px 20px;border-bottom:1px solid var(--border-light);background:var(--surface)">
      <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap">
        <div>
          <div class="section-title" style="margin-bottom:4px">Report sections</div>
          <p class="section-hint" style="margin:0">Add only the sections you need. Your report saves as markdown.</p>
        </div>
        <div style="display:flex;gap:8px;flex-wrap:wrap;align-items:center">
          <select id="addBlockType" class="input" style="width:auto;min-width:220px" ${locked ? 'disabled' : ''}>
            ${BLOCK_PRESETS.map(p => `<option value="${p.type}">${esc(p.label)}</option>`).join('')}
          </select>
          <button type="button" class="btn btn-primary btn-sm" id="addBlockBtn" ${locked ? 'disabled' : ''}>Add section</button>
        </div>
      </div>
      ${quickAdd}
    </div>`;

  if (!reportBlocks.length) {
    html += `<div class="report-section"><div class="empty-list" style="padding:18px;border:1px dashed var(--border);border-radius:8px;background:var(--surface-muted)">No report sections yet. Click <strong>Add section</strong> to start.</div></div>`;
  }

  reportBlocks.forEach((block, idx) => {
    html += renderBlock(block, idx);
  });

  $('reportForm').innerHTML = html + '<input type="file" id="pick" accept="image/png,image/jpeg,image/gif,image/webp" multiple hidden>';
  bindReportBlocks();
  renderAllThumbs();
  updateProgress();
  validateForSubmit();
}

function renderBlock(block, idx) {
  const b = reportBlocks[idx];
  const type = b.type || 'custom';
  const heading = b.heading || defaultHeadingForType(type);
  const removeBtn = !locked ? `<button type="button" class="btn btn-sm btn-danger-text" data-remove-block="${idx}">Remove</button>` : '';
  const upBtn = !locked ? `<button type="button" class="btn btn-sm" data-move-block="${idx}" data-dir="-1" ${idx === 0 ? 'disabled' : ''}>↑</button>` : '';
  const downBtn = !locked ? `<button type="button" class="btn btn-sm" data-move-block="${idx}" data-dir="1" ${idx === reportBlocks.length - 1 ? 'disabled' : ''}>↓</button>` : '';
  const headingInput = (type === 'custom')
    ? `<input id="blk_heading_${idx}" class="input" type="text" value="${esc(heading)}" placeholder="Section heading" ${locked ? 'disabled' : ''} style="max-width:420px;font-weight:600">`
    : `<div class="section-title" style="margin:0">${esc(heading)}</div>`;

  let body = '';
  if (type === 'spl_evidence') {
    if (!Array.isArray(b._sets) || !b._sets.length) {
      b._sets = parseQuerySetsFromBlockContent(b.content || '');
    }
    body = `
      <p class="section-hint">Add SPL queries and evidence. Paste screenshots into evidence or use Add screenshot.</p>
      <div id="querySetsWrap_${idx}">${renderQuerySetsForBlock(idx)}</div>
      <div style="margin-top:10px">
        <button type="button" class="btn btn-sm" id="addQuerySetBtn_${idx}" ${locked ? 'disabled' : ''}>+ Add query set</button>
      </div>`;
  } else if (type === 'verdict') {
    const parsed = parseVerdictContent(b.content || '');
    if (b._verdict === undefined) b._verdict = parsed.verdict;
    if (b._explanation === undefined) b._explanation = parsed.explanation;
    const verdict = b._verdict || '';
    const explanation = b._explanation || '';
    body = `
      <p class="section-hint">Optional. Mark as True Positive or False Positive and explain why.</p>
      <div class="verdict-row" role="group" aria-label="Verdict" style="display:flex;gap:8px;margin-bottom:10px">
        <button type="button" class="verdict-btn ${verdict === 'True Positive' ? 'active tp' : ''}" data-verdict-block="${idx}" data-verdict="True Positive" ${locked ? 'disabled' : ''}>True Positive</button>
        <button type="button" class="verdict-btn ${verdict === 'False Positive' ? 'active fp' : ''}" data-verdict-block="${idx}" data-verdict="False Positive" ${locked ? 'disabled' : ''}>False Positive</button>
        <button type="button" class="btn btn-sm" data-verdict-clear="${idx}" ${locked ? 'disabled' : ''}>Clear</button>
      </div>
      <label class="section-title" for="blk_vexp_${idx}">Explanation <span class="opt">(optional)</span></label>
      <textarea id="blk_vexp_${idx}" class="textarea" data-verdict-explanation="${idx}" rows="4" placeholder="Explain why this is a true/false positive..." ${locked ? 'disabled' : ''}>${esc(explanation)}</textarea>`;
  } else {
    const placeholder = type === 'objective' ? 'Describe what you intend to investigate.'
      : type === 'findings' ? 'Summarize the actual results and what they mean.'
      : type === 'recommendations' ? 'List concrete next steps or mitigations.'
      : 'Write markdown content for this section...';
    const rows = type === 'objective' ? 4 : type === 'recommendations' ? 4 : 6;
    body = `<textarea id="blk_content_${idx}" class="textarea" data-block-content="${idx}" rows="${rows}" placeholder="${esc(placeholder)}" ${locked ? 'disabled' : ''}>${esc(b.content || '')}</textarea>`;
  }

  return `
    <div class="report-section" data-block-index="${idx}">
      <div style="display:flex;align-items:flex-start;justify-content:space-between;gap:12px;margin-bottom:10px">
        <div style="min-width:0;flex:1">${headingInput}
          ${type !== 'custom' ? `<p class="section-hint" style="margin:4px 0 0">${esc(blockHint(type))}</p>` : '<p class="section-hint" style="margin:4px 0 0">Custom heading and markdown body.</p>'}
        </div>
        <div style="display:flex;gap:6px;flex-wrap:wrap">${upBtn}${downBtn}${removeBtn}</div>
      </div>
      ${body}
    </div>`;
}

function blockHint(type) {
  switch (type) {
    case 'objective': return 'State the investigation goal and scope.';
    case 'spl_evidence': return 'Document the query and supporting evidence.';
    case 'findings': return 'Summarize what the evidence shows.';
    case 'verdict': return 'Optional classification and reasoning.';
    case 'recommendations': return 'Concrete follow-up actions.';
    default: return '';
  }
}

function addBlock(type) {
  if (locked) return;
  syncAllBlocksFromDom();
  const b = blockTemplate(type);
  reportBlocks.push(b);
  renderReportBlocks();
  const idx = reportBlocks.length - 1;
  const focusEl = type === 'spl_evidence' ? $('f_b' + idx + '_spl_0')
    : type === 'verdict' ? $('blk_vexp_' + idx)
    : type === 'custom' ? $('blk_heading_' + idx)
    : $('blk_content_' + idx);
  if (focusEl) focusEl.focus();
  scheduleSave();
}

async function removeBlock(idx) {
  if (locked || !reportBlocks[idx]) return;
  syncAllBlocksFromDom();
  const hasContent = isBlockNonEmpty(reportBlocks[idx]);
  if (hasContent) {
    const ok = await confirmDialog({
      title: 'Remove this section?',
      message: 'The section content will be removed from the report. Screenshots referenced only by this section will be deleted from the ticket folder.',
      okText: 'Remove section',
      danger: true
    });
    if (!ok) return;
  }
  reportBlocks.splice(idx, 1);
  collapsedQuerySets = new Set();
  renderReportBlocks();
  scheduleSave();
  cleanupRemovedScreenshots();
}

function moveBlock(idx, dir) {
  if (locked) return;
  const target = idx + dir;
  if (target < 0 || target >= reportBlocks.length) return;
  syncAllBlocksFromDom();
  [reportBlocks[idx], reportBlocks[target]] = [reportBlocks[target], reportBlocks[idx]];
  collapsedQuerySets = new Set();
  renderReportBlocks();
  scheduleSave();
}

function parseVerdictContent(content) {
  const text = String(content || '');
  let verdict = '';
  const m = text.match(/#{2,3}\s*Verdict\s*\n([\s\S]*?)(?:\n#{2,3}\s*Explanation\b|$)/i);
  if (m) {
    const v = m[1].trim();
    if (/true positive/i.test(v)) verdict = 'True Positive';
    else if (/false positive/i.test(v)) verdict = 'False Positive';
  } else {
    if (/^\s*true positive\s*$/im.test(text)) verdict = 'True Positive';
    if (/^\s*false positive\s*$/im.test(text)) verdict = 'False Positive';
  }
  let explanation = '';
  const em = text.match(/#{2,3}\s*Explanation\s*\n([\s\S]*)$/i);
  if (em) explanation = em[1].trim();
  else if (!m) explanation = text.trim();
  if (explanation === '[Explain why this is a true positive or false positive.]') explanation = '';
  return { verdict, explanation };
}

function serializeVerdictBlock(idx) {
  const b = reportBlocks[idx];
  if (!b) return '';
  const parsed = parseVerdictContent(b.content || '');
  const verdict = b._verdict !== undefined ? b._verdict : parsed.verdict;
  const expEl = document.getElementById('blk_vexp_' + idx);
  const explanation = expEl ? expEl.value : (b._explanation !== undefined ? b._explanation : parsed.explanation);
  if (!verdict && !String(explanation || '').trim()) return '';
  return `### Verdict\n${verdict || ''}\n\n### Explanation\n${String(explanation || '').trim()}`.trim();
}

function splitByQueryMarkers(text) {
  const s = String(text || '').trim();
  if (!s) return [];
  const re = /^\s*---\s*Query\s+\d+\s*---\s*$/m;
  if (!re.test(s)) return [s];
  const parts = s.split(re).map(x => x.trim());
  if (parts.length && !parts[0]) parts.shift();
  while (parts.length && !parts[parts.length - 1]) parts.pop();
  return parts;
}

function classifyLegacyHeading(h) {
  const label = String(h || '').toLowerCase().replace(/^\d+[\.\)]\s*/, '').trim();
  if (/^(query\s+)?explanation$/.test(label)) return 'expl';
  if (/^(screenshots?\s*\/?\s*)?evidence$/.test(label)) return 'evid';
  if (/^spl\s+quer/.test(label) || /^queries\b/.test(label)) return 'spl';
  return '';
}

function stripOuterSplFence(text) {
  let s = String(text || '').trim();
  if (/^```/.test(s) && /```\s*$/.test(s)) {
    s = s.replace(/^```(?:spl)?\s*\n?/i, '').replace(/\n?```\s*$/, '').trim();
  }
  return s;
}

function parseLegacyMergedQueryBlock(text) {
  const sections = { spl: [], expl: [], evid: [] };
  let cur = 'spl';
  for (const line of String(text || '').split('\n')) {
    const hm = line.match(/^##\s+(.+?)\s*$/);
    const kind = hm ? classifyLegacyHeading(hm[1]) : '';
    if (kind) { cur = kind; continue; }
    sections[cur].push(line);
  }
  const splParts = splitByQueryMarkers(stripOuterSplFence(sections.spl.join('\n')));
  const explParts = splitByQueryMarkers(sections.expl.join('\n').trim());
  const evidParts = splitByQueryMarkers(sections.evid.join('\n').trim());
  const n = Math.max(splParts.length, explParts.length, evidParts.length, 1);
  const sets = [];
  for (let i = 0; i < n; i++) {
    sets.push({ spl: splParts[i] || '', expl: explParts[i] || '', evid: evidParts[i] || '' });
  }
  return sets;
}

function parseQueryChunk(chunkRaw) {
  const chunk = String(chunkRaw || '').trim();
  if (!chunk) return { spl: '', expl: '', evid: '' };
  let spl = '';
  let rest = chunk;
  const fm = chunk.match(/```(?:spl)?[^\n]*\n([\s\S]*?)```/i);
  if (fm) {
    spl = fm[1].trim();
    rest = (chunk.slice(0, fm.index) + chunk.slice(fm.index + fm[0].length)).trim();
  }
  const buf = { rest: [], expl: [], evid: [] };
  let cur = 'rest';
  for (const line of rest.split('\n')) {
    const hm = line.match(/^#{2,3}\s+(.+?)\s*$/);
    const kind = hm ? classifyLegacyHeading(hm[1]) : '';
    if (kind === 'expl') { cur = 'expl'; continue; }
    if (kind === 'evid') { cur = 'evid'; continue; }
    buf[cur].push(line);
  }
  let expl = buf.expl.join('\n').trim();
  let evid = buf.evid.join('\n').trim();
  const leftover = buf.rest.join('\n').trim();
  if (leftover) {
    if (!spl) spl = stripOuterSplFence(leftover);
    else if (!expl) {
      if (/!\[[^\]]*\]\(screenshots\//.test(leftover) && !/[a-zA-Z]{4,}/.test(leftover.replace(/!\[[^\]]*\]\([^)]+\)/g, ''))) evid = evid || leftover;
      else expl = leftover;
    } else if (!evid) {
      evid = leftover;
    }
  }
  return { spl, expl, evid };
}

function parseQuerySetsFromBlockContent(content) {
  const text = String(content || '').trim();
  if (!text) return [{ spl: '', expl: '', evid: '' }];
  // Legacy merged format: top-level "## Query Explanation" / "## Screenshots / Evidence" sections.
  if (/^##\s+(?:\d+[\.\)]\s*)?(?:Query\s+)?Explanation\s*$/im.test(text)
      || /^##\s+(?:\d+[\.\)]\s*)?(?:Screenshots?\s*\/?\s*)?Evidence\s*$/im.test(text)) {
    return parseLegacyMergedQueryBlock(text);
  }
  const chunks = splitByQueryMarkers(text);
  const sets = (chunks.length ? chunks : [text]).map(parseQueryChunk);
  return sets.length ? sets : [{ spl: '', expl: '', evid: '' }];
}

// Legacy flat-data query set parser (used only when a response has no blocks array).
function parseQuerySets(data) {
  const d = data || {};
  const spl = String(d.spl || '').trim();
  const expl = String(d.expl || '').trim();
  const evid = String(d.evid || '').trim();
  const marker = /^\s*--- Query \d+ ---\s*$/m;
  if (marker.test(spl) || marker.test(expl) || marker.test(evid)) {
    const splParts = splitByQueryMarkers(spl);
    const explParts = splitByQueryMarkers(expl);
    const evidParts = splitByQueryMarkers(evid);
    const n = Math.max(splParts.length, explParts.length, evidParts.length, 1);
    const sets = [];
    for (let i = 0; i < n; i++) {
      sets.push({ spl: splParts[i] || '', expl: explParts[i] || '', evid: evidParts[i] || '' });
    }
    return sets.length ? sets : [{ spl: '', expl: '', evid: '' }];
  }
  return [{ spl, expl, evid }];
}

function serializeQuerySetsForBlock(sets) {
  const clean = ((sets && sets.length) ? sets : [{ spl: '', expl: '', evid: '' }]).map(s => ({
    spl: (s.spl || '').trim(),
    expl: (s.expl || '').trim(),
    evid: (s.evid || '').trim()
  }));
  const nonEmpty = clean.filter(s => s.spl || s.expl || s.evid);
  if (!nonEmpty.length) return '';
  const parts = clean.map((s, i) => {
    const lines = [];
    lines.push('```spl');
    lines.push(s.spl || '');
    lines.push('```');
    lines.push('');
    lines.push('### Query Explanation');
    lines.push(s.expl || '');
    lines.push('');
    lines.push('### Evidence');
    lines.push(s.evid || '');
    const chunk = lines.join('\n').trim();
    return clean.length > 1 ? `--- Query ${i + 1} ---\n${chunk}` : chunk;
  });
  return parts.join('\n\n').trim();
}

function getBlockSets(blockIdx) {
  const b = reportBlocks[blockIdx];
  if (!b) return [{ spl: '', expl: '', evid: '' }];
  if (!Array.isArray(b._sets) || !b._sets.length) b._sets = parseQuerySetsFromBlockContent(b.content || '');
  return b._sets;
}

function setBlockSets(blockIdx, sets) {
  if (reportBlocks[blockIdx]) reportBlocks[blockIdx]._sets = (sets && sets.length) ? sets : [{ spl: '', expl: '', evid: '' }];
}

function inputValueOr(id, fallback) {
  const el = document.getElementById(id);
  return el ? el.value : (fallback || '');
}

function syncQuerySetsFromDom(blockIdx) {
  const block = reportBlocks[blockIdx];
  if (!block || block.type !== 'spl_evidence') return;
  if (!$('querySetsWrap_' + blockIdx)) return;
  const sets = getBlockSets(blockIdx);
  setBlockSets(blockIdx, sets.map((set, i) => ({
    spl: inputValueOr(`f_b${blockIdx}_spl_${i}`, set.spl),
    expl: inputValueOr(`f_b${blockIdx}_expl_${i}`, set.expl),
    evid: inputValueOr(`f_b${blockIdx}_evid_${i}`, set.evid)
  })));
}

function syncBlockFromDom(idx) {
  const b = reportBlocks[idx];
  if (!b) return;
  const headingEl = document.getElementById('blk_heading_' + idx);
  if (headingEl) b.heading = headingEl.value;
  if (b.type === 'spl_evidence') {
    syncQuerySetsFromDom(idx);
    b.content = serializeQuerySetsForBlock(getBlockSets(idx));
  } else if (b.type === 'verdict') {
    const exp = document.getElementById('blk_vexp_' + idx);
    if (exp) b._explanation = exp.value;
    b.content = serializeVerdictBlock(idx);
  } else {
    const el = document.getElementById('blk_content_' + idx);
    if (el) b.content = el.value;
  }
}

function syncAllBlocksFromDom() {
  reportBlocks.forEach((_, idx) => syncBlockFromDom(idx));
}

function isBlockNonEmpty(block) {
  syncBlockFromDom(reportBlocks.indexOf(block));
  return String(block.content || '').trim().length > 0;
}

function collectData() {
  syncAllBlocksFromDom();
  return {
    blocks: reportBlocks.map(b => ({
      type: b.type || 'custom',
      heading: b.heading || defaultHeadingForType(b.type || 'custom'),
      content: b.content || ''
    }))
  };
}

function reportHasContent() {
  syncAllBlocksFromDom();
  return reportBlocks.some(b => String(b.content || '').trim().length > 0);
}

function completionInfo() {
  const done = (reportHasContent() ? 1 : 0) + (anyScreenshot() ? 1 : 0);
  return { done, total: 2, pct: Math.round((done / 2) * 100) };
}

function updateProgress() {
  const info = completionInfo();
  $('progressText').textContent = `${info.done}/${info.total} ${mode === 'ctf' ? 'filled (optional)' : 'ready'}`;
  $('progressFill').style.width = info.pct + '%';
}

function markMissing(missing) {
  const contentMissing = missing.includes('content');
  const evidMissing = missing.includes('evid');
  reportBlocks.forEach((b, idx) => {
    if (b.type === 'spl_evidence') {
      getBlockSets(idx).forEach((_, i) => {
        const evid = document.getElementById(`f_b${idx}_evid_${i}`);
        if (evid) evid.classList.toggle('missing', evidMissing && !anyScreenshot());
      });
      return;
    }
    const exp = document.getElementById('blk_vexp_' + idx);
    if (exp) exp.classList.toggle('missing', contentMissing && !exp.value.trim());
    const el = document.getElementById('blk_content_' + idx);
    if (el) el.classList.toggle('missing', contentMissing && !el.value.trim());
  });
}

function validateForSubmit() {
  if (mode === 'ctf') { markMissing([]); return []; }
  syncAllBlocksFromDom();
  const missing = [];
  if (!reportBlocks.some(b => String(b.content || '').trim())) missing.push('content');
  if (!anyScreenshot()) missing.push('evid');
  markMissing(missing);
  return missing;
}

function missingLabels(keys) {
  const map = {
    content: 'report content (add a section and fill it in)',
    evid: 'at least one screenshot'
  };
  return keys.map(k => map[k] || k);
}

function querySetSummary(set) {
  const parts = [];
  if ((set.spl || '').trim()) parts.push('SPL');
  if ((set.expl || '').trim()) parts.push('Explanation');
  if (hasScreenshot(set.evid)) parts.push('Evidence');
  return parts.length ? parts.join(' · ') : 'empty';
}

function renderQuerySetsForBlock(blockIdx) {
  const sets = getBlockSets(blockIdx);
  return sets.map((set, i) => querySetBlock(blockIdx, set, i, sets.length)).join('');
}

function querySetBlock(blockIdx, set, i, total) {
  const n = i + 1;
  const key = `${blockIdx}:${i}`;
  const collapsed = collapsedQuerySets.has(key);
  const removeBtn = (total > 1 && !locked)
    ? `<button type="button" class="btn btn-sm btn-danger-text" data-remove-set="${key}">Remove</button>`
    : '';
  return `
    <div class="query-set ${collapsed ? 'collapsed' : ''}" data-set-index="${i}" data-set-key="${key}">
      <div class="query-set-head">
        <div class="query-set-title">
          Query set ${n}${collapsed ? `<span class="query-set-summary">${esc(querySetSummary(set))}</span>` : ''}
        </div>
        <div class="query-set-actions">
          <button type="button" class="btn btn-sm query-set-toggle" data-toggle-set="${key}" aria-expanded="${collapsed ? 'false' : 'true'}" title="${collapsed ? 'Expand' : 'Minimize'} query set ${n}" aria-label="${collapsed ? 'Expand' : 'Minimize'} query set ${n}">${collapsed ? '↓' : '↑'}</button>
          ${removeBtn}
        </div>
      </div>
      ${collapsed ? '' : `<div class="query-set-body">
      <div class="field">
        <div>
          <label class="section-title" for="f_b${blockIdx}_spl_${i}">SPL query</label>
          <p class="section-hint">The SPL query used for this investigation step.</p>
        </div>
        <textarea id="f_b${blockIdx}_spl_${i}" class="textarea mono" placeholder="index=... | ..." ${locked ? 'disabled' : ''} aria-label="SPL query ${n}">${esc(set.spl || '')}</textarea>
      </div>
      <div class="field">
        <div>
          <label class="section-title" for="f_b${blockIdx}_expl_${i}">Query explanation</label>
          <p class="section-hint">Explain how this query works and why it answers the objective.</p>
        </div>
        <textarea id="f_b${blockIdx}_expl_${i}" class="textarea" placeholder="Explain the logic, key fields, and commands used." ${locked ? 'disabled' : ''} aria-label="Query explanation ${n}">${esc(set.expl || '')}</textarea>
      </div>
      <div class="field">
        <div>
          <label class="section-title" for="f_b${blockIdx}_evid_${i}">Screenshots / evidence</label>
          <p class="section-hint">Attach screenshots or paste images for this query. At least one screenshot is required before submission.</p>
        </div>
        <textarea id="f_b${blockIdx}_evid_${i}" class="textarea" placeholder="Add notes about the evidence, and paste or upload screenshots." ${locked ? 'disabled' : ''} aria-label="Screenshots / evidence ${n}" data-evidence-index="${key}">${esc(set.evid || '')}</textarea>
        <div class="dropzone" id="dropZone_b${blockIdx}_${i}" data-drop-index="${key}">
          <div><strong>Add evidence:</strong> paste an image, drag files here, or use the file picker.</div>
          <button type="button" class="btn btn-sm" data-pick-index="${key}" ${locked ? 'disabled' : ''}>Add screenshot</button>
        </div>
        <div class="thumbs" id="thumbs_b${blockIdx}_${i}"></div>
      </div>
      </div>`}
    </div>`;
}

function bindReportBlocks() {
  document.querySelectorAll('[data-add-block]').forEach(btn => {
    btn.onclick = () => addBlock(btn.dataset.addBlock);
  });
  const addBlockBtn = $('addBlockBtn');
  if (addBlockBtn) addBlockBtn.onclick = () => addBlock($('addBlockType')?.value || 'custom');

  reportBlocks.forEach((block, idx) => {
    const headingInput = document.getElementById('blk_heading_' + idx);
    if (headingInput) {
      headingInput.disabled = locked;
      headingInput.addEventListener('input', () => {
        reportBlocks[idx].heading = headingInput.value;
        scheduleSave();
      });
    }
    const contentEl = document.getElementById('blk_content_' + idx);
    if (contentEl) {
      contentEl.disabled = locked;
      contentEl.addEventListener('input', () => {
        reportBlocks[idx].content = contentEl.value;
        if (contentEl.classList.contains('missing')) validateForSubmit();
        scheduleSave();
        updateProgress();
      });
    }
    const expEl = document.getElementById('blk_vexp_' + idx);
    if (expEl) {
      expEl.disabled = locked;
      expEl.addEventListener('input', () => {
        reportBlocks[idx]._explanation = expEl.value;
        reportBlocks[idx].content = serializeVerdictBlock(idx);
        if (expEl.classList.contains('missing')) validateForSubmit();
        scheduleSave();
        updateProgress();
      });
    }
    document.querySelectorAll(`[data-verdict-block="${idx}"]`).forEach(btn => {
      btn.disabled = locked;
      btn.onclick = () => {
        if (locked) return;
        reportBlocks[idx]._verdict = btn.dataset.verdict || '';
        reportBlocks[idx].content = serializeVerdictBlock(idx);
        document.querySelectorAll(`[data-verdict-block="${idx}"]`).forEach(other => {
          other.classList.toggle('active', other.dataset.verdict === reportBlocks[idx]._verdict);
          other.classList.toggle('tp', reportBlocks[idx]._verdict === 'True Positive' && other.dataset.verdict === 'True Positive');
          other.classList.toggle('fp', reportBlocks[idx]._verdict === 'False Positive' && other.dataset.verdict === 'False Positive');
        });
        markMissing(validateForSubmit());
        scheduleSave();
        updateProgress();
      };
    });
    const clearVerdict = document.querySelector(`[data-verdict-clear="${idx}"]`);
    if (clearVerdict) {
      clearVerdict.disabled = locked;
      clearVerdict.onclick = () => {
        if (locked) return;
        reportBlocks[idx]._verdict = '';
        reportBlocks[idx].content = serializeVerdictBlock(idx);
        document.querySelectorAll(`[data-verdict-block="${idx}"]`).forEach(other => other.classList.remove('active', 'tp', 'fp'));
        markMissing(validateForSubmit());
        scheduleSave();
        updateProgress();
      };
    }
    const removeBtn = document.querySelector(`[data-remove-block="${idx}"]`);
    if (removeBtn) removeBtn.onclick = () => removeBlock(idx);
    document.querySelectorAll(`[data-move-block="${idx}"]`).forEach(btn => {
      btn.onclick = () => moveBlock(idx, Number(btn.dataset.dir));
    });
    if (block.type === 'spl_evidence') bindQuerySetBlock(idx);
  });
}

function bindQuerySetBlock(blockIdx) {
  const block = reportBlocks[blockIdx];
  if (!block || block.type !== 'spl_evidence') return;
  const sets = getBlockSets(blockIdx);
  const addSetBtn = $('addQuerySetBtn_' + blockIdx);
  if (addSetBtn) addSetBtn.onclick = () => addQuerySet(blockIdx);

  sets.forEach((set, i) => {
    const key = `${blockIdx}:${i}`;
    const toggle = document.querySelector(`[data-toggle-set="${key}"]`);
    if (toggle) toggle.onclick = () => toggleQuerySet(blockIdx, i);
    const rm = document.querySelector(`[data-remove-set="${key}"]`);
    if (rm) rm.onclick = () => removeQuerySet(blockIdx, i);

    const spl = document.getElementById(`f_b${blockIdx}_spl_${i}`);
    const expl = document.getElementById(`f_b${blockIdx}_expl_${i}`);
    const evid = document.getElementById(`f_b${blockIdx}_evid_${i}`);
    [spl, expl, evid].forEach(el => {
      if (!el) return;
      el.disabled = locked;
      el.addEventListener('input', () => {
        syncQuerySetsFromDom(blockIdx);
        if (el.classList.contains('missing')) validateForSubmit();
        if (el === evid) {
          block.content = serializeQuerySetsForBlock(getBlockSets(blockIdx));
          scheduleScreenshotCleanup();
        }
        scheduleSave();
        updateProgress();
      });
    });
    if (evid) {
      evid.addEventListener('paste', e => onPasteEvidence(e, blockIdx, i));
      evid.addEventListener('dragover', e => {
        if (locked) return;
        e.preventDefault();
        $('dropZone_b' + blockIdx + '_' + i)?.classList.add('drag');
      });
      evid.addEventListener('dragleave', () => $('dropZone_b' + blockIdx + '_' + i)?.classList.remove('drag'));
      evid.addEventListener('drop', e => onDropEvidence(e, blockIdx, i));
    }
    const drop = $('dropZone_b' + blockIdx + '_' + i);
    if (drop) {
      drop.addEventListener('dragover', e => {
        if (locked) return;
        e.preventDefault();
        drop.classList.add('drag');
      });
      drop.addEventListener('dragleave', () => drop.classList.remove('drag'));
      drop.addEventListener('drop', e => onDropEvidence(e, blockIdx, i));
    }
    const pickBtn = document.querySelector(`[data-pick-index="${key}"]`);
    if (pickBtn) pickBtn.onclick = () => {
      if (locked) return;
      pendingPickKey = key;
      $('pick').click();
    };
  });

  const pick = $('pick');
  if (pick) pick.onchange = async e => {
    const files = [...(e.target.files || [])];
    e.target.value = '';
    const key = pendingPickKey || `${blockIdx}:0`;
    const [bi, si] = key.split(':').map(Number);
    for (const file of files) await queueUploadScreenshot(file, bi, si);
  };
}

function toggleQuerySet(blockIdx, setIdx) {
  if (locked) return;
  const key = `${blockIdx}:${setIdx}`;
  syncQuerySetsFromDom(blockIdx);
  if (collapsedQuerySets.has(key)) collapsedQuerySets.delete(key);
  else collapsedQuerySets.add(key);
  const wrap = $('querySetsWrap_' + blockIdx);
  if (!wrap) return;
  wrap.innerHTML = renderQuerySetsForBlock(blockIdx);
  bindQuerySetBlock(blockIdx);
  renderAllThumbs();
}

function addQuerySet(blockIdx) {
  if (locked) return;
  syncQuerySetsFromDom(blockIdx);
  const sets = getBlockSets(blockIdx);
  sets.push({ spl: '', expl: '', evid: '' });
  setBlockSets(blockIdx, sets);
  reportBlocks[blockIdx].content = serializeQuerySetsForBlock(sets);
  const wrap = $('querySetsWrap_' + blockIdx);
  if (wrap) {
    wrap.innerHTML = renderQuerySetsForBlock(blockIdx);
    bindQuerySetBlock(blockIdx);
    const idx = sets.length - 1;
    const el = document.getElementById(`f_b${blockIdx}_spl_${idx}`);
    if (el) el.focus();
    renderThumbs(blockIdx, idx);
  }
  updateProgress();
  scheduleSave();
}

async function removeQuerySet(blockIdx, setIdx) {
  if (locked) return;
  const sets = getBlockSets(blockIdx);
  if (sets.length <= 1) return;
  const ok = await confirmDialog({
    title: 'Remove this query set?',
    message: `Query set ${setIdx + 1} and its text will be removed. Any screenshots referenced only by this query set will be deleted from the ticket folder.`,
    okText: 'Remove query set',
    danger: true
  });
  if (!ok) return;
  syncQuerySetsFromDom(blockIdx);
  sets.splice(setIdx, 1);
  setBlockSets(blockIdx, sets);
  reportBlocks[blockIdx].content = serializeQuerySetsForBlock(sets);
  const nextCollapsed = new Set();
  collapsedQuerySets.forEach(key => {
    const [b, s] = key.split(':').map(Number);
    if (b !== blockIdx) nextCollapsed.add(key);
    else if (s < setIdx) nextCollapsed.add(key);
    else if (s > setIdx) nextCollapsed.add(`${b}:${s - 1}`);
  });
  collapsedQuerySets = nextCollapsed;
  const wrap = $('querySetsWrap_' + blockIdx);
  if (wrap) {
    wrap.innerHTML = renderQuerySetsForBlock(blockIdx);
    bindQuerySetBlock(blockIdx);
  }
  renderAllThumbs();
  markMissing(validateForSubmit());
  updateProgress();
  scheduleSave();
  cleanupRemovedScreenshots();
}
