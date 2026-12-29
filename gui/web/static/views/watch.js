// Watch: the node's live events, selected by the
// same filter flags as poon watch, poon pools, poon history and the rest. The
// filter is only turned into flags here; poon applies it (pkg/filter).
import * as api from '../api.js';
import { el, choices, cmdLine, panel, form, flag, mountAll } from '../views.js';
import { parseJSON, render } from '../render.js';
import * as where from '../where.js';

// KINDS are poon watch's event kinds (pkg/filter), each with what it means
// in a few words for its tooltip (S8-11, D374, D380, D381).
const KINDS = [
  { value: 'tx', title: 'A transaction the node took in' },
  { value: 'dropped', title: 'A pending transaction the node let go of' },
  { value: 'grind', title: 'What a grind job did' },
  { value: 'credit-entry', title: 'A credit entry the node took in' },
  { value: 'pool-entry', title: 'A pool entry the node took in' },
  { value: 'history-switch', title: 'A pool\'s selected history switched' },
  { value: 'batch', title: 'A batch release the node took in' },
  { value: 'batch-switch', title: 'The series now runs another version of a batch' },
  { value: 'carried', title: 'A transaction carried into the new history after a switch' },
  { value: 'void', title: 'A transaction that can no longer apply after a switch' },
];
// Bounds on what the view keeps, so a busy node cannot exhaust the tab
// (GUI-007 in security/gui/findings): table rows and events held while
// paused, the error text's tail, and one unfinished line.
const MAX_EVENTS = 1000;
const LIVE_ROWS = 200;
const DRAW_EVERY = 100;
const MAX_ERR = 64 << 10;
const MAX_LINE = 1 << 20;

// filterFields are the form fields of a filter (Watch adds the kinds as
// boxes); filterFlags turns their values into poon's filter flags (comma
// lists, as poon takes them).
export const filterFields = () => [
  { name: 'series', label: 'Series', placeholder: 'comma list: testnet, default, or the start of an id' },
  { name: 'pool', label: 'Pools', placeholder: 'comma list' },
  { name: 'serial', label: 'Credit serials', placeholder: 'comma list' },
  { name: 'address', label: 'Addresses', placeholder: 'comma list' },
  { name: 'addressPolicy', label: 'Address policies', placeholder: 'hex, comma list' },
  { name: 'tid', label: 'Transaction ids', placeholder: 'comma list' },
];
export const filterFlags = v => [
  ...flag('series', v.series), ...flag('pool', v.pool), ...flag('serial', v.serial),
  ...flag('address', v.address), ...flag('address-policy', v.addressPolicy),
  ...flag('tid', v.tid), ...flag('kind', v.kind),
].map(a => a.replace(/\s+/g, ''));

const short = h => (typeof h === 'string' && h.length > 16) ? `${h.slice(0, 10)}…${h.slice(-6)}` : (h ?? '');

// clock shows poon's UTC time as local time to the millisecond, like the
// Jobs view; the time exactly as printed is in the tooltip.
function clock(t) {
  const d = new Date(t);
  if (!t || isNaN(d)) return el('span', {}, t || '');
  const pad = (n, w = 2) => String(n).padStart(w, '0');
  return el('time', { datetime: t, title: t }, `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}.${pad(d.getMilliseconds(), 3)}`);
}

const count = (xs, one, many = one + 's') => { const n = Array.isArray(xs) ? xs.length : 0; return `${n} ${n === 1 ? one : many}`; };

// eventWhat says in a few words what one event of poon watch is about,
// from the fields it printed; it computes nothing.
export function eventWhat(ev) {
  const ce = ev.credit_entry, pe = ev.pool_entry, hs = ev.history, rel = ev.release;
  switch (ev.kind) {
    case 'credit-entry': return ce ? `credit entry ${short(ce.hash)} for credit ${ce.credit_serial_id ?? ''}${ce.pending ? ', pending' : ''}` : '';
    case 'pool-entry': return pe ? `pool entry ${short(pe.hash)}, ${count(pe.credit_entries, 'credit entry', 'credit entries')}${pe.outcome ? `, ${pe.outcome}` : ''}` : '';
    case 'history-switch': return hs ? `history switched after ${short(hs.fork)}: ${count(hs.out, 'pool entry', 'pool entries')} out, ${hs.in ? hs.in.length : 0} in` : '';
    case 'batch': return `batch ${short(ev.batch)}${rel && rel.rival ? ', another version' : ''}`;
    case 'batch-switch': return `now runs batch version ${short(ev.batch)}`;
    case 'carried': return `carried into the new history${ev.displaced_from ? ` from ${short(ev.displaced_from)}` : ''}`;
    case 'void': return `void: can no longer apply${ev.displaced_from ? ` (was in ${short(ev.displaced_from)})` : ''}`;
  }
  return '';
}

// eventRow is one line of the live table: what poon watch printed, laid out.
function eventRow(ev) {
  const what = eventWhat(ev);
  const tr = el('tr', { class: `ev ev-${ev.kind}` },
    el('td', { class: 'num' }, String(ev.seq ?? '')),
    el('td', {}, clock(ev.time)),
    el('td', {}, el('span', { class: `kind kind-${ev.kind}` }, ev.kind)),
    el('td', { class: 'num' }, String(ev.pool ?? '')),
    // The tid is shown, copied and linked the same way as in every other view.
    el('td', {}, ev.tid ? render(ev.tid, 0, 'tid') : ''),
    el('td', {}, what),
    el('td', {}, ev.origin ? `${ev.origin}${ev.from ? ' ' + ev.from : ''}` : ''));
  tr.tabIndex = 0;
  tr.title = 'Show the whole event';
  return tr;
}

// The Watch panel is built once and kept, like the terminal's pane, so a
// running watch and its table survive switching views (GREEN-015): a
// look-up link from an event to the History does not lose the stream. Stop
// stays explicit, and the Watch tab shows a dot while it runs.
//
// While the view is away the poon watch job keeps running on the server,
// but the page closes its event stream and remembers the next output
// sequence number; coming back follows again from there (?from=), so the
// browser holds no stream and parses nothing in the background, and no
// output is missed unless the server dropped it (GUI-008 in
// security/gui/findings).
let watchPanel = null;
let panelHooks = null; // {detach, attach} of the built panel

function buildWatch(ctx) {
  const fields = filterFields();
  const inputs = {};
  const f = el('form', { class: 'fields', autocomplete: 'off' });
  for (const fd of fields) {
    inputs[fd.name] = el('input', { name: fd.name, placeholder: fd.placeholder, spellcheck: 'false' });
    f.append(el('label', {}, el('span', {}, fd.label), inputs[fd.name]));
  }
  // Kinds are boxes to tick rather than words to remember. None ticked
  // means every kind, as an empty -kind does.
  const kinds = choices('kind', KINDS, 'Kinds (none ticked: all)', 'kind');
  f.append(kinds);
  const notices = el('input', { type: 'checkbox', name: 'notices' });
  f.append(el('label', { class: 'check' }, el('span', {}, 'Show stream notices (hello, ping, missed, end)'), notices));
  const values = () => ({ ...Object.fromEntries(fields.map(fd => [fd.name, inputs[fd.name].value.trim()])),
    kind: kinds.value() });
  const args = () => ['watch', ...where.flags(), ...flag('notices', notices.checked), ...filterFlags(values())];
  const line = cmdLine(args(), ctx);
  f.addEventListener('input', () => line.set(args()));
  const startBtn = el('button', { type: 'submit', class: 'primary' }, 'Start watching');
  const pauseBtn = el('button', { type: 'button', disabled: true }, 'Pause');
  const stopBtn = el('button', { type: 'button', disabled: true }, 'Stop');
  const clearBtn = el('button', { type: 'button' }, 'Clear');
  f.append(el('div', { class: 'actions' }, startBtn, ' ', pauseBtn, ' ', stopBtn, ' ', clearBtn));

  const state = el('div', { class: 'run-status' }, 'Not watching.');
  const counts = el('div', { class: 'counts hint' });
  const body = el('tbody');
  const table = el('table', { class: 'data events' },
    el('thead', {}, el('tr', {}, ...['seq', 'time', 'kind', 'pool', 'tid', 'what', 'origin'].map(h => el('th', {}, h)))), body);
  // While events arrive, only the newest LIVE_ROWS rows are laid out: the
  // browser lays out a whole table on every change, and 1000 rows cost
  // most of a frame (ORANGE-001). All MAX_EVENTS rows stay in the table,
  // and "Show all" or Pause shows them.
  const allBox = el('input', { type: 'checkbox' });
  const showAll = () => table.classList.toggle('all', allBox.checked || paused);
  allBox.addEventListener('input', showAll);
  const rowsNote = el('label', { class: 'check hint' }, allBox, ` Show all ${MAX_EVENTS} kept rows (while live, the newest ${LIVE_ROWS} show; Pause shows all)`);
  const detail = el('div', { class: 'event-detail' });
  const errOut = el('pre', { class: 'text-out err', hidden: true });

  let job = null, unfollow = null, paused = false, held = [], heldDropped = 0, buf = '';
  let next = 0; // the job's next output sequence number, to follow from
  // errAppend adds text to the error box, keeping its last MAX_ERR
  // characters.
  const errAppend = text => {
    errOut.hidden = false;
    let t = errOut.textContent + text;
    if (t.length > MAX_ERR) t = '[earlier errors dropped]\n' + t.slice(-MAX_ERR);
    errOut.textContent = t;
  };
  const tally = {};
  const showCounts = () => { counts.textContent = Object.entries(tally).map(([k, n]) => `${k} ${n}`).join(' · '); };
  // Events are counted as they arrive but drawn once per frame
  // (ORANGE-001): a frame takes at most the newest MAX_EVENTS waiting,
  // builds their rows in one fragment, and lays the table out once.
  // Rows and events are kept in a WeakMap for the one click handler.
  const evOf = new WeakMap();
  // A busy stream is drawn at most every DRAW_EVERY ms (ORANGE-006):
  // each draw lays the table out again, so ten draws a second cost a
  // sixth of sixty, and a table that changes ten times a second still
  // reads as live.
  let pending = [], drawn = 0, frame = 0, timer = 0, lastDraw = -Infinity;
  const schedule = () => {
    if (frame || timer) return;
    const wait = lastDraw + DRAW_EVERY - performance.now();
    if (wait <= 0) frame = requestAnimationFrame(flush);
    else timer = setTimeout(() => { timer = 0; frame = requestAnimationFrame(flush); }, wait);
  };
  const flush = () => {
    frame = 0;
    lastDraw = performance.now();
    const evs = pending.length > MAX_EVENTS ? pending.slice(-MAX_EVENTS) : pending;
    pending = [];
    showCounts();
    const frag = document.createDocumentFragment();
    for (let i = evs.length - 1; i >= 0; i--) {
      const tr = eventRow(evs[i]);
      evOf.set(tr, evs[i]);
      frag.append(tr);
    }
    if (evs.length >= MAX_EVENTS) body.replaceChildren(frag);
    else {
      body.prepend(frag);
      for (let n = body.children.length; n > MAX_EVENTS; n--) body.lastChild.remove();
    }
    drawn += evs.length;
    body.dataset.drawn = String(drawn);
  };
  const add = ev => {
    if (ev.kind === 'hello' || ev.kind === 'ping' || ev.kind === 'missed' || ev.kind === 'end') {
      state.textContent = ev.kind === 'missed' ? `${ev.missed} events missed (the GUI read too slowly)` : `stream: ${ev.kind}`;
      if (ev.kind === 'missed') { tally.missed = (tally.missed || 0) + ev.missed; showCounts(); }
      return;
    }
    tally[ev.kind] = (tally[ev.kind] || 0) + 1;
    pending.push(ev);
    // Only the newest MAX_EVENTS can be shown, so no more than twice
    // that wait, even while the tab is hidden and frames do not run.
    if (pending.length > 2 * MAX_EVENTS) pending = pending.slice(-MAX_EVENTS);
    schedule();
  };
  const show = tr => {
    const ev = tr && evOf.get(tr);
    if (!ev) return;
    detail.textContent = '';
    detail.append(el('h2', {}, `Event ${ev.seq}: ${ev.kind}`), render(ev));
  };
  body.addEventListener('click', e => show(e.target.closest('tr')));
  body.addEventListener('keydown', e => { if (e.key === 'Enter' && e.target.matches('tr')) show(e.target); });
  const lineIn = text => {
    if (!text.trim()) return;
    let ev;
    // An amount above 2^53 stays exact (GUI-GREEN-055).
    try { ev = parseJSON(text); } catch (_) { errAppend(text + '\n'); return; }
    if (!paused) { add(ev); return; }
    held.push(ev);
    if (held.length > MAX_EVENTS) { held.shift(); heldDropped++; pauseBtn.textContent = `Resume (${heldDropped} dropped)`; }
  };
  const setRunning = on => {
    startBtn.disabled = on;
    stopBtn.disabled = pauseBtn.disabled = !on;
    const tab = document.querySelector('nav a[data-id=watch]');
    if (tab) { tab.classList.toggle('busy', on); tab.title = on ? 'A watch is running' : ''; }
  };
  f.addEventListener('submit', async e => {
    e.preventDefault();
    const a = args();
    line.set(a);
    errOut.hidden = true;
    errOut.textContent = '';
    try { job = await api.start(a); } catch (err) { state.textContent = err.message; return; }
    setRunning(true);
    state.textContent = `watching: ${job.command}`;
    next = 0;
    buf = '';
    follow();
  });
  // follow follows the job's output from next on.
  const follow = () => {
    const id = job.id;
    unfollow = api.follow(id, {
      chunk: c => {
        next = c.next ?? c.seq + 1; // a chunk may join several writes
        if (c.stream === 'err') { errAppend(c.data); return; }
        buf += c.data;
        const lines = buf.split('\n');
        buf = lines.pop();
        lines.forEach(lineIn);
        if (buf.length > MAX_LINE) { errAppend(`[dropped a line longer than ${MAX_LINE} bytes]\n`); buf = ''; }
      },
      // The server keeps a bounded amount of a job's output; what it
      // dropped while the view was away is gone, and so is any partial line.
      dropped: d => {
        next = d.next;
        buf = '';
        state.textContent = 'some events were dropped while the view was away (poon-gui keeps the newest 4 MiB of output)';
        tally['dropped while away'] = (tally['dropped while away'] || 0) + 1;
        showCounts();
      },
      exit: x => { unfollow = null; setRunning(false); state.textContent = `stopped (exit ${x.code})`; job = null; },
    }, next);
  };
  panelHooks = {
    detach: () => { if (unfollow) { unfollow(); unfollow = null; } },
    attach: () => { if (job && !unfollow) follow(); },
  };
  pauseBtn.onclick = () => {
    paused = !paused;
    pauseBtn.textContent = paused ? `Resume` : 'Pause';
    showAll();
    if (!paused) {
      if (heldDropped) { state.textContent = `${heldDropped} events dropped while paused (only the newest ${MAX_EVENTS} are held)`; tally['dropped while paused'] = (tally['dropped while paused'] || 0) + heldDropped; showCounts(); }
      held.forEach(add);
      held = [];
      heldDropped = 0;
      // What was held shows at once, not on the next frame.
      if (frame || timer) { cancelAnimationFrame(frame); clearTimeout(timer); timer = 0; flush(); }
    }
  };
  stopBtn.onclick = () => { if (job) api.cancel(job.id).catch(() => {}); };
  clearBtn.onclick = () => { pending = []; body.textContent = ''; detail.textContent = ''; for (const k in tally) delete tally[k]; showCounts(); };

  const sec = el('section', { class: 'panel' },
    el('div', { class: 'panel-head' }, el('h2', {}, 'Live events')),
    el('p', { class: 'hint' }, 'Follows the node with these filters and shows each event as it arrives, newest first. Empty fields match everything; within a field, any listed value matches. Click an event for all of it.'),
    f, line, state, counts, errOut, rowsNote, el('div', { class: 'table-wrap events-wrap' }, table), detail);
  return sec;
}

export const watchView = {
  id: 'watch',
  title: 'Watch',
  mount(root, ctx) {
    if (!watchPanel) watchPanel = buildWatch(ctx);
    else panelHooks.attach();
    // Leaving the view detaches the panel and closes its stream; the
    // watch keeps running on the server.
    return mountAll(root, 'Watch', 'What the node does, live: transactions arriving, entries and layers kept, the selected history moving. The watch keeps running when you switch views; Stop ends it.', [{ el: watchPanel, stop: () => { panelHooks.detach(); watchPanel.remove(); } }]);
  },
};
