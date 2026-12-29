// The History view: what the node holds, to look through by clicking, with
// no command to build (the owner, R41: "i cannot see or navigate the history").
//
// It reads the credit path (G9-14, D492). It starts at the pools the node
// follows. A pool opens its selected history of pool entries a page at a
// time, oldest first from the pool root; a pool entry opens the credit
// entries it names and the layers on it; a credit opens its batch and its
// chain; a transaction opens what it spent and paid and what protects it;
// an address opens its balance and holdings, read by credit. Where it is
// shows in the address bar (#/history?pool=1&entry=HASH and so on), so Back
// works and a place can be linked to.
//
// Every screen is poon pools, poon history, poon layers -level
// pool-entry, poon pending, poon unspent, poon tx, poon credit batch, poon
// credit chain or poon address run once (api.run), laid out. Nothing
// here computes anything about the history. The command lines each screen
// ran are shown under it when Settings shows commands.
import * as api from '../api.js';
import { el, cmdLine, flag, form, needsNode, rowsTable } from '../views.js';
import { parseJSON, render } from '../render.js';
import * as where from '../where.js';
import { levelLayersView, settlementView } from './credits.js';

// PAGE is how many entries a page of a pool's history shows, unless the
// address says otherwise (?limit=, which the checks use).
const PAGE = 25;
// WALK is how many pages of a pool's history a pool entry is looked for
// in, when its link does not say which pool entry comes before it, and
// WALK_PAGE the pool entries in each (poon's most, 256).
const WALK = 64;
const WALK_PAGE = 256;
// POOLS_PAGE is how many pools one read of the Pools screen asks for
// (ORANGE-032 P1: about 500 rows a read).
const POOLS_PAGE = 500;
// POOLS_EMPTY_PAGES is how many pages without a followed pool one press
// reads before it stops and says so (GC-19, D553).
const POOLS_EMPTY_PAGES = 4;
// ADDR_LIMIT is how many credits one poon address read covers: poon's
// most (4096), so poon's own Balance is the whole address's on a series of
// up to that many credits; past that the screen says which credits poon
// counted (GUI-044, D508). The GUI adds nothing up.
const ADDR_LIMIT = 4096;
// LAYERS is how many of a pool entry's layers show at first, and LAYERS_MAX the
// most poon layers lists (D210).
const LAYERS = 256;
const LAYERS_MAX = 4096;

const short = h => (typeof h === 'string' && h.length > 16) ? `${h.slice(0, 10)}…${h.slice(-6)}` : String(h ?? '');
const str = v => (v === undefined || v === null) ? '' : String(v);
const plural = (n, one, many = one + 's') => `${n} ${Number(n) === 1 ? one : many}`;

// href is the address of a place in this view. series is kept when known:
// poon needs it only on a node that follows more than one series, and it
// is harmless on one that follows one.
function href(p) {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(p)) if (v !== undefined && v !== null && v !== '') q.set(k, String(v));
  return `#/history?${q}`;
}

// go is a link to a place in this view, showing a hash shortened (the
// whole of it in the tooltip) or a text.
function go(p, text, title) {
  return el('a', { class: 'go', href: href(p), title: title || undefined }, text);
}
const hashGo = (p, h) => go(p, el('code', {}, short(h)), h);
// creditGo links a credit's serial to its own screen (GUI-GREEN-067).
const creditGo = (n, s) => (n === undefined || n === null || n === '') ? '' : go({ serial: n, series: s }, String(n), `Credit ${n}: who holds it`);

// facts is a list of label and value pairs, the way a detail screen shows
// one thing.
function facts(rows) {
  const dl = el('dl', { class: 'kv facts' });
  for (const [k, v] of rows) {
    if (v === undefined || v === null || v === '') continue;
    dl.append(el('dt', {}, k), el('dd', {}, v instanceof Node ? v : String(v)));
  }
  return dl;
}

// clickable makes a table's rows open their first link when clicked
// anywhere, not only on the link itself.
function clickable(wrap) {
  wrap.classList.add('clickable');
  wrap.addEventListener('click', ev => {
    if (ev.target.closest('a, button, code.hex, summary, input')) return;
    const a = ev.target.closest('tr')?.querySelector('a.go');
    if (a) location.hash = a.getAttribute('href');
  });
  return wrap;
}

function section(title, ...kids) {
  return el('section', { class: 'panel history-part' }, el('div', { class: 'panel-head' }, el('h2', {}, title)), ...kids);
}

// FILTER_WHAT are what Search with filters lists on the credit path
// (G9-14, D506): poon pending, unspent and pools. Each names one pool or
// one credit, as poon takes them.
const FILTER_WHAT = [
  { value: 'pending-pool', label: 'Pending transactions in a pool' },
  { value: 'pending-credit', label: 'Pending transactions of a credit' },
  { value: 'unspent', label: 'Unspent portions of a credit' },
  { value: 'pools', label: 'Pools' },
];

// filterSearch is Search with filters: one form, folded under the browser,
// for what clicking does not reach in one go: the pending transactions of a
// pool or a credit, a credit's unspent portions, a page of the pools. The
// results are drawn as poon printed them, with ids and addresses linking
// back into the History.
function filterSearch(ctx) {
  const shown = values => ({ field: 'what', values });
  const fields = [
    { name: 'what', label: 'Show', type: 'select', options: FILTER_WHAT },
    { name: 'pool', label: 'Pool', type: 'number', required: true, only: shown(['pending-pool']), help: '-pool' },
    { name: 'serial', label: 'Credit serial', type: 'number', required: true, only: shown(['pending-credit', 'unspent']), help: '-serial' },
    { name: 'series', label: 'Series', placeholder: 'default: the only followed series; its id', help: '-series' },
    { name: 'from', label: 'From pool', type: 'number', placeholder: 'optional: the first pool to list', only: shown(['pools']), help: '-from' },
    { name: 'limit', label: 'Pools per page', type: 'number', placeholder: 'optional: up to 1024; poon\'s page is 64', only: shown(['pools']), help: '-limit' }];
  const cmd = { 'pending-pool': 'pending', 'pending-credit': 'pending', unspent: 'unspent', pools: 'pools' };
  const f = form(ctx, {
    title: 'Search with filters',
    about: 'Lists the pending transactions in a pool or of a credit, the unspent portions of a credit, or a page of the pools.',
    fields,
    args: v => {
      const what = v.what || 'pending-pool';
      return [cmd[what] || 'pending', ...where.flags(), ...flag('series', v.series),
        ...(what === 'pending-pool' ? flag('pool', v.pool) : []), ...(['pending-credit', 'unspent'].includes(what) ? flag('serial', v.serial) : []),
        ...(what === 'pools' ? [...flag('from', v.from), ...flag('limit', v.limit)] : [])];
    },
    submit: 'Search',
    // A page of the pools that says there is more offers the next one, from
    // the next poon printed.
    onResult: (r, area, v) => {
      if (r.code !== 0 || !v || v.what !== 'pools') return;
      let page;
      // parseJSON: a next pool above 2^53 stays exact (GUI-045).
      try { page = parseJSON(r.out); } catch (_) { return; }
      if (page.next === undefined || page.next === null) return;
      const b = el('button', { type: 'button', class: 'small read-next' }, `Next pools (from ${page.next})`);
      b.onclick = () => f.run({ from: String(page.next) });
      area.append(b);
    },
  });
  f.el.classList.add('history-filter');
  return f;
}

export const historyView = {
  id: 'history',
  title: 'History',
  mount(root, ctx) {
    const p = ctx.params || new URLSearchParams();
    let gone = false;
    const series = p.get('series') || '';
    const sflag = s => (s ? ['-series', s] : []);

    const search = el('input', { name: 'find', placeholder: 'A transaction id, an address or a credit number', spellcheck: 'false', 'aria-label': 'Transaction id, address or credit number' });
    search.value = p.get('find') || p.get('tid') || p.get('address') || p.get('serial') || '';
    const searchForm = el('form', { class: 'history-search', role: 'search', autocomplete: 'off' }, search,
      el('button', { type: 'submit', class: 'primary' }, 'Find'));
    searchForm.onsubmit = ev => {
      ev.preventDefault();
      const v = search.value.replace(/\s+/g, '');
      if (v) location.hash = href({ find: v, series });
    };
    const crumbs = el('nav', { class: 'crumbs', 'aria-label': 'Where you are' });
    const body = el('div', { class: 'history-body', 'aria-live': 'polite' });
    const cmds = el('div', { class: 'history-cmds' });
    root.append(el('h1', {}, 'History'),
      el('p', { class: 'hint' }, 'What this node holds. Pick a pool to see its history, then click a pool entry, a credit, a transaction or an address to go deeper. Back returns.'),
      searchForm, crumbs, body, cmds);
    const filters = filterSearch(ctx);
    root.append(filters.el);

    const setCrumbs = (...parts) => {
      crumbs.replaceChildren();
      const all = [[{ series }, 'Pools'], ...parts];
      all.forEach(([to, text], i) => {
        if (i) crumbs.append(el('span', { class: 'sep', 'aria-hidden': 'true' }, ' › '));
        crumbs.append(i === all.length - 1 || !to ? el('span', { 'aria-current': i === all.length - 1 ? 'page' : undefined }, text) : go(to, text));
      });
    };

    // read runs one poon command and shows its line under the screen. It
    // resolves to {r, v}: the finished run, and its output read as JSON
    // when it ran (v is undefined when it did not, or printed no JSON).
    const read = async args => {
      cmds.append(cmdLine(args, ctx));
      const r = await api.run(args);
      let v;
      if (r.code === 0) { try { v = parseJSON(r.out); } catch (_) { v = undefined; } }
      return { r, v };
    };
    const busy = text => body.replaceChildren(el('p', { class: 'hint loading' }, text));
    const errText = r => el('pre', { class: 'text-out err' }, (r.err || r.out || '').trim());

    // failed shows why a command printed nothing to lay out: no node
    // answering, or poon's own error text exactly as printed.
    const failed = (r, what) => {
      if (needsNode(r)) {
        body.replaceChildren(el('div', { class: 'node-banner history-no-node', role: 'status' },
          'No node is answering for this node policy, so there is nothing to show yet. ',
          el('a', { href: '#/node' }, 'Start one on the Node view'), '.'));
        return;
      }
      body.replaceChildren(el('div', { class: 'run-status bad history-error', role: 'alert' }, `Could not show ${what}.`), errText(r));
    };

    // ---- Pools: the start.
    // The followed series (poon series followed, or the one -series the
    // screen names), then each series' pools on the credit path (poon
    // pools, G9-14, D506), which give each pool's credit
    // range (Source CU-17), selected tip, height, weight and pending count
    // and whether the node follows it. Reads go one after another, a page
    // of POOLS_PAGE pools at a time, and Show more reads the next page or
    // the next series: never one read per series at once, so the person's
    // jobs are not crowded out (ORANGE-032 P1 and P2; GC-04, GC-12; D548).
    const pools = async () => {
      setCrumbs();
      busy('Reading the pools…');
      let ids;
      if (series) ids = [series];
      else {
        const { r, v } = await read(['series', 'followed', ...where.flags()]);
        if (gone) return;
        if (v === undefined) return failed(r, 'the pools');
        ids = (v && Array.isArray(v.series) ? v.series : []).map(x => String(x.id || '')).filter(Boolean);
      }
      if (!ids.length) {
        body.replaceChildren(el('p', { class: 'hint empty' }, 'This node follows no pools yet.'));
        return;
      }
      const many = ids.length > 1;
      const tbody = el('tbody');
      const t = el('div', { class: 'table-wrap' }, el('table', { class: 'data history-pools' },
        el('thead', {}, el('tr', {}, ...[...(many ? ['Series'] : []), 'Pool', 'Credits', 'Height', 'Weight', 'Pending'].map(h => el('th', {}, h)))), tbody));
      const count = el('p', { class: 'hint history-pools-count' });
      const moreBtn = el('button', { type: 'button' }, 'Show more');
      const moreLine = el('p', { class: 'hint history-more' }, moreBtn);
      const errBox = el('div');
      let at = 0, from = 0, shown = 0;
      // page reads pages until one adds a followed pool or the series end.
      const page = async () => {
        moreBtn.disabled = true;
        // A press reads at most POOLS_EMPTY_PAGES pages that add no followed
        // pool, then says how far it read; Show more reads on (Red R20 B
        // note, GC-19, D553), so a few followed pools far into a large
        // series cost no unbounded run of reads.
        let added = 0, empty = 0;
        while (at < ids.length && !added && empty < POOLS_EMPTY_PAGES) {
          const id = ids[at];
          const { r, v } = await read(['pools', ...where.flags(), '-series', id, ...(from ? ['-from', String(from)] : []), '-limit', String(POOLS_PAGE)]);
          if (gone) return false;
          if (v === undefined || !Array.isArray(v.rows)) {
            errBox.replaceChildren(el('p', { class: 'run-status bad history-error' }, 'Could not read the pools.'), errText(r));
            at = ids.length;
            break;
          }
          for (const x of v.rows) {
            if (x.followed === false) continue;
            tbody.append(el('tr', {}, ...[
              ...(many ? [el('code', { title: id }, short(id))] : []),
              go({ pool: x.pool, series: id }, `Pool ${x.pool}`),
              `${x.start_credit_serial_id}–${x.end_credit_serial_id}`,
              str(x.height), str(x.weight), str(x.pending),
            ].map(c => el('td', {}, c))));
            added++;
          }
          if (!added) empty++;
          if (v.next !== undefined && v.next !== null && Number(v.next) > from) from = Number(v.next);
          else { at++; from = 0; }
        }
        shown += added;
        const far = !added && at < ids.length ? ` No followed pool in the ${plural(empty * POOLS_PAGE, 'pool')} just read${from ? ` (series ${short(ids[at])} read up to pool ${from - 1})` : ''}.` : '';
        count.textContent = `${plural(shown, 'pool')} shown${at < ids.length ? '; Show more reads the next ones' : ''}.${far}`;
        moreBtn.disabled = false;
        if (at >= ids.length) moreLine.remove();
        return true;
      };
      moreBtn.onclick = () => { page(); };
      if (!(await page())) return;
      if (!shown && at >= ids.length && !errBox.childNodes.length) {
        body.replaceChildren(el('p', { class: 'hint empty' }, 'This node follows no pools yet.'));
        return;
      }
      body.replaceChildren(section('Pools', el('p', { class: 'hint' }, 'Each pool holds the credits in its range and has its own history of pool entries. Height is how many pool entries its selected history has; Pending counts the transactions waiting in its credits.'), count, clickable(t), moreLine, errBox));
    };

    // creditList names the credit entries a pool entry holds, each credit
    // linked to its own screen.
    const creditList = (ces, s) => {
      const span = el('span', { class: 'history-credit-list' });
      (Array.isArray(ces) ? ces : []).forEach((c, i) => {
        if (i) span.append(', ');
        span.append(creditGo(c.credit_serial_id, s), ` (${plural(c.transactions, 'transaction')})`);
      });
      return span.childNodes.length ? span : 'none';
    };
    const entryAt = (k, s, e) => ({ pool: k, series: s, entry: e.hash, after: e.previous });
    // pendTable lists pending transactions by credit, each linked to its
    // own screen with its credit, so poon tx can name it.
    const pendTable = (rows, s, cls) => clickable(rowsTable(rows, x => [
      hashGo({ tid: x.tid, serial: x.credit_serial_id, series: s }, x.tid), creditGo(x.credit_serial_id, s),
    ], { headers: ['Transaction', 'Credit'], cls, more: 'history-more', noun: 'transactions' }));

    // ---- A pool: one page of its selected history of pool entries,
    // oldest first from the pool root, or after one pool entry.
    const pool = async (k, after) => {
      const limit = Number(p.get('limit')) > 0 ? Math.floor(Number(p.get('limit'))) : PAGE;
      setCrumbs([null, `Pool ${k}`]);
      busy(`Reading pool ${k}…`);
      const [{ r, v }, pend] = await Promise.all([
        read(['history', ...where.flags(), '-pool', String(k), ...sflag(series), ...(after ? ['-after', after] : []), '-limit', String(limit)]),
        read(['pending', ...where.flags(), '-pool', String(k), ...sflag(series)])]);
      if (gone) return;
      if (v === undefined) return failed(r, `pool ${k}`);
      const s = v.series || series;
      const entries = Array.isArray(v.entries) ? v.entries : [];
      const parts = [el('p', { class: 'history-summary' }, `Height ${v.height} · weight ${v.weight}`, entries.length ? ` · showing ${plural(entries.length, 'pool entry', 'pool entries')}${after ? '' : ' from the pool root'}` : ''),
        facts([['Selected tip', String(v.tip) === String(v.pool_root) ? 'the pool root: nothing built on it yet' : hashGo({ pool: k, series: s, entry: v.tip }, v.tip)], ['Pool id', render(v.pool_id, 0, 'hash')]])];
      if (after && v.on_path === false) parts.push(el('p', { class: 'next-step bad history-off-path' }, 'That pool entry is not in this pool\'s selected history, so nothing follows it here.'));
      if (!entries.length) parts.push(el('p', { class: 'hint empty' }, after ? 'No pool entries after that one.' : 'No pool entries yet: nothing in this pool has been built on.'));
      else {
        parts.push(clickable(rowsTable(entries, e => [
          hashGo(entryAt(k, s, e), e.hash),
          creditList(e.credit_entries, s),
          str(e.own), str(e.layers), str(e.weight),
        ], { headers: ['Pool entry', 'Credit entries', 'Own weight', 'Layers', 'Weight'], cls: 'history-entries', more: 'history-more', noun: 'pool entries' })));
      }
      const nav = el('div', { class: 'actions history-pages' });
      const at = a => ({ pool: k, series: s, after: a, limit: p.get('limit') || undefined });
      if (after) nav.append(go(at(undefined), 'From the pool root'), ' ');
      if (v.more && entries.length) nav.append(go(at(entries[entries.length - 1].hash), 'Next'));
      if (nav.childNodes.length) parts.push(nav);
      const out = [section(`Pool ${k}: selected history`, el('p', { class: 'hint' }, 'Oldest first. Each pool entry names the credit entries it places; its weight is what it adds to the history.'), ...parts)];
      // Pending in its credits (poon pending -pool):
      // transactions no credit entry holds yet, by credit.
      const pv = pend.v;
      const rows = pv && Array.isArray(pv.credits) ? pv.credits.flatMap(c => (Array.isArray(c.transactions) ? c.transactions : []).map(t => ({ tid: t.tid, credit_serial_id: c.credit_serial_id }))) : [];
      if (rows.length) out.push(section(`Pending (${pv.count ?? rows.length})`, el('p', { class: 'hint' }, 'Transactions the node holds that no credit entry holds yet.'), pendTable(rows, s, 'history-pending')));
      body.replaceChildren(...out);
    };

    // find walks a pool's selected history from the pool root for one pool
    // entry, a page of WALK_PAGE at a time, for a link that does not say
    // which pool entry comes before it. It resolves to {v, i} (the page
    // and the place in it, with the next pool entry after it when the page
    // has one) or {r} when a read failed, or {} when it was not found.
    const findEntry = async (k, hash) => {
      let after;
      for (let n = 0; n < WALK; n++) {
        const { r, v } = await read(['history', ...where.flags(), '-pool', String(k), ...sflag(series), ...(after ? ['-after', after] : []), '-limit', String(WALK_PAGE)]);
        if (gone || v === undefined) return { r };
        const es = Array.isArray(v.entries) ? v.entries : [];
        const i = es.findIndex(e => e.hash === hash);
        if (i >= 0) return { v, i };
        if (!v.more || !es.length) return {};
        after = es[es.length - 1].hash;
      }
      return {};
    };

    // ---- A pool entry: its facts, the credit entries it names, and the
    // layers on it. ?after= names the pool entry before it (each link from a
    // pool's page does), so one read finds it and the one after it.
    const entry = async (k, hash, after) => {
      setCrumbs([{ pool: k, series }, `Pool ${k}`], [null, `Pool entry ${short(hash)}`]);
      busy(`Reading pool entry ${short(hash)} of pool ${k}…`);
      let v, i = 0, r;
      if (after) {
        const got = await read(['history', ...where.flags(), '-pool', String(k), ...sflag(series), '-after', after, '-limit', '2']);
        if (gone) return;
        if (got.v === undefined) return failed(got.r, `pool entry ${short(hash)} of pool ${k}`);
        if (Array.isArray(got.v.entries) && got.v.entries[0] && got.v.entries[0].hash === hash) v = got.v;
      }
      // No ?after=, or one that no longer comes before it: walk the history.
      if (!v) ({ v, i = 0, r } = await findEntry(k, hash));
      if (gone) return;
      if (!v) {
        if (r) return failed(r, `pool entry ${short(hash)} of pool ${k}`);
        body.replaceChildren(el('p', { class: 'hint empty history-not-on-path' }, `The selected history of pool ${k} holds no pool entry ${hash}.`), el('p', {}, go({ pool: k, series }, `Pool ${k}'s history`)));
        return;
      }
      const s = v.series || series;
      const e = v.entries[i];
      const next = v.entries[i + 1];
      const root = String(e.previous) === String(v.pool_root);
      const nav = el('div', { class: 'actions history-pages' });
      if (!root) nav.append(go({ pool: k, series: s, entry: e.previous }, 'Previous pool entry'), ' ');
      if (next) nav.append(go(entryAt(k, s, next), 'Next pool entry'), ' ');
      nav.append(go({ pool: k, series: s, after: root ? undefined : e.previous }, 'The history from here'));
      const ces = Array.isArray(e.credit_entries) ? e.credit_entries : [];
      body.replaceChildren(section('Pool entry',
        facts([
          ['Pool entry', render(e.hash, 0, 'hash')],
          ['Previous', root ? el('span', {}, render(e.previous, 0, 'previous'), ' (the pool root)') : el('span', {}, render(e.previous, 0, 'previous'), ' ', go({ pool: k, series: s, entry: e.previous }, 'open'))],
          ['Pool', go({ pool: k, series: s }, `Pool ${k}`)],
          ['Head root', render(e.head_root, 0, 'hash')],
          ['Own weight', str(e.own)],
          ['Layers', str(e.layers)],
          ['Weight', str(e.weight)],
          ['Selected tip', String(e.hash) === String(v.tip) ? 'yes' : ''],
        ]), nav),
        section(`Credit entries (${ces.length})`, ces.length ? clickable(rowsTable(ces, c => [
          creditGo(c.credit_serial_id, s), el('code', { title: c.hash }, short(c.hash)), str(c.transactions),
        ], { headers: ['Credit', 'Credit entry', 'Transactions'], cls: 'history-credit-entries', more: 'history-more', noun: 'credit entries' })) : el('p', { class: 'hint empty' }, 'None.')));
      layers(k, s, e.hash);
    };

    // layers adds the layers counted on the pool entry under it, from poon
    // layers -level pool-entry (D385): their weight, count and nonces,
    // strongest first. ?layers=N lists more than the first LAYERS, up to
    // poon's most.
    const layers = async (k, s, hash) => {
      const asked = Math.floor(Number(p.get('layers')));
      const want = Math.min(LAYERS_MAX, asked > 0 ? asked : LAYERS);
      const part = section('Layers on it', el('p', { class: 'hint loading' }, 'Reading the layers…'));
      body.append(part);
      const { r, v } = await read(['layers', ...where.flags(), '-level', 'pool-entry', '-target', hash, '-pool', String(k), ...sflag(s), '-limit', String(want)]);
      if (gone) return;
      const keep = part.querySelector('.panel-head');
      const card = v === undefined ? null : levelLayersView(v);
      if (!card) {
        part.replaceChildren(keep, el('p', { class: 'run-status bad history-error' }, 'Could not read the layers.'), errText(r));
        return;
      }
      const kids = [keep, el('p', { class: 'hint' }, 'Proof of work counted on this pool entry itself, strongest first. The credit entries it names carry their own layers.'), card];
      const total = Number(v.count);
      const shown = Array.isArray(v.nonces) ? v.nonces.length : 0;
      if (v.more && total > shown) {
        const all = Math.min(total, LAYERS_MAX);
        kids.push(el('p', { class: 'hint history-layers-more' }, `Showing the strongest ${shown} of ${total}. `,
          go({ pool: k, series: s, entry: hash, after: p.get('after') || undefined, layers: all }, all === total ? `Show all ${total}` : `Show the strongest ${all}`)));
      }
      part.replaceChildren(...kids);
    };

    // txTable lists transactions, each linked to its own screen.
    const txTable = (txs, cls) => clickable(rowsTable(txs, x => [
      hashGo({ tid: x.tid, serial: x.credit_serial_id, series: x.series || series }, x.tid),
      creditGo(x.credit_serial_id, x.series || series), x.received ? `+${x.received}` : '', x.spends ? `spends ${plural(x.spends, 'portion')}` : '',
    ], { headers: ['Transaction', 'Credit', 'Received', 'Spent'], cls, more: 'history-more', noun: 'transactions' }));

    // ---- A transaction, from one poon tx read (D502;
    // G9-14, D506): what it spent and paid, and where it stands on its
    // credit's chain with the bar a rival must beat. ?serial= names its
    // credit when a link knows it; otherwise the node finds it. Its pool,
    // for the trail and the pool entry link, is poon credit batch's.
    const txScreen = async (v, s) => {
      const t = v.tx && typeof v.tx === 'object' ? v.tx : {};
      const n = v.credit_serial_id ?? t.credit_serial_id;
      const tid = t.tid || v.tid;
      const b = n === undefined ? {} : await read(['credit', 'batch', ...where.flags(), ...sflag(s), '-serial', String(n)]);
      if (gone) return;
      const k = b.v && b.v.held ? b.v.pool : undefined;
      setCrumbs(...(k !== undefined ? [[{ pool: k, series: s }, `Pool ${k}`]] : []), ...(n !== undefined ? [[{ serial: n, series: s }, `Credit ${n}`]] : []), [null, `Transaction ${short(tid)}`]);
      const ins = Array.isArray(t.inputs) ? t.inputs : [];
      const outs = Array.isArray(t.outputs) ? t.outputs : [];
      // Where it stands, in poon's words: the level it rests on, and the
      // pool entry holding it when that is in the selected history.
      const standing = el('span', { class: 'history-standing' }, v.selected && v.pool_entry
        ? el('span', {}, `In the selected history${k !== undefined ? ` of pool ${k}` : ''}, in pool entry `, k !== undefined ? hashGo({ pool: k, series: s, entry: v.pool_entry }, v.pool_entry) : el('code', { title: v.pool_entry }, short(v.pool_entry)), '.')
        : v.pending_entry ? el('span', {}, `In a credit entry of credit ${n} that no selected pool entry holds yet.`)
          : v.tx_pending ? el('span', {}, `Pending in credit ${n}: not in a credit entry yet.`)
            : el('span', {}, `Rests at the ${v.level} level.`));
      const parts = [section(t.claim ? 'Credit claim' : 'Payment',
        facts([
          ['Where it stands', standing],
          ['Transaction', render(tid, 0, 'hash')],
          ['Credit', creditGo(n, s)],
          ['Amount', str(t.amount)],
          ['Size', t.size !== undefined ? `${t.size} bytes` : ''],
        ]))];
      if (ins.length) {
        parts.push(section('Spends', clickable(rowsTable(ins, x => [
          hashGo({ tid: x.tid, serial: n, series: s }, x.tid), str(x.index),
          x.address ? hashGo({ address: x.address, series: s }, x.address) : '',
        ], { headers: ['From transaction', 'Output', 'Address'], cls: 'history-inputs', more: 'history-more', noun: 'inputs' }))));
      }
      parts.push(section('Pays', outs.length ? clickable(rowsTable(outs, x => [
        str(x.index), hashGo({ address: x.address, series: s }, x.address), str(x.amount),
      ], { headers: ['Output', 'Address', 'Amount'], cls: 'history-outputs', more: 'history-more', noun: 'outputs' })) : el('p', { class: 'hint empty' }, 'Nothing.')));
      const card = settlementView(v);
      if (card) parts.push(section('What protects it', el('p', { class: 'hint' }, 'The highest level holding it, the weight at each level, and the bar a rival history must beat to reverse it.'), card));
      if (t.raw) parts.push(el('details', { class: 'raw history-raw' }, el('summary', {}, 'The transaction as bytes (hex)'), el('pre', { class: 'text-out' }, t.raw)));
      body.replaceChildren(...parts);
    };

    const txArgs = (tid, n) => ['tx', ...where.flags(), ...sflag(series), ...(n !== undefined && n !== null && n !== '' ? ['-serial', String(n)] : []), tid];
    const notHeld = tid => body.replaceChildren(el('div', { class: 'run-status bad history-not-found', role: 'alert' }, `This node holds no transaction ${tid}: not pending, and in no credit entry.`));
    const tx = async (tid, n) => {
      setCrumbs([null, `Transaction ${short(tid)}`]);
      busy('Looking up the transaction…');
      const { r, v } = await read(txArgs(tid, n));
      if (gone) return;
      if (v === undefined) return failed(r, 'that transaction');
      if (v.held === false) return notHeld(tid);
      txScreen(v, v.series || series);
    };

    // ---- An address, read by credit (poon address, D390, D501): its
    // balance, what it holds of each credit, and its pending transactions,
    // over up to ADDR_LIMIT credits in one read. a.from is the credit the
    // screen started at (?from=); a.next, as poon gives it, where the
    // credits not counted begin. The figures are the whole address's only
    // with neither.
    const addrScreen = (a, s, note) => {
      setCrumbs([null, `Address ${short(a.address)}`]);
      const hold = Array.isArray(a.holdings) ? a.holdings : [];
      const pend = Array.isArray(a.pending) ? a.pending : [];
      const credits = a.credits && typeof a.credits === 'object' ? Object.entries(a.credits) : [];
      const more = a.next !== undefined && a.next !== null;
      const whole = !more && !a.from;
      const parts = [];
      if (note) parts.push(el('p', { class: 'hint history-found-note' }, note));
      const scope = [];
      if (a.from) scope.push(`Credits before ${a.from} are not counted: this screen starts at credit ${a.from}. `, go({ address: a.address, series: s }, 'The whole address'), '. ');
      if (more) scope.push(`Credits from ${a.next} on are not counted. `, go({ address: a.address, series: s, from: a.next }, 'Read the next credits'), '.');
      parts.push(section('Address', facts([
        ['Address', render(a.address, 0, 'hash')],
        [whole ? 'Balance' : 'Balance in the credits read', el('strong', { class: 'history-balance' }, str(a.balance))],
        [whole ? 'Unspent portions' : 'Unspent portions in the credits read', str(a.holdings_count ?? hold.length)],
        ['Credits read', str(a.credits_read)],
      ]), whole ? null : el('p', { class: 'hint history-older history-addr-scope', role: 'note' }, ...scope)));
      parts.push(section(`By credit (${credits.length})`, credits.length ? clickable(rowsTable(credits, ([n, amt]) => [creditGo(n, s), str(amt)],
        { headers: ['Credit', 'Amount'], cls: 'history-addr-credits', more: 'history-more', noun: 'credits' })) : el('p', { class: 'hint empty' }, 'Nothing held in the credits read.')));
      parts.push(section(`Holdings (${hold.length})`, hold.length ? clickable(rowsTable(hold, x => [
        hashGo({ tid: x.tid, serial: x.credit_serial_id, series: s }, x.tid), str(x.index), creditGo(x.credit_serial_id, s), str(x.amount),
      ], { headers: ['Made by transaction', 'Output', 'Credit', 'Amount'], cls: 'history-holdings', more: 'history-more', noun: 'holdings' })) : el('p', { class: 'hint empty' }, 'Nothing unspent.')));
      if (pend.length) parts.push(section(`Pending (${pend.length})`, txTable(pend.map(x => ({ ...x, series: s })), 'history-addr-pending')));
      body.replaceChildren(...parts);
    };

    const addrArgs = (addr, from) => ['address', ...where.flags(), ...sflag(series), '-limit', String(ADDR_LIMIT), ...(from ? ['-from', String(from)] : []), addr];
    const address = async (addr, from) => {
      if (from === '0') from = undefined; // credit 0 on is the whole address
      setCrumbs([null, `Address ${short(addr)}`]);
      busy('Looking up the address…');
      const { r, v } = await read(addrArgs(addr, from));
      if (gone) return;
      if (v === undefined) return failed(r, 'that address');
      addrScreen({ ...v, from }, v.series || series);
    };

    // ---- A credit: its batch and pool (poon credit batch) and its chain of
    // credit entries (poon credit chain), with its proofs a click away on
    // the Credits view.
    const credit = async n => {
      setCrumbs([null, `Credit ${n}`]);
      busy(`Looking up credit ${n}…`);
      const b = await read(['credit', 'batch', ...where.flags(), ...sflag(series), '-serial', String(n)]);
      if (gone) return;
      if (b.v === undefined) return failed(b.r, `credit ${n}`);
      const bv = b.v;
      const s = bv.series || series;
      if (!bv.held) {
        body.replaceChildren(section(`Credit ${n}`, facts([['Pool', `Pool ${bv.pool}`], ['Batch', 'none this node holds']]),
          bv.note ? el('p', { class: 'hint history-credit-note' }, `poon says: ${bv.note}.`) : null));
        return;
      }
      setCrumbs([{ pool: bv.pool, series: s }, `Pool ${bv.pool}`], [null, `Credit ${n}`]);
      const [c, u, pd] = await Promise.all([
        read(['credit', 'chain', ...where.flags(), ...sflag(s), '-serial', String(n), '-limit', '1']),
        read(['unspent', ...where.flags(), ...sflag(s), '-serial', String(n)]),
        read(['pending', ...where.flags(), ...sflag(s), '-serial', String(n)])]);
      if (gone) return;
      const cv = c.v;
      const holders = Array.isArray(u.v) ? u.v : null;
      // null when the pending read failed: then the screen says so and
      // offers no claim, since it cannot tell nothing is pending (GB-18, D534).
      const pend = Array.isArray(pd.v) ? pd.v : null;
      const unbuilt = cv && Number(cv.length) === 0;
      const parts = [section(`Credit ${n}`, facts([
        ['Credit', cv ? cv.credit_id : ''],
        ['Pool', go({ pool: bv.pool, series: s }, `Pool ${bv.pool}`)],
        ['Batch', `${bv.batch} (${bv.kind})`],
        ['Batch version', render(bv.batch_id, 0, 'hash')],
        ['Claims pay to', bv.claim_address ? hashGo({ address: bv.claim_address, series: s }, bv.claim_address) : ''],
        ['Credit entries in its chain', cv ? str(cv.length) : ''],
        ['Head (newest credit entry)', cv && !unbuilt ? render(cv.head, 0, 'hash') : cv ? 'its root: no credit entry yet' : ''],
      ]), bv.note ? el('p', { class: 'hint history-credit-note' }, `poon says: ${bv.note}.`) : null,
      cv === undefined ? el('div', {}, el('p', { class: 'run-status bad history-error' }, 'Could not read its chain.'), errText(c.r)) : null,
      el('p', { class: 'next-step history-credit-proofs' }, el('a', { href: `#/credits?${new URLSearchParams({ serial: String(n), ...(s ? { series: s } : {}) })}` }, 'Its chain and proofs on the Credits view'), ': a credit proof anyone can check without a node.'))];
      // Who holds it now (poon unspent) and what is pending in
      // it (poon pending -serial), as poon printed them.
      parts.push(section(`Who holds it (${holders ? holders.length : '?'})`, holders === null
        ? el('div', {}, el('p', { class: 'run-status bad history-error' }, 'Could not read who holds it.'), errText(u.r))
        : holders.length ? clickable(rowsTable(holders, x => [
          hashGo({ address: x.address, series: s }, x.address), str(x.amount),
          hashGo({ tid: x.tid, serial: n, series: s }, x.tid), str(x.index),
        ], { headers: ['Address', 'Amount', 'Made by transaction', 'Output'], cls: 'history-credit', more: 'history-more', noun: 'portions' }))
          : el('p', { class: 'hint empty' }, 'Nothing unspent on its chain.')));
      if (pend === null) parts.push(section('Pending (?)', el('div', {}, el('p', { class: 'run-status bad history-error' }, 'Could not read what is pending in it.'), errText(pd.r))));
      else if (pend.length) parts.push(section(`Pending (${pend.length})`, pendTable(pend.map(x => ({ tid: x.tid, credit_serial_id: n })), s, 'history-credit-pending')));
      // A credit with no credit entry and nothing pending can be claimed
      // from the wallet: the link opens Claim a credit with this serial
      // filled in.
      if (unbuilt && pend !== null && !pend.length) parts.push(el('p', { class: 'next-step credit-claim' }, el('a', { href: `#/wallet?claim=${encodeURIComponent(n)}` }, 'Claim it'), ' with your wallet: its chain has no credit entry and nothing is pending in it.'));
      body.replaceChildren(...parts);
    };

    // ---- Find: a credit number, else a transaction, then an address.
    const find = async text => {
      if (/^\d+$/.test(text)) return credit(text);
      setCrumbs([null, `Find ${short(text)}`]);
      busy('Looking…');
      const t = await read(txArgs(text));
      if (gone) return;
      if (t.v !== undefined && t.v.held !== false) return txScreen(t.v, t.v.series || series);
      if (needsNode(t.r)) return failed(t.r, '');
      const a = await read(addrArgs(text));
      if (gone) return;
      if (a.v !== undefined) return addrScreen(a.v, a.v.series || series, 'Not a transaction this node holds, so it is shown as an address.');
      if (needsNode(a.r)) return failed(a.r, '');
      body.replaceChildren(el('div', { class: 'run-status bad history-not-found', role: 'alert' }, `Nothing found for ${text}: it is not a credit number, a transaction this node holds, or an address.`),
        el('details', {}, el('summary', {}, 'What poon said'),
          el('pre', { class: 'text-out err' }, `poon tx: ${t.v && t.v.held === false ? 'the node holds no such transaction' : (t.r.err || '').trim()}\npoon address: ${(a.r.err || '').trim()}`)));
    };

    const k = p.get('pool');
    if (p.get('tid')) tx(p.get('tid'), p.get('serial'));
    else if (p.get('serial')) credit(p.get('serial'));
    else if (p.get('address')) address(p.get('address'), p.get('from'));
    else if (p.get('find')) find(p.get('find'));
    else if (k !== null && k !== '' && p.get('entry')) entry(k, p.get('entry'), p.get('after'));
    else if (k !== null && k !== '') pool(k, p.get('after'));
    else pools();
    return () => { gone = true; filters.stop(); };
  },
};
