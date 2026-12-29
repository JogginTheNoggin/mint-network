// The Pools and payments view. Each view is one file here, listed in index.js (GUI-GREEN-044).
import * as where from '../where.js';
import { el, flag, form, mountAll, panel } from '../views.js';
import { settlementView } from './credits.js';
import { parseJSON } from '../render.js';

// grindFields are the flags work shares with poon grind (build takes
// device and threads, for its layer): which
// device grinds, with how many threads, and for how long instead of a
// number of tries (GUI-GREEN-041). Device suggests what poon grind devices
// listed, once the Work view has run it.
const grindFields = () => [
  { name: 'device', label: 'Device', placeholder: 'auto, cpu, gpu:0 (default: node.json, else auto)', list: 'grind-devices' },
  { name: 'threads', label: 'Threads', type: 'number', placeholder: 'default: every core but one' },
  { name: 'for', label: 'For', placeholder: 'grind this long, up to 4m (30s), instead of tries' },
];
const grindFlags = v => [...flag('device', v.device), ...flag('threads', v.threads), ...flag('for', v.for)];

export const poolsView = {
  id: 'pools',
  title: 'Pools and payments',
  mount(root, ctx) {
    const serial = { name: 'serial', label: 'Credit serial', type: 'number', required: true };
    const series = { name: 'series', label: 'Series', placeholder: 'only if the node follows more than one: testnet, default, or the start of its id' };
    // A layer at a level on the credit path (S8-15, G9-11, S9-27): on a
    // pool entry, a credit entry or a transaction, named by its hash, or on
    // the tip at that level when Target is left empty. With no level, poon
    // adds it on the pool's selected pool entry (D507). Level
    // batch (D527, GC-08, D535) takes a batch version id and no pool or
    // serial; poon refuses any other shape and says why.
    const layerForm = form(ctx, { title: 'Add a layer', about: 'Adds the strongest layer found: on a pool entry, credit entry or transaction you name, or on the pool\'s selected tip.',
        // At level batch Pool and serial are hidden (and so not sent), and
        // Target is a batch version id (Red R19 B note 1, GC-17, D550).
        fields: [{ name: 'pool', label: 'Pool', type: 'number', only: { field: 'level', not: ['batch'] } }, { ...serial, required: false, placeholder: 'or a credit serial', only: { field: 'level', not: ['batch'] } },
          { name: 'level', label: 'Level', type: 'select', flag: 'level', options: [{ value: '', label: 'none: the pool\'s selected pool entry' }, 'pool-entry', 'credit-entry', 'transaction', 'batch'], help: 'What the layer is on (-level). A batch layer names a batch version id as Target (Batches of a series, with Versions) and no pool or serial.' },
          { name: 'target', label: 'Target', placeholder: 'default: the tip at that level (a credit entry tip needs a serial); or a hash, or a tid', only: { field: 'level', not: ['', 'batch'] }, help: '-target' },
          { name: 'batchTarget', label: 'Batch version id', required: true, placeholder: 'the whole id: click it in Batches of a series, with Versions, to copy it', only: { field: 'level', values: ['batch'] }, help: '-target: a batch has no tip, so the id is needed' }, { name: 'tries', label: 'Tries', type: 'number', placeholder: 'default 65536, or more for a series with a high layer floor; with For: as many as fit' }, series, ...grindFields(), { name: 'start', label: 'First nonce', type: 'number', placeholder: 'default: a random start, so another run adds a new layer' }],
        args: v => ['work', ...where.flags(), ...flag('pool', v.pool), ...flag('serial', v.serial), ...flag('level', v.level), ...flag('target', v.target || v.batchTarget), ...flag('tries', v.tries), ...flag('series', v.series), ...grindFlags(v), ...flag('start', v.start)], submit: 'Work' });
    // poon build (S9-27, D507): on the credit path, the next credit entry of
    // each credit with pending transactions and then the pool's next pool
    // entry, printed as credits and pool_entry.
    const buildForm = form(ctx, { title: 'Build an entry', about: 'Builds the next credit entry of each credit in the pool with pending transactions, then the pool\'s next pool entry.',
        fields: [{ name: 'pool', label: 'Pool', type: 'number' }, { ...serial, required: false, placeholder: 'or a credit serial, for its pool' }, { name: 'work', label: 'Layer tries', placeholder: 'optional: auto, or a number of tries' }, series, ...grindFields().filter(f => f.name !== 'for').map(f => ({ ...f, help: `-${f.name}: with Layer tries, for the layer` })), { name: 'maxTries', label: 'Most entry tries', type: 'number', placeholder: 'when the series sets a minimum entry strength' }],
        args: v => ['build', ...where.flags(), ...flag('pool', v.pool), ...flag('serial', v.serial), ...flag('work', v.work), ...flag('series', v.series), ...flag('device', v.device), ...flag('threads', v.threads), ...flag('max-tries', v.maxTries)], submit: 'Build',
        // The pool entry built with no layer yet leads to Add a layer, as
        // Build a pool entry does.
        onResult: (r, area, v) => {
          const o = builtReply(r);
          if (!o || !o.pool_entry || typeof o.pool_entry !== 'object') return;
          offerLayer({ kind: 'pool-entry', ...o.pool_entry }, area, v);
        } });
    // poon build credit and build pool (S8-15, G9-11): the credit path's
    // credit entry and pool entry. A built item with no layer yet fills Add
    // a layer with its level, hash and pool, as poon printed them.
    const toLayer = (o, v) => {
      const btn = el('button', { type: 'button', class: 'small' }, 'Add a layer to it');
      btn.onclick = () => {
        const f = layerForm;
        f.inputs.pool.value = String(o.pool ?? ''); f.inputs.serial.value = ''; f.inputs.level.value = o.kind; f.inputs.target.value = String(o.hash);
        // The series the build ran with, so the layer goes on the same
        // series (Red R13 B note 2).
        f.inputs.series.value = (v && v.series) || '';
        f.form.dispatchEvent(new Event('input'));
        f.el.scrollIntoView({ block: 'start' });
        f.form.querySelector('button[type=submit]').focus();
      };
      return btn;
    };
    // builtReply reads a build's reply with parseJSON, so a pool or serial
    // above 2^53 stays exact (as BigInt) and String prints it as poon did
    // (GUI-045, as GUI-043). The parsed object is passed on, never
    // stringified again: JSON.stringify throws on a BigInt.
    const builtReply = r => {
      if (r.code !== 0) return null;
      try { return parseJSON(r.out); } catch (_) { return null; /* not JSON */ }
    };
    const offerLayer = (o, area, v) => {
      if (!o || typeof o.hash !== 'string' || !['credit-entry', 'pool-entry'].includes(o.kind) || o.layer) return;
      area.prepend(el('p', { class: 'next-step build-next', role: 'status' }, `The ${o.kind === 'credit-entry' ? 'credit entry' : 'pool entry'} is built: a layer on it adds weight. `, toLayer(o, v)));
    };
    const builtNext = (r, area, v) => offerLayer(builtReply(r), area, v);
    const builtFields = [series, { name: 'work', label: 'Layer tries', placeholder: 'optional: auto, or a number; a layer at the built item\'s level' }, { name: 'maxTries', label: 'Most entry tries', type: 'number', placeholder: 'when the series sets a minimum entry strength' }];
    const builtFlags = v => [...flag('series', v.series), ...flag('work', v.work), ...flag('max-tries', v.maxTries)];
    const buildCredit = form(ctx, { title: 'Build a credit entry', about: 'Builds a credit\'s next credit entry from its pending transactions.',
      fields: [serial, ...builtFields],
      args: v => ['build', 'credit', ...where.flags(), ...flag('serial', v.serial), ...builtFlags(v)], submit: 'Build', onResult: builtNext });
    const buildPool = form(ctx, { title: 'Build a pool entry', about: 'Builds a pool\'s next pool entry from the credit entries waiting for one.',
      fields: [{ name: 'pool', label: 'Pool', type: 'number' }, { ...serial, required: false, placeholder: 'or a credit serial, for its pool' }, ...builtFields],
      args: v => ['build', 'pool', ...where.flags(), ...flag('pool', v.pool), ...flag('serial', v.serial), ...builtFlags(v)], submit: 'Build', onResult: builtNext });
    return mountAll(root, 'Pools and payments', 'Look up credits and transactions, and build entries and layers.', [
      // The pools (poon pools, G9-14,
      // D506): each pool's selected pool entry tip, height and weight and
      // its pending count, a page of poon's 64. It runs when Show is pressed
      // (GUI-GREEN-057), as the Node view's Each pool does (GUI-GREEN-056).
      panel(ctx, { title: 'Followed pools', about: 'Each pool of the series: the tip of its selected history of pool entries, its height and weight, and how many transactions wait in its credits. It runs when you press Show.', args: () => ['pools', ...where.flags()], start: false }),
      // A credit's holdings and where a payment stands, read on the credit
      // path (poon unspent and poon tx, G9-14, D506).
      form(ctx, { title: 'Holdings of a credit', about: 'Unspent portions of a credit: who holds what, on the credit\'s chain.', fields: [serial, series],
        args: v => ['unspent', ...where.flags(), ...flag('serial', v.serial), ...flag('series', v.series)], submit: 'Look up' }),
      form(ctx, { title: 'Where a payment stands', about: 'A transaction on its credit\'s chain: what it spends and pays, the highest level holding it, the weight at each level and the bar a rival must beat, and its bytes when the node holds it.',
        fields: [{ name: 'tid', label: 'Transaction id', placeholder: 'hex', required: true }, { ...serial, required: false, placeholder: 'optional: the node finds the credit that holds it', help: 'The credit the transaction moves (-serial).' }, series],
        args: v => ['tx', ...where.flags(), ...flag('serial', v.serial), ...flag('series', v.series), ...(v.tid ? [v.tid] : [])], submit: 'Look up',
        onResult: (r, area) => {
          if (r.code !== 0) return;
          let o;
          try { o = parseJSON(r.out); } catch (_) { return; }
          const card = o && typeof o === 'object' && settlementView(o);
          if (!card) return;
          area.querySelector('.result')?.before(o.held === false ? el('p', { class: 'next-step bad tx-not-held' }, 'The node holds neither this transaction nor an entry with it in this credit.') : card);
        } }),
      buildCredit,
      buildPool,
      buildForm,
      // A rival claim on the credit path (S9-28, D522; GC-07, D555): a
      // credit entry holding the credit's claim on its root, and a pool
      // entry naming it on the previous pool entry chosen, so it can be
      // ground to compete with the pool entry holding the claim now. The
      // reply is a pending build (credits, pool_entry): the pool entry's
      // hash leads to Add a layer, as Build an entry does. The seed is
      // typed into poon's masked prompt (-seed-file -), never on the line.
      form(ctx, { title: 'Build a rival claim', about: 'Builds a credit entry holding a claim of the credit, and a pool entry naming it on the previous pool entry you choose (such as the one before the pool entry holding the claim now), and offers Add a layer on that pool entry. poon asks for the claiming key\'s seed in a masked field.',
        fields: [{ ...serial }, { name: 'parent', label: 'Previous pool entry', required: true, placeholder: 'before-claim, root, or a pool entry hash' }, series, { name: 'work', label: 'Layer tries', placeholder: 'optional: auto, or a number; then add the strongest layer found' }, { name: 'alg', label: 'Key algorithm', placeholder: "default: the series' option 0", list: 'crypto-algs', help: 'The claiming key\'s algorithm (-alg).' }, { name: 'maxTries', label: 'Most entry tries', type: 'number', placeholder: 'when the series sets a minimum entry strength' }],
        args: v => ['claim', ...where.flags(), '-seed-file', '-', ...flag('serial', v.serial), ...flag('parent', v.parent), ...flag('series', v.series), ...flag('work', v.work), ...flag('max-tries', v.maxTries), ...flag('alg', v.alg)], submit: 'Build claim',
        onResult: (r, area, v) => {
          const o = builtReply(r);
          if (!o || !o.pool_entry || typeof o.pool_entry !== 'object') return;
          offerLayer({ kind: 'pool-entry', ...o.pool_entry }, area, v);
        } }),
      layerForm,
    ]);
  },
};
