// Getting started: the first steps to a running node with a wallet, each a
// button that does the step (the owner, R41: the GUI hides commands; the
// terminal is for what the screens cannot reasonably do). Every button runs
// one poon command, the line shown under the step when Settings shows
// commands, with the -root and -policy from Settings, so it acts on the same
// node policy as the views. Which steps are done comes from poon doctor's
// own checks (policy, rpc), never a guess here.
import { el, cmdLine, runJob } from './views.js';
import * as api from './api.js';
import * as where from './where.js';
import { walletArgs } from './views/wallet.js';
import { testnetNote } from './views/node.js';
import * as network from './network.js';

// nodeJob is the node this GUI runs, if one is running.
async function nodeJob() {
  const js = await api.jobs().catch(() => []);
  return js.slice().reverse().find(j => !j.done && j.args[0] === 'node');
}

export const startView = {
  id: 'start',
  title: 'Getting started',
  mount(root, ctx) {
    let gone = false;
    const w = () => where.flags();
    const list = el('ol', { class: 'steps' });
    const marks = {};
    // Each step's command line, set again on every refresh, so a change of
    // node policy (a test node chosen) shows at once.
    const lines = [];
    const line = args => { const l = cmdLine(args(), ctx); lines.push([l, args]); return l; };

    // step adds one step: a title, what it does, its buttons and links, and
    // the area its command's output shows in.
    const step = (key, title, text, actions, args) => {
      const area = el('div', { class: 'area' });
      const done = el('span', { class: 'pill pill-ok step-done', hidden: true }, 'done');
      marks[key] = done;
      const li = el('li', { class: `step step-${key}` },
        el('h2', {}, title, ' ', done), el('p', {}, text),
        el('div', { class: 'actions step-actions' }, ...actions(area)), area,
        ...(args ? [line(args)] : []));
      list.append(li);
      return { li, area };
    };
    const button = (label, onclick, cls = 'primary') => el('button', { type: 'button', class: cls, onclick }, label);
    const link = (href, label) => el('a', { href, class: 'step-view' }, label);
    // run runs a step's command in its area, then reads the steps' state again.
    const run = (args, area, opts) => runJob(args, area, { lazy: true, ...opts }).then(() => { if (!gone) refresh(); });

    const initArgs = () => ['init', ...w()];
    const testArgs = () => ['init', ...w(), '-testnet'];
    // A test node (D219, D221) follows the test network, whose coins are
    // worth nothing, on its own ports and node policy. When another
    // policy stays current, testnetNote offers to point the screens at it.
    const runTest = area => runJob(testArgs(), area, { lazy: true }).then(r => { if (gone) return; testnetNote(r, area, true, () => { if (!gone) refresh(); }); refresh(); });
    // realNote is testnetNote's reverse (GUI-038): when Set up this node
    // made a real node policy current in place of a test one, the screens
    // now act on the real network, and the page says so.
    const runReal = async area => {
      const before = network.current();
      const r = await runJob(initArgs(), area, { lazy: true });
      if (gone) return;
      if (r && r.code === 0 && before === 'test' && (await network.refresh()) === 'real' && !gone) {
        area.append(el('p', { class: 'next-step real-note', role: 'status' }, 'The screens now use the real network: its coins are real. The test node is still there: Settings, Node policy testnet, switches to it.'));
      }
      refresh();
    };
    step('policy', 'Set up this node',
      'Writes a node policy: the node\'s settings and what it follows. Set up this node joins the real network. Set up a test node joins the test network instead, to try everything with coins that are worth nothing.',
      area => [button('Set up this node', () => runReal(area)), ' ', button('Set up a test node', () => runTest(area), 'test-node'), ' ', link('#/node', 'More options (peers, ports) on the Node screen')], initArgs);

    const nodeArgs = () => ['node', ...w()];
    let startBtn;
    step('node', 'Start the node',
      'Runs the full node inside this GUI until you stop it or close the GUI. Its output and Stop node are on the Node screen.',
      area => [startBtn = button('Start the node', async () => {
        startBtn.disabled = true;
        try { await api.start(nodeArgs()); } catch (e) { area.replaceChildren(el('p', { class: 'run-status bad' }, e.message)); startBtn.disabled = false; return; }
        area.replaceChildren(el('p', { class: 'run-status ok node-starting' }, 'The node is starting. ', link('#/node', 'See it on the Node screen'), '.'));
        setTimeout(() => { if (!gone) refresh(); }, 2000);
      }), ' ', link('#/node', 'Open the Node screen')], nodeArgs);

    const createArgs = () => ['wallet', 'create', ...w(), ...walletArgs()];
    step('wallet', 'Make a wallet',
      'Makes a wallet from a new seed, sealed under a passphrase you type in the masked field that appears. Then back up its seed: Show the seed on the Wallet screen.',
      area => [button('Make a wallet', () => run(createArgs(), area)), ' ', link('#/wallet', 'Open the Wallet screen')], createArgs);

    const addrArgs = () => ['wallet', 'address', ...w(), ...walletArgs()];
    step('address', 'Get an address to be paid at',
      'Gives out a fresh address of your wallet. Send it to whoever pays you; a new one for each payment keeps them apart.',
      area => [button('Give out an address', () => run(addrArgs(), area)), ' ', link('#/wallet', 'Request a payment or pay on the Wallet screen')], addrArgs);

    const grindArgs = () => ['grind', 'start', ...w(), 'tip'];
    step('grind', 'Help secure the history',
      'Starts a job in the running node that adds proof of work to each pool\'s newest entry, with the CPU or a GPU. The Work screen shows it, stops it and schedules jobs.',
      area => [button('Start grinding', () => run(grindArgs(), area), ''), ' ', link('#/work', 'Open the Work screen')], grindArgs);

    step('history', 'Look around',
      'See what your node holds: its pools, every entry, transaction and address, by clicking.',
      () => [link('#/history', 'Open the History'), ' ', link('#/watch', 'Watch it live')]);

    const demoArgs = () => ['demo', '-quiet'];
    step('demo', 'Try it without a node',
      'Runs a few full nodes inside this program through a payment, a double spend and its resolution. It touches no files.',
      area => [button('Run the demo', () => run(demoArgs(), area), '')], demoArgs);

    step('terminal', 'Use the terminal',
      'Everything here is also a command. The terminal runs them as a shell would, for what the screens do not cover. Settings can show the command behind each button.',
      () => [button('Open the terminal', () => ctx.openInTerminal('version'), ''), ' ', link('#/settings', 'Settings')]);

    // refresh marks the steps poon doctor says are done: a node policy
    // (policy ok or warn) and a node answering (rpc ok). A node this GUI
    // runs keeps Start the node off.
    const refresh = async () => {
      for (const [l, args] of lines) l.set(args());
      const [r, j] = await Promise.all([api.run(['doctor', '-o', 'json', ...w()]).catch(() => null), nodeJob()]);
      if (gone) return;
      let rep = null;
      try { rep = r && JSON.parse(r.out); } catch (_) { rep = null; }
      const check = n => rep && Array.isArray(rep.checks) ? rep.checks.find(c => c.name === n) : null;
      const pol = check('policy');
      marks.policy.hidden = !(pol && (pol.result === 'ok' || pol.result === 'warn'));
      const rpc = check('rpc');
      marks.node.hidden = !(rpc && rpc.result === 'ok');
      startBtn.disabled = !!j || !marks.node.hidden;
    };
    refresh();

    root.append(el('h1', {}, 'Getting started'),
      el('p', { class: 'hint' }, 'A few steps to a running node with a wallet. Each button does its step; there is nothing to type.'),
      list);
    return () => { gone = true; };
  },
};
