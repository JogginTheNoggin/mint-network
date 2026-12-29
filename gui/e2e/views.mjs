// End-to-end check of the GUI's views in a real browser: each runs its
// poon command and renders the output; forms build the command they show.
//
//   node gui/e2e/views.mjs PATH/TO/poon-gui [SCREENSHOT_DIR]
import { join } from 'node:path';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { randomBytes } from 'node:crypto';
import { spawnSync } from 'node:child_process';
import assert from 'node:assert/strict';
import { launch, nodeStopped } from './lib.mjs';

const bin = process.argv[2];
const shots = process.argv[3];
const { home, page, errors, close } = await launch(bin);
const shot = async name => { if (shots) await page.screenshot({ path: join(shots, `${name}.png`), fullPage: true }); };
const section = title => page.locator('section.panel', { has: page.locator('h2', { hasText: title }) }).first();
const fill = async (sec, label, value) => sec.locator('label', { hasText: label }).first().locator('input, select').fill(value);

try {
  // Settings: the views' -root flag, shown in the header.
  await page.click('nav a[data-id=settings]');
  await page.locator('label', { hasText: 'Root' }).locator('input').fill(home);
  await page.click('button:has-text("Save")');
  await page.locator('#where', { hasText: `-root ${home}` }).waitFor();

  // Node: write a policy with the form; its preview is the command run.
  await page.click('nav a[data-id=node]');
  const init = section('Write a node policy');
  await init.locator('label', { hasText: 'worked example' }).locator('input').check();
  await fill(init, 'RPC address', '127.0.0.1:0');
  await fill(init, 'P2P address', 'off');
  // With no series poon follows the built-in reserve series; these say
  // otherwise (D170).
  await init.locator('input[name=noSeries]').check();
  await init.locator('input[name=anyCeiling]').check();
  assert.equal(await init.locator('.cmd code').innerText(), `poon init -root ${home} -example -listen 127.0.0.1:0 -p2p off -no-series -any-ceiling`);
  await init.locator('input[name=noSeries]').uncheck();
  await init.locator('input[name=anyCeiling]').uncheck();
  // Port mapping is opt-in (D182): off by default, -port-map once chosen,
  // with the privacy cost said beside it.
  await init.locator('select[name=portMap]').selectOption('auto');
  assert.match(await init.locator('.cmd code').innerText(), / -p2p off -port-map auto$/);
  assert.match(await init.innerText(), /peers learn this network's public IP address/);
  await init.locator('select[name=portMap]').selectOption('');
  assert.equal(await init.locator('.cmd code').innerText(), `poon init -root ${home} -example -listen 127.0.0.1:0 -p2p off`);
  // A test node (D219, D221): its quick series choice shows only with it.
  assert.equal(await init.locator('input[name=quick]').isVisible(), false);
  await init.locator('input[name=testnet]').check();
  await init.locator('input[name=quick]').check();
  assert.match(await init.locator('.cmd code').innerText(), / -testnet -quick$/);
  await init.locator('input[name=testnet]').uncheck();
  assert.doesNotMatch(await init.locator('.cmd code').innerText(), /-testnet|-quick/, 'no -quick without -testnet');
  await init.locator('button[type=submit]').click();
  await init.locator('.result', { hasText: '1 series' }).waitFor();

  // Getting started sets up a test node beside it. The policy just written
  // stays current, so the screens offer to switch to the test node.
  await page.click('nav a[data-id=start]');
  const polStep = page.locator('.steps li.step-policy');
  await polStep.getByRole('button', { name: 'Set up a test node' }).click();
  await polStep.locator('.result, .live-out', { hasText: 'built-in testnet series' }).first().waitFor();
  await polStep.locator('.testnet-note button', { hasText: 'Use the test node in these screens' }).click();
  await page.locator('#where', { hasText: '-policy testnet' }).waitFor();
  await page.locator('.steps li.step-node .cmd code', { hasText: `poon node -root ${home} -policy testnet` }).waitFor();
  // The Wallet's key fields suggest the series' key options (D217), once
  // one is focused, each with the number -alg takes: here the test network's series, the only
  // one the test node follows.
  await page.click('nav a[data-id=wallet]');
  await page.locator('input[list=crypto-algs]').first().focus();
  await page.waitForFunction(() => [...document.querySelectorAll('#crypto-algs option')].some(o => o.label === '1: ml-dsa-65 (quantum-safe)'));
  assert.equal(await page.locator('#crypto-algs option').first().getAttribute('label'), '0: ed25519');
  await page.click('nav a[data-id=settings]');
  await page.locator('label', { hasText: 'Node policy' }).locator('input').fill('');
  await page.click('button:has-text("Save")');
  await page.locator('#where', { hasText: '-policy testnet' }).waitFor({ state: 'detached' }).catch(() => {});
  assert.doesNotMatch(await page.locator('#where').innerText(), /-policy testnet/);
  await page.click('nav a[data-id=node]');

  // Start the node and see what it follows. There is no -reverify box:
  // pool snapshots go with CO-12d (D612 G25).
  const runNode = section('Run the node');
  assert.equal(await runNode.locator('input[name=reverify]').count(), 0, 'no -reverify box');
  assert.doesNotMatch(await runNode.locator('.cmd code').innerText(), /-reverify/);
  await page.click('button:has-text("Start node")');
  await page.locator('.live-out', { hasText: 'rpc: listening' }).waitFor();
  const pools = section('Followed pools');
  for (let i = 0; !(await pools.locator('.node-release').count()); i++) {
    assert.ok(i < 40, 'status never rendered');
    await pools.locator('button:has-text("Refresh")').click();
    await page.waitForTimeout(250);
  }
  await shot('node');
  // The 5 s refresh runs plain poon status: no -counts, and no pool-wide
  // notes (entry cache, snapshots, replay) (G25). No Each pool panel: each
  // pool's numbers are on the Pools view.
  assert.match(await pools.locator('.cmd code').innerText(), /^poon status -root /);
  assert.doesNotMatch(await pools.locator('.cmd code').innerText(), /-counts/);
  for (const c of ['entry-cache', 'snapshots', 'replay', 'reverify']) assert.equal(await pools.locator(`.${c}`).count(), 0, `no ${c} note`);
  assert.equal(await page.locator('section.panel h2', { hasText: /^Each pool$/ }).count(), 0, 'no Each pool panel');
  // The live table: one row for the example's series, which is not built
  // into poon, so it has no name (D179).
  await pools.locator('table.series-totals tbody tr').first().waitFor({ timeout: 10000 });
  assert.match(await pools.locator('table.series-totals tbody tr').first().innerText(), /^\t1e2e2c6a74[0-9a-f]{6}…\t\d+$/);
  // The series rows poon prints (series[]: series, builtin, pending).
  const tot = await page.evaluate(async () => {
    const m = await import(new URL('views/node.js', location.href).href);
    const t = m.totalsTable([{ series: '1e2e2c6a74' + '0'.repeat(54), pending: 3 }]);
    return [[...t.querySelectorAll('thead th')].map(h => h.textContent), [...t.querySelectorAll('tbody tr')].map(r => [...r.children].map(c => c.textContent))];
  });
  assert.deepEqual(tot[0], ['name', 'series', 'pending']);
  assert.deepEqual(tot[1], [['', '1e2e2c6a74000000…', '3']]);
  // The follow list shows its rules, and its pools folded under a count,
  // drawn when opened (GUI-GREEN-056).
  const fol = section('What the node follows');
  const folPools = fol.locator('details.follow-pools');
  // The panel first ran before the policy was written; run it again.
  await fol.locator('.panel-head button').click();
  await folPools.waitFor();
  assert.match(await folPools.locator('summary').innerText(), /^\d+ pools? followed$/);
  assert.equal(await folPools.locator('table').count(), 0, 'the pools are not drawn until opened');
  await folPools.locator('summary').click();
  await folPools.locator('table.data tbody tr').first().waitFor();
  assert.equal(await pools.locator('.file-limit-low').count(), 0, 'no file limit alert when the limit is high enough');
  // The node's release beside the GUI's (D184, GUI White S1): the same
  // binary here, so a plain line; another release is a note; an older
  // node that reports none is said so.
  await pools.locator('.node-release:not(.differs)', { hasText: /^The node runs v\S+/ }).waitFor();
  const relv = await page.evaluate(async () => {
    const m = await import(new URL('views/node.js', location.href).href);
    const t = (st, v) => m.statusNotes(st, v).filter(p => p.classList.contains('node-release')).map(p => [p.className, p.textContent]);
    return [
      t({ series: [], release: { version: '0.1.0-alpha.2', commit: 'abcdef0123456789' } }, '0.1.0-alpha.1'),
      t({ series: [] }, '0.1.0-alpha.1'),
    ];
  });
  assert.deepEqual(relv[0], [['next-step node-release differs', 'The node runs v0.1.0-alpha.2 (abcdef012345); this GUI is v0.1.0-alpha.1. They are different releases, so a view may show or send what the other does not know.']]);
  assert.deepEqual(relv[1], [['hint node-release', 'The node did not report its release (an older node).']]);
  // The port mapping line (D182): a failure is an alert with poon's error;
  // off draws nothing.
  const pmv = await page.evaluate(async () => {
    const m = await import(new URL('views/node.js', location.href).href);
    const t = pm => m.statusNotes({ port_map: pm }).filter(p => p.classList.contains('port-map')).map(p => [p.getAttribute('role'), p.textContent]);
    return [t({ mode: 'off', state: 'off' }), t({ mode: 'auto', state: 'failed', error: 'no gateway answered' }), t({ mode: 'upnp', state: 'advertised', method: 'upnp', external: '198.51.100.4:7733', advertised: '198.51.100.4:7733', lease_seconds: 3600 }), t({ mode: 'auto', state: 'unconfirmed', method: 'pcp', external: '198.51.100.4:7733', error: 'dial timed out' })];
  });
  assert.deepEqual(pmv[0], []);
  assert.deepEqual(pmv[1], [['alert', 'Port mapping (auto): failed. no gateway answered.']]);
  assert.deepEqual(pmv[2], [[null, 'Port mapping (upnp): advertised via upnp, the router reports 198.51.100.4:7733, offered to peers as 198.51.100.4:7733, lease 1 hour.']]);
  // Unconfirmed (mapped, the dial back did not arrive, removed) leaves
  // peers unable to reach the node too, so it is an alert (GUI/Red R31B).
  assert.deepEqual(pmv[3], [['alert', 'Port mapping (auto): unconfirmed via pcp, the router reports 198.51.100.4:7733. dial timed out.']]);
  // Followed series: one row for the worked example's series, which is
  // not built into poon, so it has no name (GUI-GREEN-054).
  const fs = section('Followed series');
  await fs.locator('button:has-text("Refresh")').click();
  await fs.locator('table.followed-series tbody tr').first().waitFor();
  assert.match(await fs.locator('table.followed-series tbody tr').first().innerText(), /^\t[0-9a-f]{16}…\tfixed\t/);
  // Its warning column has poon's ceiling warning, as a warning only.
  await fs.locator('table.followed-series tbody tr .series-warning', { hasText: 'no witness ceiling' }).first().waitFor();
  // Follow more offers Replace (poon follow -replace) only once a series is
  // named, as poon takes it only with -series.
  const more = section('Follow more');
  const replace = more.locator('label', { hasText: 'Replace what the series follows' });
  assert.ok(!(await replace.isVisible()), 'Replace is hidden without a series');
  await fill(more, 'Series id', 'abc');
  await replace.locator('input').check();
  assert.match(await more.locator('.cmd code').innerText(), / -series abc -replace$/);
  await fill(more, 'Series id', '');
  assert.ok(!(await replace.isVisible()), 'Replace hides again with the series');
  assert.doesNotMatch(await more.locator('.cmd code').innerText(), /-replace/);
  // G9-12: a batch is followed whole, by its number (poon follow -batch).
  await fill(more, 'Series id', 'abc');
  await replace.locator('input').uncheck();
  await fill(more, 'Batches', '2 3');
  assert.match(await more.locator('.cmd code').innerText(), / -series abc -batch 2 -batch 3$/);
  await fill(more, 'Batches', '');
  await fill(more, 'Series id', '');
  const less = section('Follow less');
  await fill(less, 'Batches', '4');
  assert.match(await less.locator('.cmd code').innerText(), / -batch 4$/);
  await fill(less, 'Batches', '');
  // poon submit: an entry or layer made elsewhere, by its hex.
  await page.click('nav a[data-id=pools]');
  // poon pools prints every pool, so the view's pool list runs only when
  // Show is pressed (GUI-GREEN-057).
  const plist = page.locator('#main section.panel', { has: page.locator('h2', { hasText: 'Followed pools' }) });
  await plist.locator('.not-run').waitFor();
  await plist.locator('.panel-head button', { hasText: 'Show' }).click();
  await plist.locator('table.data tbody tr').first().waitFor();
  // GUI-021: a file named - is read from what is pasted, to its end (here
  // Import peers, poon peers import -). Stop is Ctrl-C and sends nothing:
  // poon fails on the stopped read, before it reads anything. "Send and
  // end input" is Ctrl-D: poon reads the paste and acts on it (here,
  // refuses "zz").
  await page.click('nav a[data-id=peers]');
  const submit = section('Import peers');
  await submit.locator('input[name=file]').fill('-');
  assert.equal(await submit.locator('.cmd code').first().innerText(), `poon peers import -root ${home} -json -`);
  const submitRun = async () => {
    await submit.locator('button[type=submit]').first().click();
    const ask = submit.locator('form.ask');
    await ask.locator('input').waitFor();
    assert.equal(await ask.locator('input').getAttribute('type'), 'text', 'a paste is not a secret');
    assert.ok(await ask.locator('button.end-input').isVisible(), 'the paste can be ended');
    return ask;
  };
  let paste = await submitRun();
  await paste.locator('input').fill('abcd');
  await paste.locator('button[type=submit]').click();
  await paste.locator('input').waitFor(); // poon reads on, for more
  await submit.locator('.run-bar button', { hasText: 'Stop' }).click();
  await submit.locator('.run-status.bad').waitFor({ timeout: 10000 });
  const stopped = await submit.locator('.area').first().innerText();
  assert.match(stopped, /cut off/, 'Stop fails the read');
  assert.doesNotMatch(stopped, /not a peer file/, 'nothing pasted before Stop was read');
  paste = await submitRun();
  await paste.locator('input').fill('zz');
  await paste.locator('button.end-input').click();
  await submit.locator('.run-status.bad').waitFor({ timeout: 10000 });
  assert.match(await submit.locator('.area').first().innerText(), /not a peer file/, 'the ended paste reached poon');
  await page.click('nav a[data-id=pools]');
  const build = section('Build an entry');
  // Build takes a serial in place of a pool, and device and threads for its
  // layer, but no for (W-77, D614: poon build drops -for). Add a layer
  // keeps poon grind's device, threads and for (GUI-GREEN-041).
  await build.locator('input[name=serial]').fill('5');
  await build.locator('input[name=work]').fill('auto');
  await build.locator('input[name=device]').fill('cpu');
  await build.locator('input[name=threads]').fill('2');
  assert.equal(await build.locator('input[name=for]').count(), 0, 'Build an entry has no for field');
  assert.equal(await build.locator('.cmd code').innerText(), `poon build -root ${home} -serial 5 -work auto -device cpu -threads 2`);
  const layer = section('Add a layer');
  await layer.locator('input[name=start]').fill('7');
  await layer.locator('input[name=device]').fill('cpu');
  assert.equal(await layer.locator('.cmd code').innerText(), `poon work -root ${home} -device cpu -start 7`);
  assert.equal(await build.locator('input[name=parent]').count(), 0, 'Build an entry takes no previous entry');
  // A rival claim built to grind (D161).
  const rival = section('Build a rival claim');
  await rival.locator('input[name=serial]').fill('5');
  await rival.locator('input[name=parent]').fill('before-claim');
  await rival.locator('input[name=work]').fill('64');
  assert.equal(await rival.locator('.cmd code').innerText(), `poon claim -root ${home} -seed-file - -serial 5 -parent before-claim -work 64`);
  // GUI-026: a required field left empty runs nothing. Without Previous pool entry,
  // poon claim would submit the claim to the node and its peers, not build
  // it. The browser refuses the empty field; with its check off, the form
  // refuses it itself. Neither starts a job or asks for the seed.
  await rival.locator('input[name=parent]').fill('');
  assert.equal(await rival.locator('input[name=parent]').getAttribute('required'), '', 'Previous pool entry is required');
  // and says so in its label before anything is run (GUI-GREEN-050).
  const after = loc => loc.evaluate(s => getComputedStyle(s, '::after').content);
  assert.equal(await after(rival.locator('label:has(input[name=parent]) > span')), '" (required)"', 'a required field is marked');
  assert.equal(await after(rival.locator('label:has(input[name=work]) > span')), 'none', 'an optional one is not');
  const claims = () => page.evaluate(async () => (await (await fetch('/api/jobs')).json()).filter(j => j.args[0] === 'claim').length);
  await rival.locator('button[type=submit]').click();
  assert.ok(await rival.locator('input[name=parent]').evaluate(i => i.matches(':invalid')), 'the browser holds the empty Previous pool entry');
  await rival.locator('form.fields').evaluate(f => { f.noValidate = true; f.requestSubmit(); });
  assert.match(await rival.locator('.area .missing').innerText(), /^Nothing was run: fill in Previous pool entry\.$/);
  await page.waitForTimeout(300);
  assert.equal(await claims(), 0, 'no claim job ran');
  assert.equal(await rival.locator('form.ask').count(), 0, 'no seed was asked for');
  // A field required only in another form is not required where it is
  // optional: Add a layer takes a pool or a serial.
  assert.equal(await section('Add a layer').locator('input[name=serial]').getAttribute('required'), null, 'a serial is optional on Add a layer');
  await page.click('nav a[data-id=node]');

  // Wallet: create one; the passphrase prompt is a masked field.
  await page.click('nav a[data-id=wallet]');
  const create = section('Create or restore a wallet');
  // Restoring never puts the seed on the command line: poon asks for it.
  const restore = create.locator('label', { hasText: 'Restore from a seed' }).locator('input');
  await restore.check();
  assert.match(await create.locator('.cmd code').innerText(), / -restore -$/);
  await restore.uncheck();
  await create.locator('button[type=submit]').click();
  const ask = create.locator('form.ask input');
  await ask.waitFor();
  assert.equal(await ask.getAttribute('type'), 'password');
  // While it waits, the form runs no second job (GUI-012): the button is
  // off, a submit by other means is dropped, and the prompt stays.
  assert.ok(await create.locator('.actions button[type=submit]').isDisabled(), 'the form button is off while its job runs');
  for (let i = 0; i < 6; i++) await create.locator('form.fields').evaluate(f => f.requestSubmit());
  const waiting = await page.evaluate(async () => (await (await fetch('/api/jobs')).json()).filter(j => !j.done && j.args[0] === 'wallet').length);
  assert.equal(waiting, 1, 'one wallet job, not one per press');
  // poon asks for a new passphrase twice (GUI-020), each in the masked
  // field.
  for (const n of [1, 2]) {
    await create.locator(`form.ask:not([hidden]) input`).waitFor();
    await ask.fill('views-secret');
    await ask.press('Enter');
    if (n === 1) await create.locator('.result, pre', { hasText: 'new passphrase again' }).first().waitFor();
  }
  await create.locator('.run-status.ok').waitFor();
  const addrs = section('Addresses');
  await addrs.locator('button[type=submit]').click();
  // Answer the passphrase prompt if the command asks for one.
  await addrs.locator('form.ask:not([hidden]) input, .run-status.ok, .run-status.bad').first().waitFor();
  if (await addrs.locator('form.ask:not([hidden]) input').count()) {
    await addrs.locator('form.ask input').fill('views-secret');
    await addrs.locator('form.ask input').press('Enter');
  }
  await addrs.locator('.run-status.ok').waitFor();
  await addrs.locator('.result table.data, .result dl.kv').first().waitFor();
  await shot('wallet');

  // Bounty market (GUI-GREEN-062): on a node with the market off, poon
  // refuses and Offers says how to turn it on; each form previews its
  // poon bounty line.
  await page.click('nav a[data-id=bounty]');
  // Off comes from poon status's bounty field (W-30), not the error text.
  await section('Offers').locator('.bounty-off', { hasText: /^The market is off on this node\. In Node policies, Set limits: bounty\.post on/ }).waitFor();
  // What to do reads before poon's own refusal (GUI-GREEN-068).
  assert.ok(await section('Offers').locator('.bounty-off').evaluate(n => { const e = n.parentElement.querySelector('.text-out.err'); return !e || !!(n.compareDocumentPosition(e) & Node.DOCUMENT_POSITION_FOLLOWING); }), 'the off note comes first');
  assert.equal(await section('Offers').locator('.cmd code').innerText(), `poon bounty list -root ${home}`);
  const bwork = section('Work an offer');
  await fill(bwork, 'Offer id', 'ab12');
  await fill(bwork, 'Pay to address', 'cd34');
  assert.equal(await bwork.locator('.cmd code').innerText(), `poon bounty work ab12 -root ${home} -to cd34`);
  // -max-strength (D202): work no offer stronger than this.
  await fill(bwork, 'Strongest offer (bits)', '30');
  assert.equal(await bwork.locator('.cmd code').innerText(), `poon bounty work ab12 -root ${home} -to cd34 -max-strength 30`);
  await fill(bwork, 'Strongest offer (bits)', '');
  // Strongest offer only narrows the ask, and a reload empties the
  // offers held from peers (GUI-GREEN-065).
  assert.match(await section('Ask peers for offers').innerText(), /can ask for fewer, never for more\. A reload \(a save in Set limits\) empties the offers held from peers/);
  await fill(section('Ask peers for offers'), 'Strongest offer (bits)', '24');
  assert.equal(await section('Ask peers for offers').locator('.cmd code').innerText(), `poon bounty list -root ${home} -ask -max-strength 24`);
  await fill(section('Ask peers for offers'), 'Strongest offer (bits)', '');
  await fill(section('Pay a claim'), 'Offer id', 'ab12');
  // No wallet file chosen in the Wallet view: poon's default, wallet.json.
  assert.equal(await section('Pay a claim').locator('.cmd code').innerText(), `poon bounty pay ab12 -root ${home}`);

  // Peers, policies and crypto render their commands' output.
  await page.click('nav a[data-id=peers]');
  await section('Peers').locator('.run-status').first().waitFor();
  // The timed panel leaves the book out (ORANGE-017); Find peers prints it.
  assert.equal(await section('Peers').locator('.cmd code').first().innerText(), `poon peers -root ${home} -counts`);
  // Claimed releases (D186, GUI White S3): "" is "not shared", and a
  // peer's release is said to be its own claim.
  const rn = await page.evaluate(async () => {
    const m = await import(new URL('views/peers.js', location.href).href);
    return [m.releaseNotes({ counts: { releases: { '': 2, '0.1.0-alpha.1': 3 } } }), m.releaseNotes({ peers: [{ addr: 'a', release: '0.1.0-alpha.1' }], counts: {} }), m.releaseNotes({ peers: [], counts: {} })].map(xs => xs.map(p => p.textContent));
  });
  assert.deepEqual(rn[0], ['Releases the connected peers claim: v0.1.0-alpha.1: 3 peers; not shared: 2 peers. Each is the peer\'s own claim.']);
  assert.match(rn[1][0], /its own claim, never checked/);
  assert.deepEqual(rn[2], []);
  // The peer book by hand, its filters, and peer export and import (D157).
  const addPeer = section('Add, remove, label or connect a peer');
  await fill(addPeer, 'Peer address', '1.0.0.9:7000');
  await addPeer.locator('input[name=label]').fill('friend box');
  assert.equal(await addPeer.locator('.cmd code').innerText(), `poon peer add -root ${home} -label 'friend box' 1.0.0.9:7000`);
  assert.ok(!(await addPeer.locator('label', { hasText: 'every unlisted address' }).isVisible()), 'Imported is for connect only');
  page.once('dialog', d => d.accept());
  await addPeer.locator('button[type=submit]').click();
  await addPeer.locator('.run-status.ok').waitFor();
  await addPeer.locator('select[name=action]').selectOption('connect');
  await fill(addPeer, 'Peer address', '');
  await addPeer.locator('label', { hasText: 'every unlisted address' }).locator('input').check();
  assert.equal(await addPeer.locator('.cmd code').innerText(), `poon peer connect -root ${home} -imported`);
  const find = section('Find peers');
  await fill(find, 'Label holds', 'friend');
  assert.equal(await find.locator('.cmd code').innerText(), `poon peers -root ${home} -label friend`);
  // The book states are boxes, as Watch's kinds are (GUI-GREEN-048).
  for (const c of ['unlisted', 'candidate']) await find.locator(`fieldset[data-flag=category] input[value=${c}]`).check();
  assert.equal(await find.locator('.cmd code').innerText(), `poon peers -root ${home} -category candidate,unlisted -label friend`);
  await find.locator('button[type=submit]').click();
  await find.locator('.result', { hasText: '1.0.0.9' }).waitFor();
  const trk = section('Tracking records');
  await trk.locator('label', { hasText: 'Only blocked' }).locator('input').check();
  assert.equal(await trk.locator('.cmd code').innerText(), `poon tracking -root ${home} -blocked`);
  const pexp = section('Export peers');
  const pfile = join(home, 'peers.json');
  await fill(pexp, 'To a file', pfile);
  await pexp.locator('button[type=submit]').click();
  await pexp.locator('.run-status.ok').waitFor();
  const pimp = section('Import peers');
  await fill(pimp, 'File', pfile);
  await pimp.locator('label', { hasText: 'address blocks too' }).locator('input').check();
  assert.equal(await pimp.locator('.cmd code').innerText(), `poon peers import -root ${home} -blocks -json ${pfile}`);
  await pimp.locator('button[type=submit]').click();
  await pimp.locator('.peers-plan', { hasText: 'already the same' }).waitFor();
  let pasked = '';
  page.once('dialog', d => { pasked = d.message(); d.accept(); });
  await pimp.locator('button.danger:has-text("Apply")').click();
  await pimp.locator('.area .area .peers-plan').waitFor();
  assert.match(pasked, /^Run poon peers import .* -apply -if-digest [0-9a-f]{64} /);
  // GUI-025: a file's blocks are read first, above the table and leading
  // it, however many addresses come with them; the notes count them.
  {
    const pf = JSON.parse(readFileSync(pfile, 'utf8'));
    const policies = pf.peers[0].policies;
    pf.peers = Array.from({ length: 600 }, (_, i) => ({ addr: `${20 + Math.floor(i / 250)}.${(i % 250) + 1}.7.9:7000`, policies }));
    pf.blocks = [{ addr: '198.51.100.20:7000', until: '2099-01-01T00:00:00Z' }];
    const big = join(home, 'big-peers.json');
    writeFileSync(big, JSON.stringify(pf));
    await fill(pimp, 'File', big);
    await pimp.locator('button[type=submit]').click();
    const plan = pimp.locator('.peers-plan', { hasText: 'Showing 500 of' });
    await plan.waitFor();
    assert.match(await plan.locator('.plan-blocks [role=alert]').innerText(), /^Read first: 1 block refuses addresses on this node: 198\.51\.100\.20:7000/, 'the block is read first');
    assert.equal(await plan.locator('tbody tr').first().getAttribute('class'), 'plan-block', 'the table starts with the block');
    {
      const notes = await plan.locator("p.hint").last().innerText();
      assert.match(notes, /^Once applied, .* takes them all out\. 1 block\. /, "poon's notes are sentences, and count the blocks");
      assert.equal(notes.split("1 block.").length, 2, "the blocks are counted once");
    }
  }
  await page.click('nav a[data-id=policies]');
  await section('Policies').locator('.result', { hasText: 'default' }).waitFor();
  // Export and import (D149): export every policy as printed, with Save as
  // file; export this one to a file; preview its import, then Apply.
  const exp = section('Export node policies');
  await exp.locator('select[name=scope]').selectOption('all');
  assert.equal(await exp.locator('.cmd code').innerText(), `poon policy export -all -root ${home}`);
  await exp.locator('button[type=submit]').click();
  await exp.locator('.run-status.ok').waitFor();
  const [dl] = await Promise.all([page.waitForEvent('download'), exp.locator('button.save-as').click()]);
  assert.equal(dl.suggestedFilename(), 'node-policies.json');
  const bundle = join(home, 'shared-policy.json');
  await exp.locator('select[name=scope]').selectOption('policy');
  await fill(exp, 'To a file', bundle);
  assert.equal(await exp.locator('.cmd code').innerText(), `poon policy export -root ${home} -out ${bundle}`);
  await exp.locator('button[type=submit]').click();
  await exp.locator('.result', { hasText: 'exported 1 node policy' }).waitFor();
  const imp = section('Import node policies');
  await fill(imp, 'File', bundle);
  assert.equal(await imp.locator('.cmd code').innerText(), `poon policy import -root ${home} -json ${bundle}`);
  // A plan that changes nothing has no digest (poon leaves it out, Source
  // R30), so there is nothing to apply and no Apply. The test blanks the
  // digest too, so this holds whichever poon prints.
  const noDigest = async route => {
    const res = await route.fetch();
    const body = (await res.text()).replace(/(\\"digest\\": *\\")[0-9a-f]{64}/g, '$1');
    await route.fulfill({ response: res, body });
  };
  await page.route('**/api/jobs/*/events*', noDigest);
  await imp.locator('button[type=submit]').click();
  await imp.locator('.nothing-to-apply', { hasText: 'Nothing to apply' }).waitFor();
  await page.unroute('**/api/jobs/*/events*', noDigest);
  assert.match(await imp.locator('.import-plan').innerText(), /already the same/);
  assert.equal(await imp.locator('button.danger:has-text("Apply")').count(), 0, 'no Apply when nothing changes');
  assert.equal(await imp.locator('.no-digest').count(), 0, 'nothing to apply is not the missing digest alert');
  // Files that each change one thing: A follows one issuer, B another
  // (and names a peer, a node setting left alone without -settings).
  mkdirSync(join(home, 'a'), { recursive: true });
  const fileA = join(home, 'a', 'shared-policy.json');
  const hA = randomBytes(32).toString('hex'), hB = randomBytes(32).toString('hex');
  const a0 = JSON.parse(readFileSync(bundle, 'utf8'));
  a0.policies[0].policy.follow = [...(a0.policies[0].policy.follow || []), { issuer: hA }];
  writeFileSync(fileA, JSON.stringify(a0, null, 2));
  // A file of every policy, renamed: each goes in under its own name, so
  // only -root is sent, and the plan says a new policy is made.
  const every = join(home, 'every-policy.json');
  writeFileSync(every, (await dl.path().then(f => readFileSync(f, 'utf8'))).replace('"name": "default"', '"name": "copy"').replace('"current": true', '"current": false'));
  await fill(imp, 'File', every);
  await imp.locator('label', { hasText: 'holds every saved policy' }).locator('input').check();
  assert.equal(await imp.locator('.cmd code').innerText(), `poon policy import -root ${home} -json ${every}`);
  await imp.locator('button[type=submit]').click();
  await imp.locator('.import-plan', { hasText: 'A new node policy.' }).waitFor();
  // The worked example's series sets no witness ceiling, so the new
  // policy's plan warns first, with poon's reason (D171). Apply stays.
  assert.match(await imp.locator('.import-plan .plan-unbounded').innerText(), /1e2e2c6a: the series sets no witness ceiling/);
  page.once('dialog', d => d.accept());
  await imp.locator('button.danger:has-text("Apply")').click();
  await imp.locator('.area .area .import-plan', { hasText: 'Saved.' }).waitFor();
  await section('Policies').locator('button:has-text("Refresh")').click();
  await section('Policies').locator('.result', { hasText: 'copy' }).waitFor();
  // A file picked in the browser is sent on poon's input: FILE is -.
  await imp.locator('label', { hasText: 'holds every saved policy' }).locator('input').uncheck();
  await imp.locator('input[type=file]').setInputFiles(fileA);
  await imp.locator('.cmd code', { hasText: / -json -$/ }).waitFor();
  assert.equal(await imp.locator('.cmd code').innerText(), `poon policy import -root ${home} -json -`);
  await imp.locator('button[type=submit]').click();
  await imp.locator('.import-plan', { hasText: 'Nothing changed yet' }).waitFor();
  // GUI-023: Apply runs what was previewed, and only that. Picking
  // another file, or changing an option, after a preview takes Apply
  // away, and Apply sends the text that was previewed.
  const peer = '203.0.113.7:7000';
  const fileB = join(home, 'with-peer.json');
  const b = JSON.parse(readFileSync(bundle, 'utf8'));
  b.policies[0].policy.p2p = { ...(b.policies[0].policy.p2p || {}), peers: [peer] };
  b.policies[0].policy.follow = [...(b.policies[0].policy.follow || []), { issuer: hB }];
  writeFileSync(fileB, JSON.stringify(b, null, 2));
  const applyBtn = imp.locator('button.danger:has-text("Apply")');
  assert.equal(await applyBtn.count(), 1, 'Apply offered for the previewed file');
  await imp.locator('input[type=file]').setInputFiles(fileB);
  assert.equal(await applyBtn.count(), 0, 'picking another file takes Apply away');
  await imp.locator('button[type=submit]').click();
  await imp.locator('.import-plan', { hasText: 'Nothing changed yet' }).waitFor();
  assert.match(await imp.locator('.import-plan').innerText(), /203\.0\.113\.7/, 'the plan shows B');
  await imp.locator('label', { hasText: 'Only write the policy' }).locator('input').check();
  assert.equal(await applyBtn.count(), 0, 'changing an option takes Apply away');
  await imp.locator('label', { hasText: 'Only write the policy' }).locator('input').uncheck();
  // A's preview again, then Apply: node.json gets A's issuer, not B's
  // issuer or peer.
  await imp.locator('input[type=file]').setInputFiles(fileA);
  await imp.locator('button[type=submit]').click();
  await imp.locator('.import-plan', { hasText: 'Nothing changed yet' }).waitFor();
  let asked = '';
  page.once('dialog', d => { asked = d.message(); d.accept(); });
  await applyBtn.click();
  await imp.locator('.area .area .import-plan', { hasText: 'Saved' }).waitFor();
  const afterA = readFileSync(join(home, 'policies', 'default', 'node.json'), 'utf8');
  assert.match(afterA, new RegExp(hA), "A's issuer was applied");
  assert.doesNotMatch(afterA, new RegExp(hB), "B's issuer was never applied");
  assert.match(asked, /with the previewed file shared-policy\.json\?$/, 'the dialog names the previewed file');
  assert.doesNotMatch(readFileSync(join(home, 'policies', 'default', 'node.json'), 'utf8'), /203\.0\.113\.7/, "B's peer was never applied");
  assert.match(asked, / -apply -if-digest [0-9a-f]{64} - with/, 'Apply sends the previewed file\'s digest (D151)');
  // Node settings come only with -settings (D150): B's peer is left alone
  // by default and listed, and with -settings it is a defence, read first.
  await fill(imp, 'File', fileB);
  await imp.locator('button[type=submit]').click();
  await imp.locator('.import-plan', { hasText: 'Node settings left alone' }).waitFor();
  await imp.locator('label', { hasText: 'node settings too' }).locator('input').check();
  assert.equal(await imp.locator('.cmd code').innerText(), `poon policy import -root ${home} -settings -json ${fileB}`);
  await imp.locator('button[type=submit]').click();
  await imp.locator('.import-plan .plan-defences', { hasText: 'p2p.peers' }).waitFor();
  // The file changes on disk after its preview: poon refuses it by its
  // digest, and nothing is applied.
  b.policies[0].policy.p2p.peers = ['198.51.100.9:7000'];
  writeFileSync(fileB, JSON.stringify(b, null, 2));
  page.once('dialog', d => d.accept());
  await applyBtn.click();
  await imp.locator('.area .area .run-status', { hasText: /exit|failed|1/ }).waitFor();
  await imp.locator('.area .area', { hasText: 'not the one previewed' }).waitFor();
  assert.doesNotMatch(readFileSync(join(home, 'policies', 'default', 'node.json'), 'utf8'), /198\.51\.100\.9|203\.0\.113\.7/, 'a changed file is never applied');
  // A preview that prints no digest gets no Apply, so Apply is never run
  // unpinned (GUI/Red R20B hardening). poon always prints one; the test
  // blanks it in the preview's output on its way to the page.
  await fill(imp, 'File', fileB);
  await page.route('**/api/jobs/*/events*', noDigest);
  await imp.locator('button[type=submit]').click();
  await imp.locator('.no-digest').waitFor();
  await page.unroute('**/api/jobs/*/events*', noDigest);
  await imp.locator('.import-plan').first().waitFor();
  assert.equal(await applyBtn.count(), 0, 'no Apply without a digest to pin it');
  // A long plan (ORANGE-015): a file following 1,000 issuers makes 2,000
  // lines. The first 500 are drawn, and 500 more on each press.
  const many = join(home, 'many-issuers.json');
  const hs = Array.from({ length: 1000 }, () => randomBytes(32).toString('hex'));
  const big = JSON.parse(readFileSync(bundle, 'utf8'));
  big.policies[0].policy.issuers = { ...(big.policies[0].policy.issuers || {}), accept: hs };
  big.policies[0].policy.follow = hs.map(issuer => ({ issuer }));
  writeFileSync(many, JSON.stringify(big));
  await fill(imp, 'File', many);
  await imp.locator('button[type=submit]').click();
  await imp.locator('.import-plan .plan-more', { hasText: 'Showing 500 of 2000 lines' }).waitFor();
  assert.equal(await imp.locator('.import-plan tbody tr').count(), 500);
  await imp.locator('.plan-more button', { hasText: 'Show more' }).click();
  await imp.locator('.import-plan .plan-more', { hasText: 'Showing 1000 of 2000 lines' }).waitFor();
  for (let i = 0; i < 2; i++) await imp.locator('.plan-more button').click();
  await imp.locator('.plan-more').waitFor({ state: 'detached' });
  assert.equal(await imp.locator('.import-plan tbody tr').count(), 2000);
  // Settings export and import (D155): the same form over poon settings,
  // with -map-path for registry files from another machine.
  const sexp = section('Export node settings');
  const sfile = join(home, 'node-settings.json');
  await fill(sexp, 'To a file', sfile);
  assert.equal(await sexp.locator('.cmd code').innerText(), `poon settings export -root ${home} -out ${sfile}`);
  await sexp.locator('button[type=submit]').click();
  await sexp.locator('.result', { hasText: 'exported the settings' }).waitFor();
  // One setting changed, so the plan has something to apply: a plan that
  // changes nothing has no Apply.
  const sj = JSON.parse(readFileSync(sfile, 'utf8'));
  // A credit-path setting (entry_cache_mib went with CO-12d, G25).
  sj.policies[0].policy.credit = { ...(sj.policies[0].policy.credit || {}), keep_versions: 9 };
  writeFileSync(sfile, JSON.stringify(sj, null, 2));
  const simp = section('Import node settings');
  await fill(simp, 'File', sfile);
  await fill(simp, 'Registry paths', '/old/home=/new/home');
  assert.equal(await simp.locator('.cmd code').innerText(), `poon settings import -root ${home} -map-path /old/home=/new/home -json ${sfile}`);
  await simp.locator('button[type=submit]').click();
  await simp.locator('.import-plan', { hasText: 'keep_versions' }).waitFor();
  let sasked = '';
  page.once('dialog', d => { sasked = d.message(); d.accept(); });
  await simp.locator('button.danger:has-text("Apply")').click();
  await simp.locator('.area .area .import-plan', { hasText: 'Saved' }).waitFor();
  assert.match(readFileSync(join(home, 'policies', 'default', 'node.json'), 'utf8'), /"keep_versions": 9/);
  assert.match(sasked, /^Run poon settings import .* -apply -if-digest [0-9a-f]{64} /);
  // A long "Read first" line (ORANGE-016): 30 new peers are 30 defences.
  // The line names 20 and how many more; Show all lists every one.
  const speers = join(home, 'many-peers.json');
  const sb = JSON.parse(readFileSync(sfile, 'utf8'));
  const peers30 = Array.from({ length: 30 }, (_, i) => `198.51.100.${i + 1}:7000`);
  sb.policies[0].policy.p2p = { ...(sb.policies[0].policy.p2p || {}), peers: peers30 };
  writeFileSync(speers, JSON.stringify(sb));
  await fill(simp, 'File', speers);
  await simp.locator('button[type=submit]').click();
  const sdef = simp.locator('.import-plan .plan-defences');
  await sdef.locator('[role=alert]', { hasText: /and \d+ more\.$/ }).waitFor();
  assert.ok(!(await sdef.locator('[role=alert]').innerText()).includes(peers30[29]), 'the line names only the first ones');
  await sdef.locator('summary', { hasText: /^Show all \d+$/ }).click();
  // The list is drawn on the details' toggle event, which comes after the
  // click returns: wait for it rather than read the details at once.
  await sdef.locator('details.plan-all p').waitFor();
  for (const pr of peers30) assert.ok((await sdef.locator('details').innerText()).includes(pr), `Show all lists ${pr}`);
  // The settable limits (D159-D161): poon lists them; Set limits saves
  // them, checked against each range, and the list shows the new value.
  const lim = section('Settable limits');
  await lim.locator('table.data', { hasText: 'p2p.max_book' }).waitFor();
  const setLim = section('Set limits');
  // A field for each limit poon listed, showing the value in effect, its
  // range and default, so no name is typed (GUI-GREEN-049).
  const maxBook = setLim.locator('input[data-limit="p2p.max_book"]');
  await maxBook.waitFor();
  assert.equal(await maxBook.getAttribute('placeholder'), '4096', 'the field shows the value in effect');
  assert.match(await setLim.locator('label:has(input[data-limit="p2p.max_book"])').innerText(), /256 to 65536, default 4096/);
  // What 0 means for the limit, as poon prints it (D204).
  assert.match(await setLim.locator('label:has(input[data-limit="p2p.max_book"])').innerText(), /default 4096; 0: \S/);
  // Whether a running node takes it at once is poon's in_place (D170).
  assert.match(await setLim.locator('label:has(input[data-limit="p2p.max_book"])').innerText(), /a running node takes it (at once|on reload)/);
  await maxBook.fill('8192');
  await setLim.locator('input[data-limit="tracking.log_size"]').fill('512');
  // Refresh redraws the fields from poon's list and keeps what was typed
  // and not yet saved (ORANGE-018 note).
  await setLim.locator('input[data-limit="p2p.max_book"]').evaluate(i => i.setAttribute('data-old', ''));
  await lim.locator('button', { hasText: 'Refresh' }).click();
  await setLim.locator('input[data-limit="p2p.max_book"]:not([data-old])').waitFor();
  assert.equal(await setLim.locator('input[data-limit="p2p.max_book"]').inputValue(), '8192', 'a refresh keeps an unsaved value');
  assert.equal(await setLim.locator('.cmd code').innerText(), `poon policy limits -root ${home} -set p2p.max_book=8192 -set tracking.log_size=512`);
  page.once('dialog', d => d.accept());
  await setLim.locator('button[type=submit]').click();
  await setLim.locator('.run-status.ok').waitFor();
  // Both limits are ones a running node applies in place (D168), and the
  // line over the result says so, from poon's in_place (GUI-GREEN-053).
  assert.equal(await setLim.locator('.result .applied').innerText(), 'Saved to node.json; the running node applied it at once, with no reload.');
  await lim.locator('table.data tr', { hasText: 'p2p.max_book' }).filter({ hasText: '8192' }).first().waitFor();
  // Redrawn from the new list: empty again, showing the new value.
  await setLim.locator('input[data-limit="p2p.max_book"][placeholder="8192"]').waitFor();
  assert.equal(await setLim.locator('.cmd code').innerText(), `poon policy limits -root ${home}`, 'nothing is sent again after a save');
  // A limit poon marks as a switch (D198) is on, off or unchanged.
  const sw = setLim.locator('select[data-limit="bounty.post"]');
  assert.equal(await sw.inputValue(), '');
  assert.match(await setLim.locator('label:has(select[data-limit="bounty.post"])').innerText(), /unchanged \(off\)[\s\S]*on or off, default off/);
  await sw.selectOption('on');
  assert.equal(await setLim.locator('.cmd code').innerText(), `poon policy limits -root ${home} -set bounty.post=on`);
  await sw.selectOption('');
  assert.equal(await setLim.locator('.cmd code').innerText(), `poon policy limits -root ${home}`);
  // A save reloads the running node, which restarts its RPC; wait until
  // poon status answers with the saved node.json loaded before asking it
  // again, as a person would see on the Node view.
  for (let i = 0; ; i++) {
    const r = spawnSync(bin, ['poon', 'status', '-root', home], { env: { ...process.env, POON_HOME: home } });
    let st = null;
    try { st = r.status === 0 && JSON.parse(String(r.stdout)); } catch (_) { st = null; }
    if (st && !st.policy_changed) break;
    assert.ok(i < 100, 'the node came back from its reload');
    await page.waitForTimeout(100);
  }
  // A name the list lacks can still be typed, and poon checks it.
  await fill(setLim, 'Other limits', 'p2p.max_book=1');
  page.once('dialog', d => d.accept());
  await setLim.locator('button[type=submit]').click();
  await setLim.locator('.run-status.bad').waitFor();
  assert.match(await setLim.locator('.area').innerText(), /p2p\.max_book/, 'poon names the limit out of range');
  await page.click('nav a[data-id=crypto]');
  await section('Hashes, key algorithms').locator('table.data', { hasText: 'blake3' }).waitFor();
  await shot('crypto');
  // A series that grows by its issuer's batch releases (D235): the
  // definition, signing, batches and a release, each a poon series
  // command; poon works out every range.
  const vseed = 'cd'.repeat(32);
  const penv = { env: { ...process.env, POON_HOME: home } };
  const issuer = JSON.parse(String(spawnSync(bin, ['poon', 'keygen', '-seed', vseed], penv).stdout)).address;
  // Simulate the network (D223): a series choice, lower floors on a test
  // copy, churn's own settings, and a verdict line in words.
  const sim = section('Simulate the network');
  assert.equal(await sim.locator('input[name=churnEvery]').isVisible(), false, 'churn settings only for churn');
  // The real network's series is the default, as for poon sim.
  assert.equal(await sim.locator('select[name=series]').inputValue(), 'default');
  assert.match(await sim.locator('.cmd code').innerText(), /^poon sim load -series default$/);
  await sim.locator('select[name=series]').selectOption('example');
  assert.equal(await sim.locator('input[name=entryFloor]').isVisible(), false, 'no floors on the worked example');
  await sim.locator('select[name=series]').selectOption('testnet-quick');
  await sim.locator('input[name=layerFloor]').fill('8');
  assert.match(await sim.locator('.cmd code').innerText(), /^poon sim load -series testnet-quick -min-layer-strength 8$/);
  await sim.locator('input[name=layerFloor]').fill('');
  await sim.locator('select[name=series]').selectOption('example');
  await sim.locator('select[name=scenario]').selectOption('churn');
  await sim.locator('input[name=churnEvery]').fill('1000');
  await sim.locator('input[name=nodes]').fill('6');
  await sim.locator('input[name=duration]').fill('4000');
  assert.equal(await sim.locator('.cmd code').innerText(), 'poon sim churn -series example -nodes 6 -duration 4000 -churn-every 1000');
  await sim.locator('button[type=submit]').click();
  await sim.locator('.sim-verdict .sim-result', { hasText: /every node agreed on every pool; no coins were made or lost; \d+ payments included/ }).waitFor({ timeout: 120000 });
  // attack and sizing went with the pool-wide engine (CO-10, G16).
  assert.deepEqual(await sim.locator('select[name=scenario] option').evaluateAll(os => os.map(o => o.value)), ['load', 'partition', 'churn']);

  const sn = section('New series parameters');
  // A whole number above 2^53 is shown digit for digit, as poon printed
  // it: JSON.parse alone would show 100000000000000000 (GUI-GREEN-055).
  await sn.locator('input[name=minPools]').fill('32');
  await sn.locator('input[name=maxPools]').fill('32');
  await sn.locator('input[name=poolSize]').fill('32');
  await sn.locator('input[name=supply]').fill('100000000000000001');
  await sn.locator('button[type=submit]').click();
  await sn.locator('.run-status.ok').waitFor();
  assert.equal(await sn.locator('.result dl.kv dt:text-is("supply per credit") + dd').innerText(), '100000000000000001');
  await sn.locator('input[name=poolSize]').fill('');
  await sn.locator('input[name=supply]').fill('');
  // Closed batches and rotation are for a series with an issuer (D235).
  assert.ok(!(await sn.locator('input[name=closed]').isVisible()), 'closed batches need an issuer');
  await sn.locator('input[name=minPools]').fill('1');
  await sn.locator('input[name=maxPools]').fill('1');
  await sn.locator('input[name=maxBatches]').fill('5');
  await sn.locator('input[name=issuer]').fill(issuer);
  assert.ok(await sn.locator('input[name=closed]').isVisible(), 'closed batches with an issuer');
  assert.ok(!(await sn.locator('input[name=notOpen]').isVisible()), 'closed only once closed is allowed');
  // GB-01: a box under a hidden box hides and sends nothing, so clearing
  // the issuer leaves no -open=false behind.
  await sn.locator('input[name=closed]').check();
  await sn.locator('input[name=notOpen]').check();
  assert.match(await sn.locator('.cmd code').innerText(), / -issuer [0-9a-f]+ -closed -open=false$/);
  await sn.locator('input[name=issuer]').fill('');
  assert.ok(!(await sn.locator('input[name=notOpen]').isVisible()), 'No open batches hides with its parent');
  assert.doesNotMatch(await sn.locator('.cmd code').innerText(), /-closed|-open/);
  await sn.locator('input[name=issuer]').fill(issuer);
  await sn.locator('input[name=notOpen]').uncheck();
  await sn.locator('input[name=closed]').uncheck();
  // G9-10: the series' strength floors.
  await sn.locator('input[name=minEntry]').fill('12');
  await sn.locator('input[name=minLayer]').fill('16');
  assert.equal(await sn.locator('.cmd code').innerText(), `poon series new -min-pools 1 -max-pools 1 -max-batches 5 -min-entry-strength 12 -min-layer-strength 16 -issuer ${issuer}`);
  await sn.locator('button[type=submit]').click();
  await sn.locator('.run-status.ok').waitFor();
  await sn.locator('.result dl.kv dt:text-is("min entry strength") + dd', { hasText: '12' }).waitFor();
  await sn.locator('input[name=minEntry]').fill('');
  await sn.locator('input[name=minLayer]').fill('');
  assert.equal(await sn.locator('.cmd code').innerText(), `poon series new -min-pools 1 -max-pools 1 -max-batches 5 -issuer ${issuer}`);
  // A test series (D221) is one box.
  await sn.locator('input[name=testnet]').check();
  assert.match(await sn.locator('.cmd code').innerText(), / -testnet$/);
  await sn.locator('input[name=testnet]').uncheck();
  await sn.locator('input[name=maxWitness]').fill('4096');
  assert.equal(await sn.locator('.cmd code').innerText(), `poon series new -min-pools 1 -max-pools 1 -max-batches 5 -max-witness 4096 -issuer ${issuer}`);
  await sn.locator('input[name=maxWitness]').fill('');
  await sn.locator('button[type=submit]').click();
  await sn.locator('.run-status.ok').waitFor();
  await sn.locator('.result', { hasText: 'allow issuer' }).waitFor();
  await sn.locator('button.save-as').waitFor();
  const vfile = join(home, 'issued-series.json');
  writeFileSync(vfile, spawnSync(bin, ['poon', 'series', 'new', '-pool-size', '4', '-min-pools', '1', '-max-pools', '1', '-max-batches', '5', '-issuer', issuer], penv).stdout);
  // poon, not the GUI, refuses a series with no issuer and no batch limit.
  await sn.locator('input[name=issuer]').fill('');
  await sn.locator('input[name=maxBatches]').fill('none');
  await sn.locator('button[type=submit]').click();
  await sn.locator('.run-status.bad').waitFor();
  assert.match(await sn.locator('.area').innerText(), /every batch implied/);
  await sn.locator('input[name=minPools]').fill('');
  await sn.locator('input[name=maxPools]').fill('');
  await sn.locator('input[name=maxBatches]').fill('');
  const masked = async (sec, seed) => {
    const ask = sec.locator('form.ask');
    await ask.waitFor();
    assert.equal(await ask.locator('input').getAttribute('type'), 'password', 'the issuer seed is asked in a masked field');
    await ask.locator('input').fill(seed);
    await ask.locator('input').press('Enter');
  };
  const sign = section('Sign a series');
  await fill(sign, 'Series file', vfile);
  await sign.locator('input[name=alg]').fill('ed25519');
  assert.equal(await sign.locator('.cmd code').innerText(), `poon series sign ${vfile} -alg ed25519 -seed-file -`);
  await sign.locator('button[type=submit]').click();
  await masked(sign, vseed);
  await sign.locator('.run-status.ok').waitFor();
  assert.match(await sign.locator('.area').innerText(), /witness/i, 'the issuer witness is printed');
  // G9-04: Batches of a series runs poon batch list and draws the batch
  // chain, one row a batch with its credits and pools as ranges.
  const batches = section('Batches of a series');
  await fill(batches, 'Series file', vfile);
  await batches.locator('input[name=from]').fill('2');
  assert.equal(await batches.locator('.cmd code').innerText(), `poon batch list ${vfile} -from 2`);
  await batches.locator('button[type=submit]').click();
  await batches.locator('.run-status.ok').waitFor();
  const wantBatches = JSON.parse(String(spawnSync(bin, ['poon', 'batch', 'list', vfile, '-from', '2'], penv).stdout));
  const chain = batches.locator('table.batches');
  await chain.waitFor();
  assert.equal(await chain.locator('tbody tr').count(), wantBatches.rows.length, 'one row a batch');
  for (const pt of wantBatches.rows) {
    const row = chain.locator('tbody tr', { has: page.locator(`code[title="${pt.batch_id}"]`) });
    assert.equal(await row.locator('td').nth(1).innerText(), `${pt.start_credit_serial_id} to ${pt.end_credit_serial_id}`, 'credits as a range');
    assert.equal(await row.locator('td').nth(2).innerText(), `${pt.start_pool_serial_id} to ${pt.end_pool_serial_id}`, 'pools as a range');
  }
  await batches.locator('details.raw summary', { hasText: 'Output as printed' }).waitFor();
  // Versions asks the running node, so it sends the node's -root and
  // -policy; the version tables themselves are checked in variable.mjs.
  await batches.locator('input[name=versions]').check();
  assert.match(await batches.locator('.cmd code').innerText(), new RegExp(`^poon batch list ${vfile} -from 2 -versions`));
  await batches.locator('input[name=versions]').uncheck();
  // GUI-027, G9-09: Release a batch previews the credits and pools it
  // brings into being (poon batch new) before it asks for the seed; Sign
  // reads the saved batch back, holds it to the preview, and only then
  // signs it. Any change to the form takes Sign away.
  const rel = section('Release a batch');
  await fill(rel, 'Series file', vfile);
  await rel.locator('input[name=batch]').fill('2');
  assert.equal(await rel.locator('.cmd code').innerText(), `poon batch new ${vfile} -batch 2`, 'the form runs the preview');
  assert.match(await rel.locator('p.hint').first().innerText(), /Preview builds the batch.*permanent.*every batch before it/);
  await rel.locator('button[type=submit]').click();
  const range = rel.locator('.release-range');
  await range.waitFor();
  assert.match(await range.innerText(), /^Read first: releasing batch 2 of series [0-9a-f]{12} brings into being credits 8 to 11 in pools 2 to 2 \(400 units\), and with every batch before it, credits 0 to 11\./);
  assert.equal(await rel.locator('form.ask').count(), 0, 'no seed is asked for by the preview');
  await rel.locator('.release-batch-file button.save-as').waitFor();
  await rel.locator('input[name=batch]').fill('3');
  assert.equal(await rel.locator('button', { hasText: /^Sign batch/ }).count(), 0, 'a change takes Sign away');
  assert.equal(await rel.locator('.release-batch-file').count(), 0, 'and the saved-file field');
  await rel.locator('input[name=batch]').fill('2');
  // The key algorithm is kept with the preview, so Sign uses it.
  await rel.locator('input[name=alg]').fill('ed25519');
  await rel.locator('button[type=submit]').click();
  await rel.locator('.release-range').waitFor();
  // Sign with no saved file runs nothing.
  await rel.locator('button', { hasText: 'Sign batch 2' }).click();
  await rel.locator('.run-status.missing', { hasText: 'fill in Saved batch file' }).waitFor();
  // - would read the batch from the input in a plain field: a path only.
  await rel.locator('input[name=batchFile]').fill('-');
  await rel.locator('button', { hasText: 'Sign batch 2' }).click();
  await rel.locator('.run-status.refused', { hasText: 'not -' }).waitFor();
  assert.equal(await rel.locator('input[name=batchFile]').inputValue(), '', 'the - is cleared');
  // A saved file of another batch is refused before the seed is asked.
  const b3 = join(home, 'batch-3.json');
  writeFileSync(b3, spawnSync(bin, ['poon', 'batch', 'new', vfile, '-batch', '3'], penv).stdout);
  await rel.locator('input[name=batchFile]').fill(b3);
  let relAsked = '';
  const noConfirm = d => { relAsked = d.message(); d.dismiss(); };
  page.once('dialog', noConfirm);
  await rel.locator('button', { hasText: 'Sign batch 2' }).click();
  await rel.locator('.release-differs', { hasText: 'not the batch previewed' }).waitFor();
  page.off('dialog', noConfirm);
  assert.equal(relAsked, '', 'no confirm for another batch');
  assert.equal(await rel.locator('form.ask').count(), 0, 'and no seed asked');
  assert.ok(await rel.locator('.release-range').isVisible(), 'typing the saved path keeps the preview');
  const b2 = join(home, 'batch-2.json');
  writeFileSync(b2, spawnSync(bin, ['poon', 'batch', 'new', vfile, '-batch', '2'], penv).stdout);
  await rel.locator('input[name=batchFile]').fill(b2);
  page.once('dialog', d => { relAsked = d.message(); d.accept(); });
  await rel.locator('button', { hasText: 'Sign batch 2' }).click();
  await masked(rel, vseed);
  assert.match(relAsked, /^Release batch 2 of series [0-9a-f]{12}: credits 8 to 11 in pools 2 to 2 .*credits 0 to 11\? This runs poon batch sign .* -alg ed25519 -seed-file - and cannot be taken back\.$/);
  assert.ok(relAsked.includes(`poon batch sign ${vfile} ${b2} `), 'Sign signs the saved file read back');
  await rel.locator('.release-made').waitFor();
  assert.match(await rel.locator('.release-file-check').innerText(), /batch 2: credits 8 to 11 in pools 2 to 2/, 'poon batch info read the saved file back');
  await rel.locator('.release-made ~ .actions button.save-as').first().waitFor();
  // poon checks the release just signed, sent on its input (-).
  await rel.locator('.release-check .result', { hasText: 'releases batch 2, credits 8 to 11' }).waitFor();
  // A series with no batch limit takes any batch: batch 50 of a series of
  // one pool of 4 per batch is named as credits 0 to 203 before anything
  // is signed.
  const open = join(home, 'open-series.json');
  writeFileSync(open, spawnSync(bin, ['poon', 'series', 'new', '-pool-size', '4', '-min-pools', '1', '-max-pools', '1', '-max-batches', 'none', '-issuer', issuer], penv).stdout);
  await fill(rel, 'Series file', open);
  await rel.locator('input[name=batch]').fill('50');
  await rel.locator('button[type=submit]').click();
  await rel.locator('.release-range', { hasText: 'credits 0 to 203' }).waitFor();
  const rfile = join(home, 'release-2.json');
  const sf = join(home, 'issuer-seed');
  writeFileSync(sf, vseed);
  writeFileSync(rfile, spawnSync(bin, ['poon', 'batch', 'sign', vfile, b2, '-seed-file', sf], penv).stdout);
  const chk = section('Check a release');
  await fill(chk, 'Series file', vfile);
  await fill(chk, 'Release file', rfile);
  assert.equal(await chk.locator('.cmd code').innerText(), `poon batch check ${vfile} ${rfile}`);
  await chk.locator('button[type=submit]').click();
  await chk.locator('.result', { hasText: 'releases batch 2, credits 8 to 11' }).waitFor();
  // The release file can be picked in the browser too, sent as -, as Add
  // a release and the imports take theirs (GUI-GREEN-052).
  await chk.locator('input[name=pick-check]').setInputFiles({ name: 'release-2.json', mimeType: 'application/json', buffer: readFileSync(rfile) });
  assert.equal(await chk.locator('.cmd code').innerText(), `poon batch check ${vfile} -`);
  await chk.locator('button[type=submit]').click();
  await chk.locator('.run-status.ok').waitFor();
  await chk.locator('.result', { hasText: 'releases batch 2, credits 8 to 11' }).waitFor();
  // Batch or release info reads either, with no check.
  const binfo = section('Batch or release info');
  await fill(binfo, 'Series file', vfile);
  await fill(binfo, 'Batch or release file', rfile);
  assert.equal(await binfo.locator('.cmd code').innerText(), `poon batch info ${vfile} ${rfile}`);
  await binfo.locator('button[type=submit]').click();
  await binfo.locator('.run-status.ok').waitFor();
  assert.match(await binfo.locator('.area').innerText(), /batch 2: credits 8 to 11 in pools 2 to 2/);
  assert.match(await binfo.locator('.area').innerText(), /signed\nyes/, 'a release reads as signed');
  // GUI-028: a far batch is asked about first, with its cost, as poon
  // hashes every batch id before it. Declined, nothing runs. Run, then
  // Stopped, the job ends or says it is still working.
  {
    const batchJobs = () => page.evaluate(async () => (await (await fetch('/api/jobs')).json()).filter(j => j.args[0] === 'batch' && (j.args[1] === 'list' || j.args[1] === 'new')).length);
    const before = await batchJobs();
    await rel.locator('input[name=batch]').fill('50000000000');
    let asked = '';
    page.once('dialog', d => { asked = d.message(); d.dismiss(); });
    await rel.locator('button[type=submit]').click();
    assert.match(asked, /^Batch 50000000000 takes poon about 50000000000 hashes to work out.*job slots.*Run it\?$/);
    await page.waitForTimeout(300);
    assert.equal(await batchJobs(), before, 'a declined far batch runs nothing');
    // Run in terminal on the same line asks the same (GUI/Red R28B).
    asked = '';
    page.once('dialog', d => { asked = d.message(); d.dismiss(); });
    await rel.locator('.cmd button', { hasText: 'Run in terminal' }).click();
    assert.match(asked, /^Batch 50000000000 takes poon about/, 'Run in terminal asks about a far batch too');
    await page.waitForTimeout(300);
    assert.ok(!page.url().includes('#/terminal'), 'declined, the terminal is not opened');
    assert.equal(await batchJobs(), before, 'and nothing runs');
    page.once('dialog', d => { asked = d.message(); d.dismiss(); });
    await batches.locator('input[name=from]').fill('');
    await batches.locator('input[name=to]').fill('200000000');
    await batches.locator('button[type=submit]').click();
    assert.match(asked, /^Batch 200000000 takes/, 'Show batches asks about a far To too');
    assert.equal(await batchJobs(), before);
    page.once('dialog', d => d.accept());
    await rel.locator('button[type=submit]').click();
    await rel.locator('.run-bar button', { hasText: 'Stop' }).click();
    // poon stops working out batch ids when its context ends (GUI-028);
    // the page says which happened.
    await rel.locator('.run-status.stop-pending, .run-status.bad').first().waitFor({ timeout: 10000 });
    const st = await rel.locator('.run-status').first().innerText();
    assert.match(st, /^Stop asked; poon is still working and will end on its own\. .*job slots|^exit |^stopped/i, 'Stop says what happened');
  }

  // Stop the node from the Node view.
  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Stop node")');
  await nodeStopped(page);

  assert.deepEqual(errors, [], 'no page errors');
  console.log('gui views e2e: ok');
} finally {
  await close();
}
