// The Credits view (G9-05, G9-06, G9-07): one credit on the credit path, its head and
// its proofs, all from poon proof (D375, D377). A credit proof is the
// credit's chain, the head proof that places its head in a pool entry,
// and the pool entries above that; a head proof binds the head to one
// pool entry only. poon makes and checks them; the GUI shows what poon's
// check printed, in words, with the output as printed one click away,
// and works out nothing itself.
import * as api from '../api.js';
import * as where from '../where.js';
import { el, flag, form, mountAll, pickFile, rawFold, rowsTable, runJob } from '../views.js';
import { parseJSON } from '../render.js';
import { saveAs } from './policies.js';

const short = h => el('code', { class: 'hex', title: String(h ?? '') }, h ? `${String(h).slice(0, 16)}…` : '');
const yes = b => (b ? 'yes' : 'no');

// checkCard lays out what poon proof check printed for a credit proof or
// a head proof: whether it checks, the credit and its head, the pool
// entry it is placed in, and for a credit proof the credit entries
// replayed, the holdings they leave, and the anchor and work above it.
// What poon says it did not check, and its note, are shown as printed:
// they are what the person must still learn from elsewhere.
export function checkCard(c) {
  const rows = [];
  const row = (k, v) => rows.push(el('dt', {}, k), el('dd', {}, v));
  row('Proof checks', c.ok ? 'yes' : 'no');
  if (c.credit_id) row('Credit', String(c.credit_id));
  if (c.head !== undefined) row('Head (newest credit entry)', short(c.head));
  if (c.pool_entry !== undefined) row('Pool entry it is placed in', short(c.pool_entry));
  if (c.head_root !== undefined) row('Head root of that pool entry', short(c.head_root));
  if (c.credit_entries !== undefined) row('Credit entries in the chain', String(c.credit_entries));
  if (c.anchor !== undefined) row('Anchor (oldest pool entry carried)', el('span', {}, short(c.anchor), c.anchor_trusted ? ' (the anchor you gave)' : ' (not one you gave)'));
  if (c.reaches_pool_root !== undefined) row('Pool chain reaches the pool root', yes(c.reaches_pool_root));
  if (c.pool_entries_above_anchor !== undefined) row('Pool entries above the anchor', String(c.pool_entries_above_anchor));
  if (c.work_above_anchor !== undefined) row('Work above the anchor', String(c.work_above_anchor));
  const parts = [el('dl', { class: 'kv proof-check' }, ...rows)];
  if (Array.isArray(c.holdings)) {
    parts.push(el('h3', {}, 'Holdings the chain leaves'));
    parts.push(c.holdings.length
      ? rowsTable(c.holdings, h => [short(h.tid), String(h.index ?? ''), short(h.address), String(h.amount ?? '')], { headers: ['transaction', 'output', 'address', 'amount'], cls: 'proof-holdings', more: 'proof-holdings-more', noun: 'holdings' })
      : el('p', { class: 'hint empty' }, 'None: the credit holds nothing yet.'));
  }
  if (Array.isArray(c.not_checked) && c.not_checked.length) {
    parts.push(el('h3', {}, 'Not checked by this proof'), el('ul', { class: 'proof-not-checked' }, ...c.not_checked.map(t => el('li', {}, String(t)))));
  }
  if (c.note) parts.push(el('p', { class: 'next-step proof-note' }, String(c.note)));
  return el('div', { class: `proof-card ${c.ok ? 'ok' : 'bad'}` }, ...parts);
}

// drawCheck replaces the printed result in area with checkCard, keeping
// the output as printed folded under it. check picks the check out of
// what poon printed (proof credit -out prints {wrote, check}).
function drawCheck(r, area, check = o => o) {
  if (r.code !== 0) return;
  let o;
  try { o = parseJSON(r.out); } catch (_) { return; }
  const c = o && check(o);
  const raw = area.querySelector('.result');
  if (!c || typeof c.ok !== 'boolean' || !raw) return;
  raw.replaceWith(checkCard(c));
  area.append(rawFold(raw));
}

// foldInPlace folds a printed result under "Output as printed" where it
// stands (rawFold moves it into the fold, so the fold takes its place).
function foldInPlace(raw) {
  const at = el('span');
  raw.before(at);
  at.replaceWith(rawFold(raw));
}

// checkPrinted has poon check a proof it just printed, sent on its input
// (proof check -), so what is offered to save is what poon says checks. It
// checks against the node policy the proof was made on, Settings' -root and
// -policy, which says the series' batches (GUI-042).
function checkPrinted(text, area) {
  const checked = el('div', { class: 'area proof-checked' });
  area.append(checked);
  return runJob(['proof', 'check', '-', ...where.flags()], checked, { onStart: j => api.inputFile(j.id, new Blob([text])).catch(() => {}) })
    .then(r => drawCheck(r, checked));
}

// drawRead puts what build makes of poon's printed JSON in place of the
// printed result, keeping the output as printed folded under it, as
// drawCheck does for a proof's check. build returns null to leave the
// printed result as it is.
function drawRead(r, area, build) {
  if (r.code !== 0) return;
  let o;
  try { o = parseJSON(r.out); } catch (_) { return; }
  const raw = area.querySelector('.result');
  const made = o && typeof o === 'object' && build(o);
  if (!made || !raw) return;
  raw.before(made);
  foldInPlace(raw);
}

// kvList lays out [label, value] pairs, leaving out a value poon left out.
function kvList(cls, pairs) {
  const rows = [];
  for (const [k, v] of pairs) if (v !== undefined && v !== null && v !== '') rows.push(el('dt', {}, k), el('dd', {}, typeof v === 'object' && v.nodeType ? v : String(v)));
  return el('dl', { class: `kv ${cls}` }, ...rows);
}

// nextButton offers the next page of a read, by the field poon's reply
// says to send (after, from), filled in and run as if typed.
function nextButton(f, label, vals) {
  const b = el('button', { type: 'button', class: 'small read-next' }, label);
  b.onclick = () => f.run(vals);
  return el('p', { class: 'hint' }, 'poon says there is more. ', b);
}

// poolHistoryView lays out poon history (D384, G9-06): the
// pool, its tip and weight, then its selected pool entries, oldest first,
// each with its head root and the credit entries it names, and the credit
// heads and rival pool entries when asked for. Every value is printed.
export function poolHistoryView(o, next) {
  if (!Array.isArray(o.entries)) return null;
  const parts = [kvList('pool-history', [['Pool', o.pool], ['Pool id', short(o.pool_id)], ['Pool root', short(o.pool_root)], ['Selected tip', short(o.tip)], ['Height', o.height], ['Weight', o.weight]])];
  parts.push(o.entries.length
    ? rowsTable(o.entries, e => [short(e.hash), short(e.previous), short(e.head_root),
      (e.credit_entries || []).map(c => `credit ${c.credit_serial_id} (${c.transactions} ${c.transactions === 1 ? 'transaction' : 'transactions'})`).join(', ') || 'none',
      String(e.own ?? ''), String(e.layers ?? ''), String(e.weight ?? ''), Array.isArray(e.rivals) ? String(e.rivals.length) : ''],
    { headers: ['pool entry', 'previous', 'head root', 'credit entries', 'own weight', 'layers', 'weight', 'rivals'], cls: 'pool-history-entries', more: 'pool-history-more', noun: 'pool entries' })
    : el('p', { class: 'hint empty' }, 'No pool entries after that one: the pool\'s history is only its root so far.'));
  if (o.more && o.entries.length && next) parts.push(next(o.entries[o.entries.length - 1].hash));
  if (Array.isArray(o.heads)) {
    parts.push(el('h3', {}, 'Credit heads at the tip'));
    parts.push(rowsTable(o.heads, h => [String(h.credit_serial_id), short(h.head), h.root ? 'yes: no credit entry yet' : 'no'], { headers: ['credit', 'head', 'still its root'], cls: 'pool-history-heads', more: 'pool-history-heads-more', noun: 'heads' }));
  }
  return el('div', { class: 'read-card pool-history-view' }, ...parts);
}

// creditChainView lays out poon credit chain (G9-07): the credit, its
// root and head, and which of its credit entries the page holds. The
// entries themselves are raw bytes, in the output as printed.
export function creditChainView(o, next) {
  if (!Array.isArray(o.entries)) return null;
  const n = o.entries.length;
  const parts = [kvList('credit-chain', [['Credit', o.credit_id], ['Credit root', short(o.credit_root)], ['Head (newest credit entry)', short(o.head)], ['Credit entries in the chain', o.length],
    ['This page', n ? `credit entries ${Number(o.from) + 1} to ${Number(o.from) + n} (raw, under Output as printed)` : 'none']])];
  if (o.more && next) parts.push(next(Number(o.from) + n));
  return el('div', { class: 'read-card credit-chain-view' }, ...parts);
}

// levelLayersView lays out poon layers -level (D385, G9-07): the target,
// whether the node holds it, the weight and count of the layers counted
// on it, and their nonces, strongest first.
export function levelLayersView(o, next) {
  if (!Array.isArray(o.nonces)) return null;
  const parts = [kvList('level-layers', [['Level', o.level], ['Target', short(o.target)], ['Pool', o.pool], ['The node holds it', yes(o.held)], ['Weight of its layers', o.weight], ['Layers counted', o.count]])];
  parts.push(o.nonces.length
    ? rowsTable(o.nonces.map((x, i) => [Number(o.from) + i + 1, x]), ([i, x]) => [String(i), String(x)], { headers: ['#', 'nonce'], cls: 'level-layers-nonces', more: 'level-layers-more', noun: 'layers' })
    : el('p', { class: 'hint empty' }, 'No layers counted on it yet.'));
  if (o.more && next) parts.push(next(Number(o.from) + o.nonces.length));
  return el('div', { class: 'read-card level-layers-view' }, ...parts);
}

// settlementView lays out poon settlement (PP 7, S8-06, G9-07): the level
// the payment rests on, the item at each level, the weights and the bar,
// the batch version, a settled answer when one was asked for, and the
// margin against a known rival. poon works out every value.
export function settlementView(o) {
  if (typeof o.level !== 'string' || !o.tid) return null;
  const parts = [kvList('settlement', [
    ['Payment', short(o.tid)], ['Credit', o.credit_id], ['Highest level it rests on', o.level],
    ['Settled', o.settled === undefined ? undefined : `${yes(o.settled)} (at the ${o.at} level, against ${o.threshold})`],
    ['Pending in its credit', yes(o.tx_pending)], ['Weight of layers on the payment', o.tx_layers],
    ['Pending credit entry holding it', o.pending_entry ? short(o.pending_entry) : undefined], ['Its own weight', o.pending_own],
    ['In a selected pool entry', yes(o.selected)], ['Pool entry', o.pool_entry ? short(o.pool_entry) : undefined], ['Credit entry', o.credit_entry ? short(o.credit_entry) : undefined],
    ['Own weight', o.own], ['Weight from there on', o.from], ['Bar (the safe bound)', o.bar],
    ['Batch version', o.batch ? short(o.batch) : undefined], ['Weight from the batch version on', o.batch_from], ['Batch version selected', o.batch_selected === undefined ? undefined : yes(o.batch_selected)]])];
  const m = o.margin;
  if (m && typeof m === 'object') {
    parts.push(el('h3', {}, 'Against a known rival'), kvList('settlement-margin', [['Rival tip', short(m.rival_tip)], ['Last shared pool entry', short(m.fork)], ['Conflicting spend', short(m.spend)],
      ['Payment\'s weight after the fork', m.payment], ['Rival\'s weight after the fork', m.rival_weight], [m.behind ? 'Behind by' : 'Ahead by', m.margin], ['Rival histories with a conflicting spend', m.rivals]]));
  } else if (o.selected) {
    parts.push(el('p', { class: 'hint settlement-no-rival' }, 'The node holds no rival history that spends the same coins. That says only that it knows of none, not that the payment is safe: the bar is the safe bound.'));
  }
  return el('div', { class: 'read-card settlement-view' }, ...parts);
}

const seriesField = { name: 'series', label: 'Series', placeholder: 'default: the only followed series; its id', help: 'The series the credit is in (-series).' };
const serialField = { name: 'serial', label: 'Credit serial', type: 'number', placeholder: 'the credit\'s number in the series', required: true };

export const creditsView = {
  id: 'credits',
  title: 'Credits',
  mount(root, ctx) {
    // A credit proof: Make prints it (or writes it to a file and prints
    // the check); a printed proof is offered as a file and checked by poon
    // straight away.
    const credit = form(ctx, { title: 'A credit and its proof', about: 'Shows one credit as the running node holds it: its chain of credit entries, its head and the pool entry that places the head, and what the chain leaves to each address. poon makes the credit proof that carries all of it, so anyone can check the credit without a node; save it to hand on with a payment, or keep it beside a wallet.',
      fields: [serialField, seriesField,
        { name: 'back', label: 'Pool entries to carry', placeholder: 'default: the node\'s credit.proof_window; all reaches the pool root', help: 'How many pool entries below the selected tip the proof carries (-back).' },
        { name: 'since', label: 'Only the chain after', placeholder: 'optional: a credit entry hash on a proof the receiver kept', help: 'A shorter proof for someone who kept an earlier full proof of this credit (-since).' },
        { name: 'tid', label: 'Must hold transaction', placeholder: 'optional: a transaction id, such as the payment the proof is for', help: 'poon refuses the proof unless the credit chain holds it (-tid).' },
        { name: 'out', label: 'Write the proof to', placeholder: 'optional: a file path on this machine; the check is shown', help: 'Without a path the proof is shown with Save as file (-out).' }],
      args: v => ['proof', 'credit', ...flag('serial', v.serial), ...flag('series', v.series), ...flag('back', v.back), ...flag('since', v.since), ...flag('tid', v.tid), ...flag('out', v.out), ...where.flags()], submit: 'Show credit',
      onResult: (r, area, v) => {
        if (r.code !== 0) return;
        let o;
        try { o = parseJSON(r.out); } catch (_) { return; }
        if (o && o.check) { drawCheck(r, area, x => x.check); return; }
        if (!o || o.kind !== 'poon-credit-proof') return;
        // The proof itself is long and raw: it is folded, with Save as
        // file, and poon's check of it is shown in words below.
        const raw = area.querySelector('.result');
        if (raw) foldInPlace(raw);
        area.append(saveAs(r.out, `credit-${v.serial}-proof.json`));
        return checkPrinted(r.out, area);
      } });
    // A head proof binds a credit's head to one pool entry: smaller than
    // a credit proof, and it proves nothing about that pool entry's place.
    const head = form(ctx, { title: 'A credit\'s head proof', about: 'Proves which credit entry is a credit\'s head as of one pool entry, through that pool entry\'s head root. It says nothing of whether that pool entry is selected: poon\'s check says what is left to learn.',
      fields: [serialField, seriesField, { name: 'at', label: 'As of pool entry', placeholder: 'default: the pool\'s selected tip', help: 'The pool entry to prove the head as of (-at).' }],
      args: v => ['proof', 'head', ...flag('serial', v.serial), ...flag('series', v.series), ...flag('at', v.at), ...where.flags()], submit: 'Make head proof',
      onResult: (r, area, v) => {
        if (r.code !== 0 || !r.out.trim().startsWith('{')) return;
        const raw = area.querySelector('.result');
        if (raw) foldInPlace(raw);
        area.append(saveAs(r.out, `credit-${v.serial}-head-proof.json`));
        return checkPrinted(r.out, area);
      } });
    // Check a proof made anywhere: by path, or picked in the browser and
    // sent to poon as its input (-), as the imports take their files.
    let picker = null;
    const check = form(ctx, { title: 'Check a proof', about: 'Checks a credit proof or a head proof with no node: that the head is in the pool entry, the chain replays to it, and the pool entries link. A changed proof fails. An anchor you trust, or a proof of the same credit you checked before, makes the check stronger.',
      fields: [{ name: 'file', label: 'Proof file', placeholder: 'a path on this machine, or pick one below', required: true },
        { name: 'anchor', label: 'Pool entry you trust', placeholder: 'optional: the proof\'s pool chain must hold it', help: 'Work is then counted above it (-anchor).' },
        { name: 'tid', label: 'Must hold transaction', placeholder: 'optional: a payment to you', help: '-tid' },
        { name: 'kept', label: 'Full proof kept before', placeholder: 'optional: for a proof made with Only the chain after', help: '-kept' },
        { name: 'maxMib', label: 'Largest proof file (MiB)', type: 'number', placeholder: 'default 64; 64 to 4096', help: '-max-mib' }],
      args: v => ['proof', 'check', ...(v.file ? [v.file] : []), ...flag('anchor', v.anchor), ...flag('tid', v.tid), ...flag('kept', v.kept), ...flag('max-mib', v.maxMib), ...where.flags()], submit: 'Check',
      onStart: j => picker.feed(j),
      onResult: (r, area) => drawCheck(r, area) });
    picker = pickFile(check);
    // The credit path's reads (Source R79, D478): a pool's history of pool
    // entries, a credit's chain, the layers at a level and what protects
    // a payment. Each draws what poon printed, and a reply that says
    // there is more offers the next page.
    let pool = null, chain = null, layers = null;
    pool = form(ctx, { title: 'A pool\'s history', about: 'A pool\'s selected history of pool entries, oldest first from the pool root: each with its head root, the credit entries it names, its weight and layers. It can also list the credit heads at the tip and rival pool entries.',
      fields: [{ name: 'pool', label: 'Pool', type: 'number', required: true }, seriesField,
        { name: 'after', label: 'After pool entry', placeholder: 'optional: list the pool entries after this one', help: '-after' },
        { name: 'limit', label: 'Pool entries', type: 'number', placeholder: 'optional: at most 256', help: '-limit' },
        { name: 'rivals', label: 'Rival pool entries', type: 'number', placeholder: 'optional: up to 32 on each one\'s head', help: '-rivals' },
        { name: 'heads', label: 'Credit heads', type: 'number', placeholder: 'optional: up to 1024 of the tip\'s head table', help: '-heads' },
        { name: 'headsFrom', label: 'First head', type: 'number', placeholder: 'by the credit\'s place in the pool', help: '-heads-from', only: { field: 'heads', not: [''] } }],
      args: v => ['history', ...flag('pool', v.pool), ...flag('series', v.series), ...flag('after', v.after), ...flag('limit', v.limit), ...flag('rivals', v.rivals), ...flag('heads', v.heads), ...flag('heads-from', v.headsFrom), ...where.flags()], submit: 'Show history',
      onResult: (r, area) => drawRead(r, area, o => poolHistoryView(o, h => nextButton(pool, 'Next pool entries', { after: h }))) });
    chain = form(ctx, { title: 'A credit\'s chain', about: 'A credit\'s chain of credit entries, from its root to its head, a page at a time.',
      fields: [serialField, seriesField, { name: 'from', label: 'From credit entry', type: 'number', placeholder: 'optional: the first to list, from 0', help: '-from' }, { name: 'limit', label: 'Credit entries', type: 'number', placeholder: 'optional: at most 4096', help: '-limit' }],
      args: v => ['credit', 'chain', ...flag('serial', v.serial), ...flag('series', v.series), ...flag('from', v.from), ...flag('limit', v.limit), ...where.flags()], submit: 'Show chain',
      onResult: (r, area) => drawRead(r, area, o => creditChainView(o, n => nextButton(chain, 'Next credit entries', { from: String(n) }))) });
    layers = form(ctx, { title: 'Layers at a level', about: 'The layers the node counts on a batch version, pool entry, credit entry or transaction, and their weight.',
      fields: [{ name: 'level', label: 'Level', type: 'select', flag: 'level', required: true, options: [{ value: '', label: 'choose: what the layers are on' }, 'batch', 'pool-entry', 'credit-entry', 'transaction'], help: '-level' },
        { name: 'target', label: 'Target', required: true, placeholder: 'the batch version, pool entry, credit entry or transaction id', help: '-target' },
        { name: 'pool', label: 'Pool', type: 'number', placeholder: 'below the batch level: the pool it is in', help: '-pool' }, seriesField,
        { name: 'from', label: 'From layer', type: 'number', placeholder: 'optional: the position of the first to list', help: '-from' },
        { name: 'limit', label: 'Layers', type: 'number', placeholder: 'optional: at most 4096', help: '-limit' }],
      args: v => ['layers', ...flag('level', v.level), ...flag('target', v.target), ...flag('pool', v.pool), ...flag('series', v.series), ...flag('from', v.from), ...flag('limit', v.limit), ...where.flags()], submit: 'Show layers',
      onResult: (r, area) => drawRead(r, area, o => levelLayersView(o, n => nextButton(layers, 'Next layers', { from: String(n) }))) });
    const settle = form(ctx, { title: 'What protects a payment', about: 'Where a payment rests: the highest level holding it, the weight at each level and the bar a rival must beat, its batch version, and its margin against a rival the node knows of. With a level and threshold, poon also says whether it is settled.',
      fields: [serialField, { name: 'tid', label: 'Transaction id', required: true, placeholder: 'the payment\'s tid', help: '-tid' }, seriesField,
        { name: 'at', label: 'Settled at level', type: 'select', flag: 'at', options: [{ value: '', label: 'optional: no settled answer' }, 'transaction', 'credit-entry', 'pool-entry', 'batch'], help: '-at' },
        { name: 'threshold', label: 'Threshold', required: true, placeholder: 'the weight that level must carry', help: '-threshold', only: { field: 'at', not: [''] } }],
      args: v => ['settlement', ...flag('serial', v.serial), ...flag('tid', v.tid), ...flag('series', v.series), ...flag('at', v.at), ...flag('threshold', v.threshold), ...where.flags()], submit: 'Show',
      onResult: (r, area) => drawRead(r, area, settlementView) });
    const stop = mountAll(root, 'Credits', 'One credit, its chain, its head and the proofs anyone can check without a node; a pool\'s history of pool entries; the layers at a level; and what protects a payment.', [credit, head, check, pool, chain, layers, settle]);
    // #/credits?serial=N[&series=S], from a credit's screen in the History:
    // the forms that read one credit get it filled in. Nothing runs until
    // a button is pressed.
    const serial = ctx.params && ctx.params.get('serial');
    if (serial && /^\d+$/.test(serial)) {
      const series = (ctx.params.get('series') || '').replace(/[^0-9a-f]/gi, '');
      for (const f of [credit, head, chain, settle]) {
        f.inputs.serial.value = serial;
        if (series) f.inputs.series.value = series;
        f.form.dispatchEvent(new Event('input'));
      }
    }
    return stop;
  },
};
