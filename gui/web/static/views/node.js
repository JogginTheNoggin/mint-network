// The Node view. Each view is one file here, listed in index.js (GUI-GREEN-044).
import * as api from '../api.js';
import * as where from '../where.js';
import * as network from '../network.js';
import { appliedNote, cmdLine, el, flag, flags, form, mountAll, panel, pickFile, rawFold, rowsTable, runJob } from '../views.js';
import { scrollback } from '../scroll.js';
import { parseJSON, render } from '../render.js';

// node finds the node job this GUI is running, if any.
async function nodeJob() {
  const js = await api.jobs();
  return js.reverse().find(j => !j.done && j.args[0] === 'node');
}

// doctorReport lays out poon doctor -o json: one row per check, as printed.
// A check whose fix is a poon command line (fix_args, D110) gets a button
// that runs it (FIX_BUTTONS) or types it into the terminal exactly as poon
// printed it: poon already
// names the checked policy's -dir when Settings chose -root or -policy
// (GREEN-036), so the view adds nothing. Any other fix is shown as the
// text poon printed.
const RUNNABLE_FIX = /^poon [a-z][\w./:=-]*( [\w./:=-]+)*$/;
// DETAIL_CHARS is how much of a doctor check's detail shows at first. A
// detail names what it found, and one can name every followed series: at
// 4,096 series with no witness ceiling, the ceiling check's detail was
// 455,000 characters, and the Health check, the Node view's first panel,
// 52,000 px tall (ORANGE-025). The rest is one press away, as printed.
const DETAIL_CHARS = 1000;

// shortDetail shows the first DETAIL_CHARS characters of text, and all
// of it while "Show all" is open.
export function shortDetail(text) {
  if (text.length <= DETAIL_CHARS) return el('span', {}, text);
  const cut = `${text.slice(0, DETAIL_CHARS)}…`;
  const shown = document.createTextNode(cut);
  const more = el('details', { class: 'doctor-more' }, el('summary', {}, `Show all ${text.length} characters`));
  more.addEventListener('toggle', () => { shown.data = more.open ? text : cut; });
  return el('span', { class: 'doctor-detail-cut' }, shown, more);
}

// FIX_BUTTONS names the fixes the GUI has a form for (the owner's call,
// GUI catch-up round 1). Such a fix gets a button in plain words that
// runs poon's own fix_args as printed, then checks again; the command
// line and Run in terminal show with Show commands on. A fix with no
// form here stays as the command or text poon printed.
//
// Each button matches the exact shape poon doctor prints (pkg/cli
// doctor.go): the command, then only -dir and the checked policy's
// directory. Any other line, such as a future `init -force`, gets no
// button and stays a command to read and run by hand (GUI/Red note, #403).
const onlyDir = rest => rest.length === 0 || (rest.length === 2 && rest[0] === '-dir' && rest[1] !== '' && !rest[1].startsWith('-'));
const shape = (head, rest = () => true) => a => head.every((w, i) => a[i] === w) && rest(a.slice(head.length));
const FIX_BUTTONS = [
  { match: shape(['init'], onlyDir), label: 'Set up this node' },
  { match: shape(['node'], onlyDir), label: 'Start the node', long: true },
  { match: shape(['reload'], onlyDir), label: 'Reload the node policy' },
];

export function fixButton(args) {
  return FIX_BUTTONS.find(f => f.match(args)) || null;
}

// doctorReport draws the report; onFixed, if given, runs after a fix
// button's job ends (or, for a node start, a moment after it starts), so
// the Health check can look again.
export function doctorReport(rep, ctx, { onFixed } = {}) {
  // The Health check reads the network again too (GUI-038).
  network.refresh();
  const list = el('ul', { class: 'doctor' });
  for (const c of rep.checks || []) {
    let run = null;
    if (Array.isArray(c.fix_args) && c.fix_args.length) run = c.fix_args;
    else if (c.fix && RUNNABLE_FIX.test(c.fix)) run = c.fix.replace(/^poon /, '').split(' ');
    const fb = run ? fixButton(run) : null;
    const term = () => el('button', { type: 'button', class: 'small', onclick: () => ctx.openInTerminal(api.quote(run).replace(/^poon /, '')) }, 'Run in terminal');
    let fix = null;
    if (c.fix && fb) {
      const fixArea = el('div', { class: 'area fix-area' });
      const btn = el('button', { type: 'button', class: 'fix-run' }, fb.label);
      btn.onclick = async () => {
        btn.disabled = true;
        if (fb.long) {
          // A node start stays pressed until the next check redraws the
          // report: a second press would start a second node job, which
          // fails with "data directory in use" (GUI/Red note, #403).
          try {
            await api.start(run);
          } catch (e) {
            fixArea.textContent = e.message;
            btn.disabled = false;
            return;
          }
          fixArea.textContent = '';
          fixArea.append(el('p', { class: 'hint fix-started' }, 'Starting the node… It keeps running in Jobs; the Node view shows its output.'));
          setTimeout(() => { if (onFixed) onFixed(); }, 2000);
          return;
        }
        try {
          const r = await runJob(run, fixArea);
          if (r && r.code === 0 && onFixed) onFixed();
        } finally { btn.disabled = false; }
      };
      fix = el('div', { class: 'doctor-fix' }, 'fix: ', btn,
        el('span', { class: 'cmd fix-cmd' }, ' ', el('code', {}, api.quote(run)), ' ', term()), fixArea);
    } else if (c.fix && run) {
      fix = el('div', { class: 'doctor-fix' }, 'fix: ', el('code', {}, api.quote(run)), ' ', term());
    } else if (c.fix) {
      fix = el('div', { class: 'doctor-fix' }, `fix: ${c.fix}`);
    }
    list.append(el('li', { class: `doctor-${c.result}` },
      el('span', { class: `pill pill-${c.result}` }, c.result),
      el('strong', {}, c.name), ' ', shortDetail(String(c.detail || '')), fix));
  }
  return el('div', { class: 'result' }, rep.dir ? el('p', { class: 'hint' }, `Data directory: ${rep.dir}`) : null, list);
}

export const nodeView = {
  id: 'node',
  title: 'Node',
  mount(root, ctx) {
    const runArea = el('div', { class: 'area' });
    const startBtn = el('button', { type: 'button', class: 'primary' }, 'Start node');
    const nodeArgs = () => ['node', ...where.flags()];
    const runLine = cmdLine(nodeArgs(), ctx);
    const runSec = el('section', { class: 'panel' },
      el('div', { class: 'panel-head' }, el('h2', {}, 'Run the node'), startBtn),
      el('p', { class: 'hint' }, 'Runs the node inside the GUI until you stop it or close the GUI. A node already running elsewhere (for example as a service) is used as it is: the views below talk to whichever node serves this node policy.'),
      runLine, runArea);
    let following = null, unfollowLog = null, gone = false;
    const showRunning = async () => {
      if (document.hidden && following) return;
      const j = await nodeJob().catch(() => null);
      if (gone) return;
      startBtn.disabled = !!j;
      if (j && following !== j.id) {
        following = j.id;
        runArea.textContent = '';
        const log = el('pre', { class: 'live-out' });
        const logOut = scrollback(log, { follow: true });
        const stop = el('button', { type: 'button', class: 'danger' }, 'Stop node');
        stop.onclick = () => api.cancel(j.id);
        runArea.append(el('div', { class: 'run-bar' }, el('span', { class: 'run-status live' }, `running: ${j.command}`), stop), log);
        if (unfollowLog) unfollowLog();
        unfollowLog = api.follow(j.id, {
          chunk: c => logOut.write(c.data, c.stream === 'err' ? 'err' : ''),
          exit: e => { following = null; unfollowLog = null; startBtn.disabled = false; runArea.prepend(el('div', { class: 'run-status ' + (e.code ? 'bad' : 'ok') }, `node stopped (exit ${e.code})`)); stop.remove(); },
        });
      }
    };
    startBtn.onclick = async () => {
      startBtn.disabled = true;
      const a = nodeArgs();
      runLine.set(a);
      try { await api.start(a); } catch (e) { runArea.textContent = e.message; }
      setTimeout(showRunning, 200);
    };
    showRunning();
    // poon status says when node.json changed since the node loaded it and
    // the change waits for a reload (Source GREEN-037). The panel says so
    // above what it shows, with the Reload form's own button (GREEN-038).
    // poon status gives one row per followed series (series[]: its pending
    // count) and no pool rows (CO-12d, D612 G25); each pool's numbers are
    // on the Pools view (poon pools).
    const status = panel(ctx, { title: 'Followed pools', about: 'What the running node follows: each series with the transactions pending in it, and the release, file limit and port mapping notes. Each pool\'s numbers are on the Pools view. Refreshes every 5 seconds.', args: () => ['status', ...where.flags()], refresh: 5000,
      onResult: (r, area) => {
        let st;
        try { st = r.code === 0 && JSON.parse(r.out); } catch (_) { return; }
        if (!st) return;
        // The release, the open file limit (ORANGE-037) and the port
        // mapping, as poon status gives them; the GUI judges nothing.
        const notes = statusNotes(st);
        if (notes.length) area.prepend(...notes);
        // The rows poon printed, one per series, naming a series built into
        // poon by its builtin field (D179). The notes above already say what
        // the rest holds, so it stays folded under "Output as printed".
        const raw = area.querySelector('.result');
        if (raw) { if (Array.isArray(st.series)) raw.replaceWith(totalsTable(st.series)); else raw.remove(); area.append(rawFold(raw)); }
        if (!st.policy_changed) return;
        area.prepend(el('p', { class: 'next-step policy-changed', role: 'status' },
          'The node policy file has changed since the node loaded it, and the change waits for a reload. ',
          el('button', { type: 'button', class: 'small', onclick: () => reload.run({}) }, 'Reload now')));
      } });
    const init = form(ctx, {
      title: 'Write a node policy',
      about: 'Creates the node policy (settings, series to follow) and makes it current.',
      fields: [
        { name: 'example', label: 'Follow the worked example series', type: 'check' },
        { name: 'series', label: 'Series files', type: 'list', placeholder: 'path/to/series.json …', help: 'Series parameter files (poon series new) to know and follow.' },
        { name: 'listen', label: 'RPC address', placeholder: 'default; "off" to disable' },
        { name: 'p2p', label: 'P2P address', placeholder: 'default; "off" to accept none' },
        { name: 'peer', label: 'Peers', type: 'list', placeholder: 'host:port …' },
        { name: 'registry', label: 'Address registries', type: 'list', placeholder: 'URL or file …' },
        { name: 'advertise', label: 'Advertise as', placeholder: 'host:port' },
        // With no series, poon follows the built-in reserve series (D170).
        { name: 'reserve', label: 'Also follow the built-in default series (what happens anyway when no series is given)', type: 'check' },
        { name: 'noSeries', label: 'Follow no series, not even the built-in default series', type: 'check' },
        // The test network (D219, D221): its own series, ports and node
        // policy, so a real node beside it is left alone.
        { name: 'testnet', label: 'A test node: join the test network, whose coins are worth nothing, on its own ports and in its own node policy named testnet', type: 'check' },
        { name: 'quick', label: 'Also follow the quick test series: low floors and every key type, for fast experiments', type: 'check', only: { field: 'testnet', values: [true] } },
        // Opt-in port mapping (D182): poon asks the router to forward the
        // peer port. Off unless chosen; the help says what peers learn.
        { name: 'portMap', label: 'Ask the router to forward the peer port', type: 'select', options: [{ value: '', label: 'no (default off)' }, 'auto', 'pcp', 'natpmp', 'upnp'], help: 'Lets peers reach a node at home behind a router. The cost: once a dial reaches this node, peers learn this network\'s public IP address. Followed pools shows how the mapping went.' },
        { name: 'anyCeiling', label: 'Accept a series file whose witness ceiling is not set or above 4 MiB', type: 'check' },
        { name: 'force', label: 'Replace the settings of an existing policy (its data is kept, and a copy of the old settings is kept beside them)', type: 'check' },
      ],
      args: v => ['init', ...where.flags(), ...flag('example', v.example), ...flags('series', v.series), ...flag('listen', v.listen),
        ...flag('p2p', v.p2p), ...flags('peer', v.peer), ...flags('registry', v.registry), ...flag('advertise', v.advertise), ...flag('port-map', v.portMap), ...flag('default-series', v.reserve), ...flag('no-series', v.noSeries), ...flag('testnet', v.testnet), ...flag('quick', v.testnet && v.quick), ...flag('any-ceiling', v.anyCeiling), ...flag('force', v.force)],
      submit: 'Write policy',
      onResult: (r, area, v) => testnetNote(r, area, v && v.testnet),
    });
    const followFields = [
      { name: 'issuer', label: 'Issuer id', placeholder: 'every series of an issuer' },
      { name: 'series', label: 'Series id' },
      { name: 'pool', label: 'Pools', type: 'list', placeholder: 'K …' },
      { name: 'credit', label: 'Credits', type: 'list', placeholder: 'serial …' },
      // A batch is followed whole, every pool of it (D349, G9-12).
      { name: 'batch', label: 'Batches', type: 'list', placeholder: 'K … (each whole: every pool of the batch)' },
    ];
    const followArgs = (cmd, v) => [cmd, ...where.flags(), ...flag('issuer', v.issuer), ...flag('series', v.series), ...flags('pool', v.pool), ...flags('credit', v.credit), ...flags('batch', v.batch), ...flag('replace', v.replace), ...flag('no-reload', v.noReload)];
    // The follow list prints a row for every pool: on the reserve series
    // 410 KB, over 1,000 rows each time the Node view opened. It shows its
    // rules at once and draws its pools only when they are opened
    // (GUI-GREEN-056).
    const follows = panel(ctx, { title: 'What the node follows', about: 'The follow list of the node policy, and the pools it covers.', args: () => ['follow', ...where.flags()],
      onResult: (r, area) => {
        let o;
        try { o = r.code === 0 && parseJSON(r.out); } catch (_) { return; }
        const raw = area.querySelector('.result');
        if (!o || !raw || !Array.isArray(o.pools)) return;
        raw.replaceWith(followView(o));
        area.append(rawFold(raw));
      } });
    // Replace (GREEN-038, Source) is poon follow -replace: with a series, the
    // pools and credits given become all it follows of that series, in one
    // change. It shows only once a series is named, as poon requires.
    const follow = form(ctx, { title: 'Follow more', about: 'Adds to the node policy; a running node applies it at once.',
      fields: [...followFields, { name: 'replace', label: 'Replace what the series follows with these', type: 'check', only: { field: 'series', not: [''] } }, { name: 'noReload', label: 'Only write the policy (no reload)', type: 'check' }], args: v => followArgs('follow', v), submit: 'Follow' });
    const unfollow = form(ctx, { title: 'Follow less', fields: [...followFields, { name: 'noReload', label: 'Only write the policy (no reload)', type: 'check' }],
      args: v => followArgs('unfollow', v), submit: 'Unfollow', danger: true });
    const reload = form(ctx, { title: 'Reload the node policy', about: 'Makes the running node apply its node policy file as it now stands.', fields: [],
      args: () => ['reload', ...where.flags()], submit: 'Reload', onResult: r => { if (r.code === 0) status.reload(); } });
    // Series the running node follows that can grow (D166, D235): how
    // many batches poon says exist here, the next one a release could add,
    // the credits and units so far and the newest release it holds. The
    // GUI only lays out poon's answer.
    const variable = panel(ctx, { title: 'Series that grow', about: 'Each followed series that can gain batches by its issuer\'s releases: the batches that exist here, the next batch, the credits and units that exist now, and the newest release the node holds.', args: () => ['series', 'followed', ...where.flags()],
      onResult: (r, area) => {
        let o;
        try { o = r.code === 0 && parseJSON(r.out); } catch (_) { return; }
        const all = o && Array.isArray(o.series) ? o.series : null;
        if (!all) return;
        const raw = area.querySelector('.result');
        const vs = all.filter(x => x && x.batches && x.batches.grows);
        const newest = b => (b.releases && b.releases.length) ? `batch ${b.releases[b.releases.length - 1].batch.batch_serial_id}` : 'none: no release yet';
        const cells = x => [el('code', { class: 'hex', title: x.id }, String(x.id).slice(0, 16) + '…'),
          ...[x.batches.batches, x.batches.next_batch ?? 'none (the last batch is reached)', x.batches.credits, x.batches.units, newest(x.batches)].map(String)];
        const body = vs.length ? variableTable(vs, cells) :
          el('p', { class: 'hint empty' }, `None of the ${all.length} followed series can grow.`);
        if (raw) { raw.replaceWith(body); area.append(rawFold(raw)); }
      } });
    // Every series the running node follows, one row each, as poon series
    // followed gives them: a newcomer on the default sees "the built-in
    // reserve series" by name (poon's builtin, D170), not only a hash and
    // 1,024 pool rows. The GUI only lays out poon's answer
    // (GUI-GREEN-054).
    const followed = panel(ctx, { title: 'Followed series', about: 'Each series the running node follows: its name when it is built into poon, its id, whether its supply is fixed or can grow, and its pools, credits, units per credit and floors.', args: () => ['series', 'followed', ...where.flags()],
      onResult: (r, area) => {
        let o;
        try { o = r.code === 0 && parseJSON(r.out); } catch (_) { return; }
        const all = o && Array.isArray(o.series) ? o.series : null;
        const raw = area.querySelector('.result');
        if (!all || !raw) return;
        const body = all.length ? seriesTable(all) : el('p', { class: 'hint empty' }, 'The node follows no series. Write a node policy below, or Follow more.');
        raw.replaceWith(body); area.append(rawFold(raw));
      } });
    // A release made by the issuer reaches a node as a file (D166): poon
    // checks it, keeps it in node.json and the node follows the new
    // batch's credits. A file picked here goes to poon as its input (-).
    let picker = null;
    const addRelease = form(ctx, { title: 'Add a release', about: 'Gives the node a batch release of a series it follows. It is checked against the series and saved in the node policy, and the node then follows the new batch\'s credits. A release can never be taken back.',
      fields: [{ name: 'file', label: 'Release file', placeholder: 'a path on this machine, or pick one below', required: true }],
      args: v => ['batch', 'add', ...where.flags(), ...(v.file ? [v.file] : [])], submit: 'Add release', danger: true,
      onStart: j => picker.feed(j),
      onResult: (r, area) => { appliedNote(r, area); if (r.code === 0) { variable.reload(); status.reload(); } } });
    picker = pickFile(addRelease);
    const t = setInterval(showRunning, 3000);
    // poon doctor checks the policy, files, series, RPC and P2P in one go.
    // Its report is drawn as a checklist; the raw output stays one click away.
    const health = panel(ctx, { title: 'Health check', about: 'What a check of this node policy finds, with the fix for each problem. A fix the GUI can do has a button.',
      args: () => ['doctor', '-o', 'json', ...where.flags()],
      onResult: (r, area) => {
        let rep;
        try { rep = JSON.parse(r.out); } catch (_) { return; }
        const raw = area.querySelector('.result');
        if (raw) { raw.replaceWith(doctorReport(rep, ctx, { onFixed: () => { health.reload(); status.reload(); } })); area.append(rawFold(raw)); }
      } });
    const stop = mountAll(root, 'Node', 'Run the full node and see what it follows.', [health, { el: runSec, stop: () => { clearInterval(t); gone = true; if (unfollowLog) unfollowLog(); } }, followed, status, follows, variable, addRelease, follow, unfollow, reload, init]);
    return stop;
  },
};


export function variableTable(vs, cells) {
  return rowsTable(vs, cells, { headers: ['series', 'batches', 'next batch', 'credits', 'units', 'newest release'], cls: 'variable-series', more: 'variable-more', noun: 'series that grow' });
}

// followView draws poon follow's JSON: the follow rules as printed, and
// its pools folded under a count, drawn only when opened.
//
// Batches the running node did not follow (D427, G9-13) are named as poon
// printed them, above the rest: what a node follows through batches shares
// one budget, the 4,096 sections a node announces, which is fixed by the
// wire and so has no setting, floor or ceiling. The pools stay weighed.
export function followView(o) {
  const rest = { ...o };
  delete rest.pools;
  const skipped = Array.isArray(o.skipped) ? o.skipped : [];
  if (skipped.length) delete rest.skipped;
  const pools = el('details', { class: 'follow-pools' }, el('summary', {}, `${o.pools.length} ${o.pools.length === 1 ? 'pool' : 'pools'} followed`));
  pools.addEventListener('toggle', () => { if (pools.open && pools.children.length === 1) pools.append(render(o.pools)); });
  const note = skipped.length ? el('div', { class: 'next-step follow-skipped', role: 'status' },
    el('p', {}, `The running node did not follow ${skipped.length === 1 ? 'this batch' : `these ${skipped.length} batches`}: batches followed by number share one budget, the 4,096 sections a node can announce, which is fixed and has no setting. Their pools are still weighed. poon says why:`),
    el('ul', {}, ...skipped.map(t => el('li', {}, String(t))))) : null;
  return el('div', { class: 'result follow-view' }, note, render(rest), pools);
}

// seriesName is what poon's builtin field names a series by: the default
// reserve series (D170) or another series built into poon.
const BUILTIN_NAMES = {
  default: 'the built-in default series',
  testnet: 'the test network\'s series (coins worth nothing)',
  'testnet-quick': 'the quick test series (coins worth nothing)',
};
export const seriesName = x => BUILTIN_NAMES[x.builtin] || (x.builtin ? `built in: ${x.builtin}` : '');

// testnetNote follows a test node's set-up (poon init -testnet, D220).
// When poon says another node policy stays current, it offers to point
// these screens at the test node: Settings' Node policy becomes testnet.
// Nothing runs; the choice can be undone in Settings.
export function testnetNote(r, area, testnet, onUse) {
  if (!testnet || !r || r.code !== 0) return;
  const w = where.get();
  if (w.policy === 'testnet' || !/node -policy testnet/.test(r.out || '')) return;
  const btn = el('button', { type: 'button', class: 'use-testnet' }, 'Use the test node in these screens');
  const note = el('p', { class: 'next-step testnet-note' }, 'Another node policy is still current, so the screens still show that node. ', btn);
  btn.onclick = () => {
    where.set({ ...where.get(), policy: 'testnet' });
    note.replaceChildren('The screens now use the test node. Settings, Node policy, switches back.');
    if (onUse) onUse();
  };
  area.append(note);
}

// seriesTable is the Followed series panel's table, from poon series
// followed's JSON.
export function seriesTable(all) {
  const p = x => x.params || {};
  // poon's warning on a series (a witness ceiling not set, or above 4 MiB:
  // D171) goes in its own column, as printed.
  const cells = x => [seriesName(x), el('code', { class: 'hex', title: String(x.id) }, String(x.id).slice(0, 16) + '…'),
    ...[x.batches && x.batches.grows ? 'grows' : 'fixed', x.pools, x.batches ? x.batches.credits : '', p(x).supply_per_credit, `${p(x).min_entry_strength ?? 0} / ${p(x).min_layer_strength ?? 0}`].map(v => String(v ?? '')),
    x.warning ? el('span', { class: 'series-warning' }, String(x.warning)) : ''];
  return rowsTable(all, cells, { headers: ['name', 'series', 'supply', 'pools', 'credits', 'units per credit', 'entry / layer floor', 'warning'], cls: 'followed-series', more: 'followed-more', noun: 'series' });
}

// statusNotes draws poon status's release, open file limit (ORANGE-037)
// and port mapping as one line each, from the fields poon gives.
export function statusNotes(st, guiVersion = api.version) {
  const out = [];
  // The running node's release (W-10, D184) beside this GUI's (cli.Version,
  // GUI White S1). The versions are compared as strings only: a
  // difference is a plain note, never a judgement of what works.
  const rel = st.release;
  if (rel && typeof rel.version === 'string' && rel.version) {
    const same = !guiVersion || rel.version === guiVersion;
    out.push(el('p', same ? { class: 'hint node-release' } : { class: 'next-step node-release differs' },
      `The node runs v${rel.version}${rel.commit ? ` (${String(rel.commit).slice(0, 12)})` : ''}${same ? '.' : `; this GUI is v${guiVersion}. They are different releases, so a view may show or send what the other does not know.`}`));
  } else if (st.release !== undefined || st.series) {
    out.push(el('p', { class: 'hint node-release' }, 'The node did not report its release (an older node).'));
  }
  const fl = st.file_limit;
  if (fl && fl.known && fl.low) out.push(el('p', { class: 'next-step file-limit-low', role: 'alert' },
    `The open file limit is ${fl.soft}, below the ${fl.need} the followed pools need. Raise it (ulimit -n, or LimitNOFILE for a service) and restart the node.`));
  // The router port mapping (D182), as poon reports it; absent or off: no
  // line. A state that leaves peers unable to reach the node (failed,
  // not_public, and unconfirmed: mapped but the dial back did not arrive,
  // so poon removed it; GUI/Red R31B) is an alert; poon's own state and
  // error words are kept.
  const pm = st.port_map;
  if (pm && pm.mode && pm.mode !== 'off') {
    const bad = pm.state === 'failed' || pm.state === 'not_public' || pm.state === 'unconfirmed';
    out.push(el('p', bad ? { class: 'next-step port-map', role: 'alert' } : { class: 'hint port-map' },
      `Port mapping (${pm.mode}): ${String(pm.state || '?').replace(/_/g, ' ')}${pm.method ? ` via ${pm.method}` : ''}${pm.external ? `, the router reports ${pm.external}` : ''}${pm.advertised ? `, offered to peers as ${pm.advertised}` : ''}${pm.lease_seconds ? `, lease ${age(pm.lease_seconds)}` : ''}${pm.error ? `. ${pm.error}` : ''}.`));
  }
  return out;
}

// age says a number of seconds as the largest whole unit.
function age(s) {
  for (const [u, n] of [['day', 86400], ['hour', 3600], ['minute', 60]]) if (s >= n) { const k = Math.floor(s / n); return `${k} ${u}${k === 1 ? '' : 's'}`; }
  return `${s} second${s === 1 ? '' : 's'}`;
}

// totalsTable is the Followed pools panel's table, from poon status's
// series[]: one row per series, with its name when it is built into poon.
export function totalsTable(rows) {
  const cells = x => [seriesName(x), el('code', { class: 'hex', title: String(x.series) }, String(x.series).slice(0, 16) + '…'), String(x.pending ?? '')];
  return rowsTable(rows, cells, { headers: ['name', 'series', 'pending'], cls: 'series-totals', more: 'totals-more', noun: 'series' });
}

