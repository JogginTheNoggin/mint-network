// The Series and keys view. Each view is one file here, listed in index.js (GUI-GREEN-044).
import * as api from '../api.js';
import * as where from '../where.js';
import { el, flag, form, mountAll, panel, pickFile, rawFold, rowsTable, runJob } from '../views.js';
import { saveAs } from './policies.js';
import { parseJSON, render } from '../render.js';

// keyOptions fills the key fields' suggestions with the series' key
// options, as poon keygen -alg list prints them (D217): each by name,
// labelled with the number -alg also takes and whether it is
// quantum-safe. series is the -series the form will use ('' for poon's
// own choice). When poon cannot say (several series and none chosen, or
// no answer), the suggestions stay as they were; poon still decides.
export async function keyOptions(series = '') {
  const r = await api.run(['keygen', '-alg', 'list', ...where.flags(), ...flag('series', series)]).catch(() => null);
  if (!r || r.code !== 0) return null;
  let c;
  try { c = JSON.parse(r.out); } catch (_) { return null; }
  if (!Array.isArray(c.key_options)) return null;
  let dl = document.getElementById('crypto-algs');
  if (!dl) { dl = el('datalist', { id: 'crypto-algs' }); document.body.append(dl); }
  dl.textContent = '';
  for (const x of c.key_options) dl.append(el('option', { value: x.name, label: `${x.id}: ${x.name}${x.quantum_safe ? ' (quantum-safe)' : ''}` }));
  return c.key_options;
}

// cryptoChoices offers the hashes and key algorithms poon crypto printed as
// suggestions in the fields that name one (a datalist suggests, poon still
// decides). The lists stay in the page for the Wallet view's key field too.
function cryptoChoices(out) {
  let c;
  try { c = JSON.parse(out); } catch (_) { return; }
  // Key fields suggest the series' key options by name, labelled with the
  // id -alg also takes (D217); no algorithm numbers are shown.
  const algs = c.key_options || c.key_algs;
  for (const [id, list] of [['crypto-hashes', c.hashes], ['crypto-algs', algs]]) {
    let dl = document.getElementById(id);
    if (!dl) { dl = el('datalist', { id }); document.body.append(dl); }
    dl.textContent = '';
    for (const x of list || []) dl.append(el('option', { value: x.name, label: id === 'crypto-algs' && x.id !== undefined ? `${x.id}: ${x.name}` : x.name }));
  }
}

// A key field opened before Series and keys asks poon crypto once, the
// first time it is focused, so its suggestions are poon's own. One ask is
// in flight at a time (ORANGE-011): focus moving in and out of key fields
// before poon answers would otherwise run poon crypto for each focus, each
// a job in the Jobs list.
// A key field asks for its series' key options instead (D217): the
// form's own Series, else the Wallet's, once per node policy and series;
// when poon cannot list them, poon crypto's list is asked as before.
let askingCrypto = null, askingKeys = false, keysAskedFor = null;
const askCrypto = () => {
  askingCrypto = api.run(['crypto']).then(r => { if (r.code === 0) cryptoChoices(r.out); }).catch(() => {})
    .finally(() => { askingCrypto = null; });
};
const fieldSeries = t => {
  const own = t.closest('form') && t.closest('form').querySelector('input[name=series]');
  const wallet = document.querySelector('.wallet-pick input[name=wallet-series]');
  return (own && own.value.trim()) || (wallet && wallet.value.trim()) || '';
};
document.addEventListener('focusin', e => {
  const l = e.target.getAttribute && e.target.getAttribute('list');
  if (askingCrypto || askingKeys) return;
  if (l === 'crypto-algs') {
    const s = fieldSeries(e.target), key = JSON.stringify([where.flags(), s]);
    if (keysAskedFor === key) return;
    askingKeys = true;
    keyOptions(s).then(k => {
      keysAskedFor = key;
      if (!k && !document.getElementById(l)) askCrypto();
    }).catch(() => {}).finally(() => { askingKeys = false; });
  } else if (l === 'crypto-hashes' && !document.getElementById(l)) askCrypto();
});

export const cryptoView = {
  id: 'crypto',
  title: 'Series and keys',
  mount(root, ctx) {
    return mountAll(root, 'Series and keys', 'Offline tools: the choices a series can make, keys, and series parameters.', [
      panel(ctx, { title: 'Hashes, key algorithms and policy types', args: () => ['crypto'], onResult: r => { if (r.code === 0) cryptoChoices(r.out); } }),
      form(ctx, { title: 'Make a key', about: 'A key and its 1-of-1 address, from a random seed unless you give your own; the output includes the seed.',
        fields: [{ name: 'alg', label: 'Key algorithm', placeholder: "default: the series' option 0", list: 'crypto-algs' }, { name: 'series', label: 'Series', placeholder: 'default: the only followed series; testnet, default, or the start of its id', help: 'The series whose key options the algorithm is picked from (-series).' }, { name: 'hash', label: 'Hash', placeholder: 'sha256', list: 'crypto-hashes' }, { name: 'own', label: 'Use my own seed', type: 'check', help: 'poon asks for it in a masked field after you press Make key (-seed-file -), so it is never on the command line (D98).' },
          { name: 'out', label: 'Save the new key to a file', placeholder: 'optional: a key file for Sign with a key kept elsewhere; only the public key and addresses are shown (-out)' },
          { name: 'raw', label: 'Or a key made by another tool: give its private key, in its algorithm\'s usual form (-raw), and get only its public key and address', type: 'check', help: 'poon asks for the key in a masked field and never prints it (D193). Use it to add a cold key to a watch-only wallet.' }],
        args: v => ['keygen', ...flag('alg', v.alg), ...flag('series', v.series), ...flag('hash', v.hash), ...(v.own || v.raw ? ['-seed-file', '-'] : []), ...flag('raw', v.raw), ...flag('out', v.out)], submit: 'Make key', secretOutput: true }),
      // A series is a chain of batches (D235): with no issuer every batch
      // is implied and the supply is fixed; with an issuer it grows by the
      // issuer's releases. poon checks the definition; the GUI only passes
      // the fields on and offers what poon printed as a file.
      form(ctx, { title: 'New series parameters', about: 'Prints new series parameters, checked by poon, with Save as file. Credits come in batches of pools: a batch holds from Least to Most pools of Pool size credits each. Every field of poon series new is here; empty fields take poon\'s defaults.',
        fields: [{ name: 'alias', label: 'Alias', placeholder: 'optional: a label of at most 32 bytes; it changes the id, and proves nothing about who made it' }, { name: 'hash', label: 'Hash', placeholder: 'sha256', list: 'crypto-hashes' }, { name: 'algs', label: 'Key algorithms', placeholder: 'comma list: ' + 'see the list above' }, { name: 'types', label: 'Policy types', placeholder: 'comma list: see the list above' },
          { name: 'supply', label: 'Units in every credit', type: 'number', placeholder: 'default 100' },
          { name: 'poolSize', label: 'Pool size', type: 'number', placeholder: 'credits per pool, default 4' },
          { name: 'minPools', label: 'Least pools in a batch', type: 'number', placeholder: 'default 2' },
          { name: 'maxPools', label: 'Most pools in a batch', placeholder: 'default 2, or none' },
          { name: 'maxBatches', label: 'Most batches ever', placeholder: 'default 1, or none (needs an issuer)' },
          { name: 'maxWitness', label: 'Witness ceiling', placeholder: 'largest witness in bytes, default 131072, or none' },
          { name: 'anyCeiling', label: 'Allow no witness ceiling, or one above 4 MiB (-any-ceiling)', type: 'check' },
          // The series' strength floors (G9-10): poon checks them; the GUI
          // passes them on.
          { name: 'minEntry', label: 'Least entry strength', type: 'number', placeholder: 'an entry below this strength is invalid (default 0, no floor)', help: 'A rule of the series: every node refuses a weaker entry (-min-entry-strength).' },
          { name: 'minLayer', label: 'Least layer strength', type: 'number', placeholder: 'a layer below this strength is ignored (default: poon\'s)', help: 'A rule of the series: weaker layers add no weight (-min-layer-strength).' },
          { name: 'issuer', label: 'Issuer address', placeholder: 'hex: who signs the series and releases its batches (empty: every batch implied)' },
          { name: 'closed', label: 'Allow closed batches: a batch can name a claim address that every claim in it pays', type: 'check', only: { field: 'issuer', not: [''] } },
          { name: 'notOpen', label: 'No open batches: every batch must name a claim address', type: 'check', only: { field: 'closed', values: [true] } },
          { name: 'rotation', label: 'Allow rotation: a batch can name a new issuer, who signs the batches after it', type: 'check', only: { field: 'issuer', not: [''] } },
          // A test series (D221): its id carries a test mark, so it can never
          // be a real series; rules left empty take the quick test series'.
          { name: 'testnet', label: 'A test series, for the test network: its coins are worth nothing, and rules left empty take the quick test series\' values', type: 'check' }],
        args: v => ['series', 'new', ...flag('alias', v.alias), ...flag('hash', v.hash), ...flag('algs', v.algs), ...flag('types', v.types), ...flag('supply-per-credit', v.supply), ...flag('pool-size', v.poolSize), ...flag('min-pools', v.minPools), ...flag('max-pools', v.maxPools), ...flag('max-batches', v.maxBatches), ...flag('max-witness', v.maxWitness), ...flag('any-ceiling', v.anyCeiling), ...flag('min-entry-strength', v.minEntry), ...flag('min-layer-strength', v.minLayer), ...flag('issuer', v.issuer), ...flag('closed', v.closed), ...(v.notOpen ? ['-open=false'] : []), ...flag('rotation', v.rotation), ...flag('testnet', v.testnet)], submit: 'Make series',
        onResult: (r, area) => { if (r.code === 0 && r.out.trim().startsWith('{')) area.append(saveAs(r.out, 'series.json')); } }),
      form(ctx, { title: 'Series file info', fields: [{ name: 'file', label: 'Series file', placeholder: 'series.json' }],
        args: v => ['series', 'info', ...(v.file ? [v.file] : [])], submit: 'Show' }),
      form(ctx, { title: 'Sign a series', about: 'Signs a series file as its issuer and prints the issuer witness for node.json. poon asks for the issuer key\'s seed in a masked field.',
        fields: [{ name: 'file', label: 'Series file', placeholder: 'series.json', required: true }, { name: 'alg', label: 'Key algorithm', placeholder: "default: the series' option 0", list: 'crypto-algs', help: 'The issuer key\'s algorithm, from the list above (-alg).' }],
        args: v => ['series', 'sign', ...(v.file ? [v.file] : []), ...flag('alg', v.alg), '-seed-file', '-'], submit: 'Sign',
        onResult: (r, area) => { if (r.code === 0 && r.out.trim().startsWith('{')) area.append(saveAs(r.out, 'series-witness.json')); } }),
      batchesForm(ctx),
      releaseForm(ctx),
      checkReleaseForm(ctx),
      batchInfoForm(ctx),
      // The last two commands poon help lists that no view ran (GREEN-040).
      form(ctx, { title: 'The worked example\'s series', about: 'The series poon init -example follows, as JSON: a starting point for a series file.', fields: [],
        args: () => ['series', 'example'], submit: 'Show' }),
      simForm(ctx),
    ]);
  },
};

// FAR_BATCH is the batch from which working out a batch's id takes long
// enough to ask first. When a series' batches follow from it, poon hashes
// every batch id up to K the first time a process needs batch K, at a few
// million a second: batch 10^8 takes some 30 s, batch 5x10^10 hours. Stop
// ends it (GUI-028), but the job holds one of poon-gui's job slots while
// it runs. The GUI knows K, so it asks without a poon call.
const FAR_BATCH = 100000000n;
function farBatch(...batches) {
  let far = 0n;
  for (const p of batches) if (/^\d+$/.test(p || '')) { const k = BigInt(p); if (k > far) far = k; }
  if (far < FAR_BATCH) return null;
  return `Batch ${far} takes poon about ${far} hashes to work out, some 30 s for each 10^8, so a far batch takes hours, and it holds one of the GUI's job slots until it ends or you press Stop. Run it?`;
}

// batchesForm is Batches of a series (G9-04): poon batch list, each
// batch's credits and pools as ranges, never one by one (ORANGE-018),
// drawn as the series' batch chain. With Versions it also asks the
// running node for every version it holds of each batch: the one it
// selected and any rival versions, with their weights (S8-13, D383). The
// GUI lays out poon's answer and adds nothing up; it runs when asked, not
// on a timer.
function batchesForm(ctx) {
  return form(ctx, { title: 'Batches of a series', about: 'The batch chain of a series: each batch\'s credits, pools, units and batch id, worked out by poon from the series file and the releases given. Batches count from 0, and batch 0 comes with the series. Up to 1,000 batches at a time. Versions also asks the running node for every version it holds of each batch: the one it selected and any rival versions, with their weights (up to 100 batches).',
    fields: [{ name: 'file', label: 'Series file', placeholder: 'series.json', required: true }, { name: 'from', label: 'From batch', type: 'number', placeholder: 'default 0' }, { name: 'to', label: 'To batch', type: 'number', placeholder: 'from + 9, or the last batch' }, { name: 'releases', label: 'Releases file', placeholder: 'optional: the series\' releases, in order (a JSON list)' },
      { name: 'versions', label: 'Versions: also show the versions of each batch the running node holds, the selected one and its rivals', type: 'check' }],
    args: v => ['batch', 'list', ...(v.file ? [v.file] : []), ...flag('from', v.from), ...flag('to', v.to), ...flag('releases', v.releases), ...flag('versions', v.versions), ...(v.versions ? where.flags() : [])], submit: 'Show',
    ask: v => farBatch(v.from, v.to),
    onResult: (r, area) => {
      if (r.code !== 0) return;
      let o;
      try { o = parseJSON(r.out); } catch (_) { return; }
      const raw = area.querySelector('.result');
      if (!o || !Array.isArray(o.rows) || !raw) return;
      const parts = [batchChain(o)];
      if (Array.isArray(o.versions)) parts.push(batchVersions(o.versions));
      raw.replaceWith(...parts);
      area.append(rawFold(raw));
    } });
}

// short is a hash cut to 16 hex digits, the whole of it in the title.
const short = h => el('code', { class: 'hex', title: String(h ?? '') }, h ? `${String(h).slice(0, 16)}…` : '');

// batchChain is the batch chain poon batch list printed: one row a batch,
// its credits and pools as ranges, under the credit-series names
// (start_/end_credit_serial_id, start_/end_pool_serial_id; C-G1, D531). "Exists" is poon's: the batch is
// implied by the series, or released by a release given.
export function batchChain(o) {
  const cells = b => [String(b.batch), `${b.start_credit_serial_id} to ${b.end_credit_serial_id}`, `${b.start_pool_serial_id} to ${b.end_pool_serial_id}`, String(b.units ?? ''), short(b.batch_id), short(b.issuer), b.exists ? 'yes' : 'not yet'];
  return el('div', { class: 'batch-chain' },
    el('p', { class: 'hint' }, `Series ${String(o.series_id || '').slice(0, 12)}: ${o.batches} batches exist here (implied, or released by a release given). Each batch names the batch before it, so the rows form a chain.`),
    rowsTable(o.rows, cells, { headers: ['batch', 'credits', 'pools', 'units', 'batch id', 'issuer', 'exists'], cls: 'batches', more: 'batches-more', noun: 'batches' }));
}

// batchVersions is the versions the running node holds of each batch, as
// poon batch list -versions printed them: the selected one and its rival
// versions, with the weight the node selects on (D383). Weight and From
// are empty when a batch has one version; the GUI shows them as poon
// gives them and decides nothing.
export function batchVersions(vs) {
  if (!vs.length) return el('p', { class: 'hint empty batch-versions' }, 'The running node holds no version of these batches.');
  const rivals = new Set(vs.filter(v => !v.selected).map(v => v.batch));
  // The batch id copies whole on a click, for Add a layer at level batch
  // (Red R19 B note 2, GC-18, D551).
  const cells = v => [String(v.batch), render(v.batch_id, 0, 'batch_id'), short(v.previous), v.selected ? 'selected' : el('span', { class: 'rival' }, 'rival'), String(v.weight ?? ''), String(v.from ?? ''), String(v.batch_layers ?? 0)];
  return el('div', { class: 'batch-versions' },
    el('p', { class: 'hint' }, rivals.size
      ? `Rival versions of batch ${[...rivals].join(', ')}: the node follows the selected version and keeps the rivals.`
      : 'Each batch has one version at the running node.', ' Click a version\'s batch id to copy it whole, for Add a layer at level batch on Pools and payments.'),
    rowsTable(vs, cells, { headers: ['batch', 'version (batch id)', 'previous', 'state', 'weight', 'from', 'batch layers'], cls: 'versions', more: 'versions-more', noun: 'versions' }));
}

// releaseForm is Release a batch (D235, G9-09) in two steps, like the
// imports (GUI-023). Preview runs poon batch new for batch K and says
// which credits and pools the release brings into being. The batch is
// saved as a file, since poon batch sign reads the batch and the seed
// from different places and the seed takes the input; Sign, under the
// preview, first reads that file back (poon batch info) and holds it to
// the preview, then signs it. A release can never be taken back and
// proves every batch before it, so the seed is asked for only once the
// person has seen the range (GUI-027). Any change to the form takes Sign
// away. After signing, the release poon printed is held to the preview
// again: the same series, batch, credits and pools (GUI/Red R8 note 2)
// and the same batch id, which covers every field of the batch (GUI/Red
// R9 note 1),
// and poon checks it (poon batch check). It is for a series whose
// batches follow from it; a batch that names its own pools, claim
// address or new issuer is built in the terminal (poon batch new FILE
// -next).
const sameBatch = (a, b) => !!a && !!b && ['series', 'batch_serial_id', 'start_credit_serial_id', 'end_credit_serial_id', 'start_pool_serial_id', 'end_pool_serial_id'].every(k => a[k] === b[k]);
function releaseForm(ctx) {
  let previewed = null, dropSign = () => {};
  const f = form(ctx, { title: 'Release a batch', about: 'Signs batch K of a series whose batches follow from it, as its issuer, and prints the release to publish. Preview builds the batch and shows which credits and pools the release brings into being. Save the batch, give the path you saved it to, and Sign, under the preview, checks that file is the batch previewed and then signs it. A release is permanent: nothing can take it back, and it also proves every batch before it. poon asks for the issuer key\'s seed in a masked field. For a series whose batches name their own pools, claim address or new issuer, use poon batch new FILE -next in the terminal.',
    fields: [{ name: 'file', label: 'Series file', placeholder: 'series.json', required: true }, { name: 'batch', label: 'Batch', type: 'number', placeholder: 'from 1 on (batch 0 comes with the series)', required: true }, { name: 'alg', label: 'Key algorithm', placeholder: "default: the series' option 0", list: 'crypto-algs', help: 'The issuer key\'s algorithm, from the list above (-alg).' }],
    args: v => ['batch', 'new', ...(v.file ? [v.file] : []), ...flag('batch', v.batch)], submit: 'Preview',
    ask: v => farBatch(v.batch),
    onStart: () => dropSign(),
    onResult: (r, area) => {
      if (r.code !== 0) return;
      let made;
      try { made = parseJSON(r.out); } catch (_) { return; }
      const b = made && made.batch;
      if (!b || typeof b.series !== 'string' || typeof made.batch_id !== 'string' || !['number', 'bigint'].includes(typeof b.batch_serial_id)) return;
      const k = b.batch_serial_id;
      // The key algorithm is kept with what was previewed, so Sign signs
      // with the one shown when the preview ran.
      previewed = { file: f.inputs.file.value.trim(), batch: b, id: made.batch_id, alg: f.inputs.alg.value.trim() };
      // The units are poon's count; the GUI adds nothing up.
      const range = `credits ${b.start_credit_serial_id} to ${b.end_credit_serial_id} in pools ${b.start_pool_serial_id} to ${b.end_pool_serial_id} (${made.units} units), and with every batch before it, credits 0 to ${b.end_credit_serial_id}`;
      const what = el('p', { class: 'next-step release-range', role: 'alert' },
        `Read first: releasing batch ${k} of series ${b.series.slice(0, 12)} brings into being ${range}. It can never be taken back.`);
      const savedIn = el('input', { name: 'batchFile', placeholder: `the path you saved batch-${k}.json to`, spellcheck: 'false' });
      const saved = el('div', { class: 'fields release-batch-file' }, saveAs(r.out, `batch-${k}.json`),
        el('label', {}, el('span', {}, 'Saved batch file'), savedIn, el('small', {}, 'Save the batch above, then give its path on this machine: Sign reads it back and signs it only if it is the batch previewed.')));
      const sign = el('button', { type: 'button', class: 'danger' }, `Sign batch ${k}`);
      const out = el('div', { class: 'area' });
      const actions = el('div', { class: 'actions' }, sign);
      sign.onclick = async () => {
        const p = previewed;
        const path = savedIn.value.trim();
        if (!p) return;
        out.replaceChildren();
        if (!path) { out.append(el('p', { class: 'run-status bad missing', role: 'alert' }, 'Nothing was run: fill in Saved batch file.')); savedIn.focus(); return; }
        // - would have poon read the batch from its input, ahead of the
        // seed, in this plain field (GUI/Red R9 note 2): a path only.
        if (path === '-') { out.append(el('p', { class: 'run-status bad refused', role: 'alert' }, 'Nothing was run: give the path the batch was saved to, not -.')); savedIn.value = ''; savedIn.focus(); return; }
        sign.disabled = true;
        // The saved file is read back first, so what is signed is what
        // was previewed: a file of another batch, series or range is
        // refused before the seed is asked for.
        const info = el('div', { class: 'area release-file-check' });
        out.append(info);
        const r1 = await runJob(['batch', 'info', p.file, path], info);
        let got = null;
        try { got = r1.code === 0 ? parseJSON(r1.out) : null; } catch (_) { /* shown as printed */ }
        if (!got || got.batch_id !== p.id || !sameBatch(got.batch, p.batch) || got.signed) {
          if (r1.code === 0) info.append(el('p', { class: 'run-status bad release-differs', role: 'alert' }, got && got.signed ? 'That file is a signed release, not the batch to sign. Give the batch saved above.' : 'That file is not the batch previewed (another batch, series or range): nothing was signed. Save the batch above and give its path.'));
          sign.disabled = false;
          return;
        }
        const a = ['batch', 'sign', p.file, path, ...flag('alg', p.alg), '-seed-file', '-'];
        if (!confirm(`Release batch ${k} of series ${b.series.slice(0, 12)}: ${range}? This runs ${api.quote(a)} and cannot be taken back.`)) { sign.disabled = false; return; }
        dropSign = () => {};
        const signed = el('div', { class: 'area' });
        out.append(signed);
        const r2 = await runJob(a, signed);
        if (r2.code !== 0 || !r2.out.trim().startsWith('{')) return;
        let rel = null;
        try { rel = parseJSON(r2.out); } catch (_) { /* shown as printed */ }
        const same = rel && rel.batch_id === p.id && sameBatch(rel.batch, p.batch);
        // A release that is not the one previewed is not offered to save:
        // it says do not publish it (GUI/Red R26B).
        if (!same) { signed.append(el('p', { class: 'run-status bad release-differs', role: 'alert' }, 'This release is not the batch previewed (the series or batch file changed?): do not publish it. Preview again.')); return; }
        signed.append(el('p', { class: 'run-status ok release-made' }, `Signed: batch ${k} of series ${b.series.slice(0, 12)}, ${range}. poon checks it below.`), saveAs(r2.out, `release-${k}.json`));
        // poon checks the release just printed, read from its input (-),
        // so what is saved is what poon says it releases.
        const checked = el('div', { class: 'area release-check' });
        signed.append(checked);
        runJob(['batch', 'check', p.file, '-'], checked, { onStart: j => api.inputFile(j.id, new Blob([r2.out])).catch(() => {}) });
      };
      dropSign = () => { what.remove(); saved.remove(); actions.remove(); previewed = null; dropSign = () => {}; };
      area.append(what, saved, actions, out);
    } });
  f.form.addEventListener('input', () => dropSign());
  f.form.addEventListener('change', () => dropSign());
  return f;
}

// Check a release takes the release file by path, or picked in the
// browser and sent to poon as its input (-, D166), as Add a release and
// the imports take theirs (GUI-GREEN-052): a release made elsewhere can
// be checked before it is given to a node.
function checkReleaseForm(ctx) {
  let picker = null;
  const f = form(ctx, { title: 'Check a release', about: 'Checks a saved release file against its series and says which credits and pools it releases: for a release made elsewhere, or after Sign above.',
    fields: [{ name: 'file', label: 'Series file', placeholder: 'series.json', required: true }, { name: 'check', label: 'Release file', placeholder: 'release.json, or pick one below', required: true }, { name: 'releases', label: 'Releases file', placeholder: 'optional: the series\' earlier releases, in order (a JSON list)' }],
    args: v => ['batch', 'check', ...(v.file ? [v.file] : []), ...(v.check ? [v.check] : []), ...flag('releases', v.releases)], submit: 'Check',
    onStart: j => picker.feed(j) });
  picker = pickFile(f, { field: 'check' });
  return f;
}

// Batch or release info reads a batch poon batch new printed, or a
// release, and shows its own fields with no check (poon batch check runs
// it): which batch, credits and pools it names and whether it is signed.
function batchInfoForm(ctx) {
  let picker = null;
  const f = form(ctx, { title: 'Batch or release info', about: 'What a batch file or a release names: its batch, credits, pools, issuer and claim address, and whether it is signed. Nothing is checked here; Check a release checks a release.',
    fields: [{ name: 'file', label: 'Series file', placeholder: 'series.json', required: true }, { name: 'batch', label: 'Batch or release file', placeholder: 'batch.json or release.json, or pick one below', required: true }],
    args: v => ['batch', 'info', ...(v.file ? [v.file] : []), ...(v.batch ? [v.batch] : [])], submit: 'Show',
    onStart: j => picker.feed(j) });
  picker = pickFile(f, { field: 'batch' });
  return f;
}

// SIM_SERIES are the series the simulator runs on (D223). The real
// network's comes first, as poon sim's default (the owner's choice). It
// and the test network's have the real floors, and the simulator grinds
// real hashes, so a run on them takes about 15 s of real time per
// simulated second unless lower floors are given; the labels say so.
const SIM_SERIES = [
  { value: 'default', label: 'The real network\'s series (slow at its own floors: lower them below, or pick the worked example)' },
  { value: 'example', label: 'The worked example\'s series (fast)' },
  { value: 'testnet', label: 'The test network\'s series (slow at its own floors)' },
  { value: 'testnet-quick', label: 'The quick test series' },
  { value: 'file', label: 'A series file' },
];

// simForm is Simulate the network: poon sim with a scenario, on a series
// (D223), optionally with lower floors on a test copy, and churn's own
// settings. A verdict line over the result says in words what poon's
// agree, conserve, included, winner and heavier_side, vacuous and
// interrupted fields say. Every scenario runs on the credit path (CO-10,
// D623); attack and sizing went with the pool-wide engine (D612 G16).
function simForm(ctx) {
  const churn = { field: 'scenario', values: ['churn'] };
  return form(ctx, { title: 'Simulate the network', about: 'The deterministic network simulator, in this process: it touches no files and no node. The same seed gives the same result. Its tuning flags are in the terminal (poon sim load -h).',
    fields: [{ name: 'scenario', label: 'Scenario', type: 'select', options: ['load', 'partition', 'churn'] },
      { name: 'series', label: 'Series', type: 'select', options: SIM_SERIES },
      { name: 'seriesFile', label: 'Series file', placeholder: 'a path on this machine', required: true, only: { field: 'series', values: ['file'] } },
      { name: 'entryFloor', label: 'Lower entry floor', placeholder: 'optional: runs on a test copy of the series with this floor', only: { field: 'series', not: ['example'] } },
      { name: 'layerFloor', label: 'Lower layer floor', placeholder: 'optional: runs on a test copy of the series with this floor', only: { field: 'series', not: ['example'] } },
      { name: 'pools', label: 'Pools', type: 'number', placeholder: 'default 2', help: 'Only the series\' first pools are used; 0 uses every pool. Every node still follows the whole series.' },
      { name: 'seed', label: 'Seed', type: 'number', placeholder: 'default 1' }, { name: 'runs', label: 'Runs', type: 'number', placeholder: 'default 1, seeds from Seed up' },
      { name: 'nodes', label: 'Nodes', type: 'number', placeholder: 'default 16' }, { name: 'duration', label: 'Duration (ms)', type: 'number', placeholder: 'default 60000' },
      { name: 'churnEvery', label: 'A node goes down every (ms)', type: 'number', placeholder: 'default 3000', only: churn },
      { name: 'down', label: 'It stays down for (ms)', type: 'number', placeholder: 'default 4000', only: churn },
      { name: 'restart', label: 'Share that restart with no data', placeholder: 'default 0.5', help: 'The rest rejoin with what they held.', only: churn }],
    args: v => ['sim', v.scenario || 'load', '-series', v.series === 'file' ? (v.seriesFile || '') : (v.series || 'default'),
      ...flag('min-entry-strength', v.entryFloor), ...flag('min-layer-strength', v.layerFloor), ...flag('pools', v.pools),
      ...flag('seed', v.seed), ...flag('runs', v.runs), ...flag('nodes', v.nodes), ...flag('duration', v.duration),
      ...flag('churn-every', v.churnEvery), ...flag('down', v.down), ...flag('restart', v.restart)],
    submit: 'Simulate',
    onResult: (r, area) => {
      let out;
      try { out = JSON.parse(r.out); } catch (_) { return; }
      const lines = simVerdict(out);
      if (lines.length) area.querySelector('.result')?.prepend(el('div', { class: 'sim-verdict' }, ...lines));
    } });
}

// simVerdict turns a run's fields into sentences, one run or several; it
// reads only what poon printed.
export function simVerdict(out) {
  const runs = Array.isArray(out) ? out : (out && Array.isArray(out.runs) ? out.runs : [out]);
  const lines = [];
  for (const x of runs) {
    if (!x || typeof x !== 'object') continue;
    const who = runs.length > 1 && x.seed !== undefined ? `Seed ${x.seed}: ` : '';
    if (x.interrupted) lines.push(el('p', { class: 'next-step bad sim-interrupted' }, `${who}Stopped before the end; what ran so far is below.`));
    if (x.vacuous) lines.push(el('p', { class: 'next-step bad sim-vacuous' }, `${who}No payment was included, or the sides of the partition never differed, so this run tested nothing. Give it longer, or lower floors.`));
    if (x.agree === undefined && x.conserve === undefined) continue;
    // A run that included nothing, or was stopped, tested neither: poon's
    // agree and conserve then hold without testing anything (RED-143), so
    // they are not shown as passed. A failure still shows as one.
    const untested = x.vacuous || x.interrupted;
    const parts = untested && x.agree && x.conserve ? ['agreement and conservation were not tested']
      : [x.agree ? (untested ? 'agreement was not tested' : 'every node agreed on every pool') : 'the nodes did NOT agree',
        x.conserve ? (untested ? 'conservation was not tested' : 'no coins were made or lost') : 'coins were NOT conserved'];
    // A partition's verdict: the healed network ended on the heavier side.
    const sided = x.heavier_side !== undefined && x.winner !== undefined;
    const heavier = sided && x.winner === x.heavier_side;
    if (sided && !untested) parts.push(heavier ? 'the network ended on the heavier side' : 'the network did NOT end on the heavier side');
    if (x.included !== undefined) parts.push(`${x.included} payments included`);
    if (x.paid !== undefined) parts.push(`${x.paid} payments paid`);
    // Pools whose nodes hold different tips of exactly the same weight: a
    // tie does not make agree false (CO-12e, D625), so it is said apart.
    if (x.tied) parts.push(`${x.tied} ${x.tied === 1 ? 'pool' : 'pools'} tied (different tips of the same weight)`);
    const ok = x.agree && x.conserve && !x.vacuous && (!sided || heavier);
    lines.push(el('p', { class: `next-step ${ok ? 'ok' : 'bad'} sim-result` }, `${who}${parts.join('; ')}.`));
  }
  return lines;
}
