// Which network the screens act on: the test network, whose coins are
// worth nothing, or the real one (GUI-038). The answer is poon's own: the
// node policy the screens use (Settings' -root and -policy, or poon's
// current policy) as poon policy export -network prints it: test when
// every series is a test series (the built-in testnet series, the quick
// test series, or one made with poon series new -testnet), real when any
// is not (D229). It reads the policy file, so it answers with no node
// running.
import * as api from './api.js';
import * as where from './where.js';

const listeners = [];
let known = '';
let asked = 0;
let timedOut = false;

// READ_WAIT is how long a read of the network may take, in ms.
export let READ_WAIT = 10000;
// setReadWait changes it, for a test.
export const setReadWait = ms => { READ_WAIT = ms; };

// networkOf returns 'test', 'real', or '' (no policy, or not readable)
// from poon policy export -network's JSON, {"network": "test"}, "real" or
// "none": poon decides it (D229) and the GUI only shows it (ORANGE-032 P3,
// GB-16, GC-10, D552).
export function networkOf(o) {
  const n = o && o.network;
  return n === 'test' || n === 'real' ? n : '';
}

// current is the last answer: 'test', 'real', or ''.
export const current = () => known;

// latest is the newest read: a read another one overtook answers with it.
let latest = null;

// refresh asks poon again, and tells every listener when the answer
// changes. Only the newest of overlapping asks counts, and every ask
// answers with it: a read overtaken by a newer one (a focus, a Settings
// change or a job's read started while Pay's ran) waits for the newest and
// returns its answer, never the old one (GUI-041).
export function refresh() {
  const n = ++asked;
  latest = read(n);
  return latest;
}

async function read(n) {
  let net = '';
  let late = false;
  try {
    // A read that never answers must not leave a money form locked: after
    // READ_WAIT the network is unknown: the badge hides, and a money
    // confirm says it could not be read (GUI/Red note, #442).
    // The request is aborted then, so a poon that never answers does not
    // keep one of the browser's six connections to poon-gui (ORANGE-031).
    const ctl = new AbortController();
    const timer = setTimeout(() => { late = true; ctl.abort(); }, READ_WAIT);
    const r = await api.run(['policy', 'export', '-network', ...where.flags()], { signal: ctl.signal }).finally(() => clearTimeout(timer));
    if (r.code === 0) net = networkOf(JSON.parse(r.out));
  } catch (_) { /* no answer: unknown */ }
  if (n !== asked) return latest;
  const before = known;
  known = net;
  timedOut = late;
  if (net !== before) for (const fn of listeners) fn(net, before);
  return net;
}

export function onChange(fn) { listeners.push(fn); }

// LABEL is the header badge's text; LINE is the line a confirm adds.
export const LABEL = { test: 'Test network: coins are worth nothing', real: 'Real network' };
export const LINE = { test: 'On the test network: these coins are worth nothing.', real: 'On the real network.' };

// confirmText adds the network line to a confirm's question, once poon
// has answered; with no answer the question is as it was.
export const confirmText = q => (LINE[known] ? `${LINE[known]}\n\n${q}` : timedOut ? `${UNKNOWN}\n\n${q}` : q);
// UNKNOWN is the confirm's line when poon gave no answer in time.
export const UNKNOWN = 'Which network this acts on could not be read.';

// after reads the network again once a job that can change the node
// policy ends: poon init and poon policy (use, import, and the rest).
export function after(args) {
  if (Array.isArray(args) && (args.includes('init') || args.includes('policy'))) refresh();
}

where.onChange(() => refresh());
// Another tab or a shell may change the node policy (GUI-039): read it
// again when this page is shown or focused.
// Coming back to a tab fires both events at once, and each asked poon (a
// policy with 4,096 series prints 2.3 MB, 0.3 s of poon): while a read
// they started is under way, the second event shares it (ORANGE-030).
let shown = null;
const soon = () => { if (!shown) shown = refresh().finally(() => { shown = null; }); return shown; };
if (typeof document !== 'undefined') {
  document.addEventListener('visibilitychange', () => { if (!document.hidden) soon(); });
  window.addEventListener('focus', soon);
}
