// End-to-end check of Watch and the History's Search with filters: live events from poon watch with a
// filter, and the views, against a real node.
//
//   node gui/e2e/watch.mjs PATH/TO/poon-gui [SCREENSHOT_DIR]
import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import { cpSync, mkdtempSync, readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import assert from 'node:assert/strict';
import { launch, nodeStopped } from './lib.mjs';

const bin = process.argv[2];
const shots = process.argv[3];
const { home, env, page, errors, close } = await launch(bin);
const poon = (args, extra = {}) => execFileSync(bin, ['poon', ...args], { env: { ...env, ...extra } }).toString();
const section = title => page.locator('section.panel', { has: page.locator('h2', { hasText: title }) }).first();
const until = async (cond, what, ms = 20000) => {
  for (const end = Date.now() + ms; !(await cond());) {
    assert.ok(Date.now() < end, `timed out waiting for ${what}`);
    await page.waitForTimeout(50);
  }
};

// Count the page's event streams, open and closed, and where each began.
await page.addInitScript(() => {
  const ES = window.EventSource;
  window.__streams = [];
  window.EventSource = class extends ES {
    constructor(url, opts) { super(url, opts); window.__streams.push(this); }
  };
});
await page.reload();
const watchStreams = () => page.evaluate(() => window.__streams
  .filter(s => /\/api\/jobs\/\d+\/events/.test(s.url))
  .map(s => ({ url: s.url, open: s.readyState !== EventSource.CLOSED })));

try {
  poon(['init', '-example', '-listen', '127.0.0.1:0', '-p2p', 'off']);
  await page.click('nav a[data-id=node]');
  // The health check finds the policy and no running node, and offers
  // its fix, "poon node", as a command to run.
  const health = section('Health check');
  await health.locator('ul.doctor li.doctor-ok', { has: page.locator('strong', { hasText: /^policy$/ }) }).waitFor();
  const rpcRow = health.locator('li.doctor-warn', { has: page.locator('strong', { hasText: /^rpc$/ }) });
  assert.equal(await rpcRow.locator('button', { hasText: 'Run in terminal' }).count(), 1);
  // The GUI can start a node, so the fix has a button that does it, and
  // the Health check then looks again and finds it answering.
  const startBtn = rpcRow.locator('button.fix-run', { hasText: 'Start the node' });
  await startBtn.click();
  // It stays pressed until the next check, so a second press cannot start
  // a second node job (GUI/Red note, #403).
  await rpcRow.locator('.fix-started').waitFor();
  assert.equal(await startBtn.isDisabled(), true, 'Start the node stays disabled until the next check');
  // Only exact doctor shapes get a button: the command, then only -dir.
  const shapes = await page.evaluate(async () => {
    const { fixButton } = await import('/views/node.js');
    // The layer-rate fix has no button: the layer rate goes with CO-12d (G26).
    const lines = [['init'], ['init', '-dir', '/p'], ['node', '-dir', '/p'], ['reload'],
      ['init', '-force'], ['init', '-dir', '/p', '-force'], ['node', '-dir'], ['node', '-dir', '-x'], ['reload', 'extra'], ['grind', 'schedule', 'set', '-layer-rate', '64', '-dir', '/p']];
    return lines.map(a => !!fixButton(a));
  });
  assert.deepEqual(shapes, [true, true, true, true, false, false, false, false, false, false], 'fix buttons match exact shapes');
  await page.locator('.live-out', { hasText: 'rpc: listening' }).waitFor();
  await health.locator('ul.doctor li.doctor-ok', { has: page.locator('strong', { hasText: /^rpc$/ }) }).waitFor({ timeout: 15000 });

  // Watch only transactions and pool entries, then claim a credit from
  // outside the GUI and build its pool entry.
  await page.click('nav a[data-id=watch]');
  const live = section('Live events');
  await live.locator('fieldset.kinds input[value=tx]').check();
  await live.locator('fieldset.kinds input[value=pool-entry]').check();
  assert.match(await live.locator('.cmd code').innerText(), /^poon watch -kind tx,pool-entry$/);
  await live.locator('button:has-text("Start watching")').click();
  await live.locator('.run-status', { hasText: 'watching' }).waitFor();
  await page.waitForTimeout(300); // the stream is open before the claim
  const claim = JSON.parse(poon(['claim', '-serial', '5'], { POON_SEED: 'a1'.repeat(32) }));
  const tid = claim.tid;
  assert.ok(tid, 'claim printed its tid');
  await live.locator('tr.ev-tx').first().waitFor();
  poon(['build', '-pool', '1', '-work', '4000']); // the claim's credit entry, then the pool's pool entry
  await live.locator('tr.ev-pool-entry').first().waitFor();
  // The filter left out credit entries.
  assert.equal(await live.locator('tr.ev-credit-entry').count(), 0);
  // Click the row's number cell: the row's middle can be its tid's "look
  // up" link, which opens the History view (GC-05, D532: on the CI runner's
  // fonts it was, so the watch view closed its stream).
  await live.locator('tr.ev-pool-entry').first().locator('td').first().click();
  assert.equal(await page.evaluate(() => location.hash), '#/watch', 'showing an event stays on Watch');
  await live.locator('.event-detail', { hasText: 'pool-entry' }).waitFor();
  if (shots) await page.screenshot({ path: join(shots, 'watch.png'), fullPage: true });

  // GUI-008: leaving the view closes the watch's event stream while the
  // job runs on; an event that arrives meanwhile shows on return, once.
  const txRows = await live.locator('tr.ev-tx').count();
  const watchJob = await page.evaluate(async () => (await (await fetch('/api/jobs')).json()).find(j => !j.done && j.args[0] === 'watch').id);
  const streamsNow = await watchStreams();
  const jobsNow = await page.evaluate(async () => (await (await fetch('/api/jobs')).json()).map(j => ({ id: j.id, args: j.args.slice(0, 3), done: j.done })));
  const rawNow = await page.evaluate(() => window.__streams.map(s => ({ url: s.url, state: s.readyState })));
  assert.ok(streamsNow.some(s => s.open && s.url.includes(`/jobs/${watchJob}/`)), `the watch has a stream (job ${watchJob}; streams ${JSON.stringify(rawNow)}; jobs ${JSON.stringify(jobsNow)})`);
  await page.click('nav a[data-id=jobs]');
  await until(async () => !(await watchStreams()).some(s => s.open && s.url.includes(`/jobs/${watchJob}/`)), 'the stream closed while away');
  assert.equal(await page.locator('nav a[data-id=watch].busy').count(), 1, 'the watch still runs');
  poon(['claim', '-serial', '6'], { POON_SEED: 'b2'.repeat(32) });
  await page.waitForTimeout(500);
  await page.click('nav a[data-id=watch]');
  await until(async () => (await live.locator('tr.ev-tx').count()) === txRows + 1, 'the event from while away');
  const resumed = (await watchStreams()).filter(s => s.open && s.url.includes(`/jobs/${watchJob}/`));
  assert.equal(resumed.length, 1, 'one stream again');
  assert.ok(Number(new URL(resumed[0].url, 'http://x').searchParams.get('from')) > 0, 'it resumes from where it left off');
  await page.waitForTimeout(500);
  assert.equal(await live.locator('tr.ev-tx').count(), txRows + 1, 'no event shown twice');
  // The watch keeps running while another view is shown (GREEN-015).
  await page.click('nav a[data-id=pools]');
  assert.ok(await page.locator('nav a[data-id=watch].busy').count(), 'the Watch tab shows the running watch');
  await page.click('nav a[data-id=watch]');
  await live.locator('.run-status', { hasText: 'watching' }).waitFor();
  assert.ok(await live.locator('tr.ev-pool-entry').count() > 0, 'the table survived');
  await live.locator('button:has-text("Stop")').click();
  await live.locator('.run-status', { hasText: 'stopped' }).waitFor();
  await until(async () => (await page.locator('nav a[data-id=watch].busy').count()) === 0, 'the dot to go');

  // The credit path's kinds (G9-02, S8-11): a credit entry and a pool
  // entry built from outside the GUI show as rows that say what they are.
  for (const k of ['tx', 'pool-entry']) await live.locator(`fieldset.kinds input[value=${k}]`).uncheck();
  await live.locator('fieldset.kinds input[value=credit-entry]').check();
  await live.locator('fieldset.kinds input[value=pool-entry]').check();
  assert.match(await live.locator('.cmd code').innerText(), /^poon watch -kind credit-entry,pool-entry$/);
  assert.equal(await live.locator('fieldset.kinds label', { has: page.locator('input[value=history-switch]') }).getAttribute('title'), 'A pool\'s selected history switched');
  await live.locator('button:has-text("Start watching")').click();
  await live.locator('.run-status', { hasText: 'watching' }).waitFor();
  await page.waitForTimeout(300);
  poon(['claim', '-serial', '7'], { POON_SEED: 'c3'.repeat(32) });
  poon(['build', 'credit', '-serial', '7']);
  poon(['build', 'pool', '-pool', '1']);
  await live.locator('tr.ev-pool-entry').first().waitFor();
  assert.match(await live.locator('tr.ev-credit-entry').first().innerText(), /credit entry [0-9a-f]{10}…[0-9a-f]{6} for credit 7, pending/);
  assert.match(await live.locator('tr.ev-pool-entry').first().innerText(), /pool entry [0-9a-f]{10}…[0-9a-f]{6}, 1 credit entry, /);
  await live.locator('button:has-text("Stop")').click();
  await live.locator('.run-status', { hasText: 'stopped' }).waitFor();
  // The other credit kinds, from events shaped as poon watch prints
  // them (pkg/watch hub.go): a lone test node makes no rival to switch to.
  const h = 'ab'.repeat(32);
  const whats = await page.evaluate(async h => {
    const { eventWhat } = await import('/views/watch.js');
    return [
      { kind: 'history-switch', history: { fork: h, out: [h, h], in: [h] } },
      { kind: 'batch', batch: h, release: { rival: true } },
      { kind: 'batch-switch', batch: h },
      { kind: 'carried', tid: h, displaced_from: h },
      { kind: 'void', tid: h },
    ].map(eventWhat);
  }, h);
  const sh = `${h.slice(0, 10)}…${h.slice(-6)}`;
  assert.deepEqual(whats, [`history switched after ${sh}: 2 pool entries out, 1 in`, `batch ${sh}, another version`, `now runs batch version ${sh}`,
    `carried into the new history from ${sh}`, 'void: can no longer apply']);

  // G9-05: the Credits view shows credit 7 on the credit path: its chain
  // replayed, its head in the pool entry just built, its holdings, and
  // what poon did not check, from the credit proof poon makes and checks.
  await page.click('nav a[data-id=credits]');
  const cr = section('A credit and its proof');
  await cr.locator('input[name=serial]').fill('7');
  assert.equal(await cr.locator('.cmd code').innerText(), 'poon proof credit -serial 7');
  await cr.locator('button[type=submit]').click();
  const card = cr.locator('.proof-checked .proof-card.ok');
  await card.waitFor();
  const credProof = poon(['proof', 'credit', '-serial', '7']);
  const credCheck = JSON.parse(execFileSync(bin, ['poon', 'proof', 'check', '-'], { env, input: credProof }).toString());
  assert.equal(await card.locator('dt:text-is("Proof checks") + dd').innerText(), 'yes');
  assert.equal(await card.locator('dt:text-is("Credit entries in the chain") + dd').innerText(), String(credCheck.credit_entries));
  await card.locator(`dt:text-is("Head (newest credit entry)") + dd code[title="${credCheck.head}"]`).waitFor();
  await card.locator(`dt:text-is("Pool entry it is placed in") + dd code[title="${credCheck.pool_entry}"]`).waitFor();
  assert.equal(await card.locator('table.proof-holdings tbody tr').count(), credCheck.holdings.length);
  assert.ok(credCheck.holdings.length >= 1, 'the claim left a holding');
  assert.equal(await card.locator('ul.proof-not-checked li').count(), credCheck.not_checked.length, 'what poon did not check is shown');
  await cr.locator('button.save-as').waitFor();
  // Written to a file, the check poon prints is drawn the same way.
  const pfile = join(home, 'credit-7-proof.json');
  await cr.locator('input[name=out]').fill(pfile);
  assert.equal(await cr.locator('.cmd code').innerText(), `poon proof credit -serial 7 -out ${pfile}`);
  await cr.locator('button[type=submit]').click();
  await cr.locator('.proof-card.ok dt:text-is("Proof checks")').waitFor();
  // A head proof: the head as of the pool entry, with its head root.
  const hp = section('A credit\'s head proof');
  await hp.locator('input[name=serial]').fill('7');
  await hp.locator('button[type=submit]').click();
  const hcard = hp.locator('.proof-checked .proof-card.ok');
  await hcard.waitFor();
  await hcard.locator('dt:text-is("Head root of that pool entry")').waitFor();
  // Check a proof: the saved one checks; a changed one fails, with
  // poon's reason as printed.
  const pc = section('Check a proof');
  await pc.locator('input[name=file]').fill(pfile);
  assert.equal(await pc.locator('.cmd code').innerText(), `poon proof check ${pfile}`);
  await pc.locator('button[type=submit]').click();
  await pc.locator('.proof-card.ok').waitFor();
  const bad = readFileSync(pfile, 'utf8').replace(credCheck.head, credCheck.head.replace(/^./, c => (c === '0' ? '1' : '0')));
  assert.notEqual(bad, readFileSync(pfile, 'utf8'));
  await pc.locator('input[name=pick]').setInputFiles({ name: 'changed.json', mimeType: 'application/json', buffer: Buffer.from(bad) });
  assert.equal(await pc.locator('.cmd code').innerText(), 'poon proof check -');
  await pc.locator('button[type=submit]').click();
  await pc.locator('.run-status.bad').waitFor();
  assert.match(await pc.locator('.area').innerText(), /does not check/);
  assert.equal(await pc.locator('.proof-card').count(), 0, 'no card for a proof that fails');
  // GUI-042: both proof checks use Settings' node policy, as the make
  // forms do. A copy of the policy reaches the same node, and the check of
  // the proof just made runs with that copy's -root and -policy. A root
  // whose policy follows no series makes Check a proof fail with poon's
  // reason, where poon's default policy would have passed it.
  cpSync(join(home, 'policies', 'default'), join(home, 'policies', 'copy'), { recursive: true });
  const bare = mkdtempSync(join(tmpdir(), 'poon-gui-e2e-bare-'));
  poon(['init', '-root', bare, '-no-series', '-listen', '127.0.0.1:0', '-p2p', 'off']);
  const setWhere = w => page.evaluate(async w => (await import('/where.js')).set(w), w);
  const reopenCredits = async () => { await page.click('nav a[data-id=history]'); await page.click('nav a[data-id=credits]'); };
  await setWhere({ root: home, policy: 'copy' });
  await reopenCredits();
  const hpw = section('A credit\'s head proof');
  await hpw.locator('input[name=serial]').fill('7');
  assert.equal(await hpw.locator('.cmd code').innerText(), `poon proof head -serial 7 -root ${home} -policy copy`);
  await hpw.locator('button[type=submit]').click();
  await hpw.locator('.proof-checked .proof-card.ok').waitFor();
  const proofJobs = await page.evaluate(async () => (await (await fetch('/api/jobs')).json()));
  const lastCheck = proofJobs.reverse().find(j => j.args[0] === 'proof' && j.args[1] === 'check');
  assert.deepEqual(lastCheck.args, ['proof', 'check', '-', '-root', home, '-policy', 'copy'], 'the made proof is checked on Settings\' node policy');
  await setWhere({ root: bare, policy: '' });
  await reopenCredits();
  const pcw = section('Check a proof');
  await pcw.locator('input[name=file]').fill(pfile);
  assert.equal(await pcw.locator('.cmd code').innerText(), `poon proof check ${pfile} -root ${bare}`);
  await pcw.locator('button[type=submit]').click();
  await pcw.locator('.run-status.bad').waitFor();
  assert.match(await pcw.locator('.area').innerText(), /does not list series/);
  await setWhere({ root: '', policy: '' });

  // G9-06 and G9-07 (GUI R15 A, D489): the credit path's reads, each drawn
  // from what poon printed, compared with poon's own reply.
  await reopenCredits();
  const ph = section('A pool\'s history');
  await ph.locator('input[name=pool]').fill('1');
  await ph.locator('input[name=heads]').fill('8');
  assert.equal(await ph.locator('.cmd code').innerText(), 'poon history -pool 1 -heads 8');
  await ph.locator('button[type=submit]').click();
  const phv = ph.locator('.pool-history-view');
  await phv.waitFor();
  const phCli = JSON.parse(poon(['history', '-pool', '1', '-heads', '8']));
  assert.equal(await phv.locator('table.pool-history-entries tbody tr').count(), phCli.entries.length);
  await phv.locator(`dt:text-is("Selected tip") + dd code[title="${phCli.tip}"]`).waitFor();
  assert.equal(await phv.locator('dt:text-is("Weight") + dd').innerText(), String(phCli.weight));
  assert.match(await phv.locator('table.pool-history-entries tbody').innerText(), /credit 7 \(1 transaction\)/);
  assert.equal(await phv.locator('table.pool-history-heads tbody tr').count(), phCli.heads.length);
  await ph.locator('details.raw').waitFor({ state: 'attached' });
  // A reply that says there is more offers the next page, by -after.
  const nextLine = await page.evaluate(async () => {
    const { poolHistoryView } = await import('/views/credits.js');
    const v = poolHistoryView({ pool: 1, entries: [{ hash: 'ab'.repeat(32), credit_entries: [] }], more: true }, h => { const p = document.createElement('p'); p.className = 'next'; p.textContent = h; return p; });
    return v.querySelector('p.next').textContent;
  });
  assert.equal(nextLine, 'ab'.repeat(32));
  const cc = section('A credit\'s chain');
  await cc.locator('input[name=serial]').fill('7');
  await cc.locator('button[type=submit]').click();
  const ccv = cc.locator('.credit-chain-view');
  await ccv.waitFor();
  const ccCli = JSON.parse(poon(['credit', 'chain', '-serial', '7']));
  assert.equal(await ccv.locator('dt:text-is("Credit") + dd').innerText(), ccCli.credit_id);
  assert.equal(await ccv.locator('dt:text-is("Credit entries in the chain") + dd').innerText(), String(ccCli.length));
  await ccv.locator(`dt:text-is("Head (newest credit entry)") + dd code[title="${ccCli.head}"]`).waitFor();
  const ll = section('Layers at a level');
  await ll.locator('select[name=level]').selectOption('pool-entry');
  await ll.locator('input[name=target]').fill(phCli.tip);
  await ll.locator('input[name=pool]').fill('1');
  assert.equal(await ll.locator('.cmd code').innerText(), `poon layers -level pool-entry -target ${phCli.tip} -pool 1`);
  await ll.locator('button[type=submit]').click();
  const llv = ll.locator('.level-layers-view');
  await llv.waitFor();
  const llCli = JSON.parse(poon(['layers', '-level', 'pool-entry', '-target', phCli.tip, '-pool', '1']));
  assert.equal(await llv.locator('dt:text-is("Weight of its layers") + dd').innerText(), String(llCli.weight));
  assert.equal(await llv.locator('table.level-layers-nonces tbody tr').count(), llCli.nonces.length);
  const st = section('What protects a payment');
  const payTid = credCheck.holdings[0].tid;
  await st.locator('input[name=serial]').fill('7');
  await st.locator('input[name=tid]').fill(payTid);
  assert.equal(await st.locator('input[name=threshold]').isVisible(), false, 'no threshold without a level');
  await st.locator('select[name=at]').selectOption('credit-entry');
  await st.locator('input[name=threshold]').fill('1');
  assert.equal(await st.locator('.cmd code').innerText(), `poon settlement -serial 7 -tid ${payTid} -at credit-entry -threshold 1`);
  await st.locator('button[type=submit]').click();
  const stv = st.locator('.settlement-view');
  await stv.waitFor();
  const stCli = JSON.parse(poon(['settlement', '-serial', '7', '-tid', payTid, '-at', 'credit-entry', '-threshold', '1']));
  assert.equal(await stv.locator('dt:text-is("Highest level it rests on") + dd').innerText(), stCli.level);
  assert.equal(await stv.locator('dt:text-is("Bar (the safe bound)") + dd').innerText(), String(stCli.bar));
  assert.equal(await stv.locator('dt:text-is("Settled") + dd').innerText(), `${stCli.settled ? 'yes' : 'no'} (at the credit-entry level, against 1)`);
  await stv.locator('.settlement-no-rival').waitFor();

  // G9-13 (D490): the building choices, read and set through poon policy
  // build; a running node takes them at once.
  await page.click('nav a[data-id=policies]');
  const bv = section('Building choices');
  await bv.locator('.build-view').waitFor();
  assert.equal(await bv.locator('dt:text-is("Builds credit entries") + dd').innerText(), 'yes');
  const bs = section('Set building choices');
  await bs.locator('select[name=creditEntries]').selectOption('off');
  await bs.locator('select[name=rivals]').selectOption('weight');
  assert.equal(await bs.locator('.cmd code').innerText(), 'poon policy build -credit-entries off -rivals weight');
  page.once('dialog', d => d.accept());
  await bs.locator('button[type=submit]').click();
  await bs.locator('.run-status.ok').waitFor();
  await bv.locator('dt:text-is("Builds credit entries") + dd', { hasText: 'no' }).waitFor();
  assert.match(await bv.locator('.build-view').innerText(), /name\s+weight/);
  const built = JSON.parse(poon(['policy', 'build'])).build;
  assert.equal(built.no_credit_entries, true);
  assert.equal(built.rivals, 'weight');
  poon(['policy', 'build', '-credit-entries', 'on', '-rivals', 'transactions']);
  // GUI-043: the for list's pools and credits are uint64; the card shows
  // them exact above 2^53, as poon prints them, since -for replaces the
  // list and a person copies the card's numbers into it.
  const forSeries = JSON.parse(credProof).series;
  poon(['policy', 'build', '-for', `${forSeries}/credits=9007199254740993,18446744073709551615`]);
  await page.click('nav a[data-id=history]');
  await page.click('nav a[data-id=policies]');
  const bigFor = await section('Building choices').locator('.build-view').innerText();
  assert.match(bigFor, /9007199254740993/, 'a credit above 2^53 is shown exact');
  assert.match(bigFor, /18446744073709551615/, 'the largest uint64 credit is shown exact');
  assert.doesNotMatch(bigFor, /9007199254740992|18446744073709552000/, 'no rounded credit is shown');
  poon(['policy', 'build', '-for', 'all']);

  // Search with filters, on the History, reads
  // the credit path (G9-14, D506): a pool's pending transactions, by credit.
  await page.click('nav a[data-id=history]');
  const led = section('Search with filters');
  assert.equal(await led.locator('input[name=from]').isVisible(), false, 'From pool is for the pools only');
  await led.locator('select[name=what]').selectOption('pending-pool');
  await led.locator('input[name=pool]').fill('1');
  assert.equal(await led.locator('.cmd code').innerText(), 'poon pending -pool 1');
  await led.locator('button[type=submit]').click();
  await led.locator('.run-status.ok').waitFor();
  assert.match(await led.locator('.area').innerText(), /"?count"?\s*:?\s*\d/);
  // A page of the pools that says there is more offers the next one.
  await led.locator('select[name=what]').selectOption('pools');
  await led.locator('input[name=limit]').fill('1');
  assert.equal(await led.locator('.cmd code').innerText(), 'poon pools -limit 1');
  await led.locator('button[type=submit]').click();
  await led.locator('button.read-next', { hasText: 'Next pools (from 1)' }).click();
  await led.locator('.cmd code', { hasText: 'poon pools -from 1 -limit 1' }).waitFor();
  if (shots) await page.screenshot({ path: join(shots, 'history-filters-pools.png'), fullPage: true });
  await page.click('nav a[data-id=watch]');

  // The tid in a row links to the History view, which runs poon tx on it (R41).
  await live.locator(`tr.ev-tx a.lookup[href*="${tid}"]`).first().click();
  await page.locator('.history-cmds .cmd code', { hasText: `poon tx ${tid}` }).first().waitFor();
  await page.waitForLoadState('networkidle', { timeout: 5000 }).catch(() => {});
  assert.equal(await page.locator('.history-body .history-not-found').count(), 0, 'the claim is on its credit');
  // The Pools view's lookups run poon unspent and poon tx (Source GREEN-008).
  await page.click('nav a[data-id=pools]');
  // Both read the credit path (G9-14, D506): credit 7 is on it.
  const pay = section('Where a payment stands');
  await pay.locator('label', { hasText: 'Transaction id' }).locator('input').fill(payTid);
  await pay.locator('label', { hasText: 'Credit serial' }).locator('input').fill('7');
  assert.equal(await pay.locator('.cmd code').innerText(), `poon tx -serial 7 ${payTid}`);
  await pay.locator('button[type=submit]').click();
  await pay.locator('.settlement-view dt:text-is("Bar (the safe bound)")').waitFor();
  const hold = section('Holdings of a credit');
  await hold.locator('label', { hasText: 'Credit serial' }).locator('input').fill('7');
  assert.equal(await hold.locator('.cmd code').innerText(), 'poon unspent -serial 7');
  await hold.locator('button[type=submit]').click();
  await hold.locator('.run-status.ok').waitFor();
  // Its address links to the History view's address (R41).
  await hold.locator('a.lookup[href^="#/history?address="]').first().click();
  await page.locator('.history-balance').waitFor();

  // Search with filters: unspent portions of one credit.
  await page.click('nav a[data-id=history]');
  // The view mounts again from the address screen: wait for its pools.
  await page.locator('.crumbs', { hasText: /^Pools$/ }).waitFor();
  const filt = section('Search with filters');
  // Chosen again until the line follows it: the view may still be
  // mounting from the address screen when it is first chosen.
  await until(async () => {
    await filt.locator('select[name=what]').selectOption('unspent');
    return /^poon unspent/.test(await filt.locator('.cmd code').innerText());
  }, 'the line to follow Show');
  await filt.locator('input[name=serial]').fill('7');
  assert.equal(await filt.locator('.cmd code').innerText(), 'poon unspent -serial 7');
  await filt.locator('button[type=submit]').click();
  await filt.locator('.run-status.ok').waitFor();
  await filt.locator('a.lookup[href^="#/history?address="]').first().waitFor();
  if (shots) await page.screenshot({ path: join(shots, 'history-filters.png'), fullPage: true });

  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Stop node")');
  await nodeStopped(page);
  assert.deepEqual(errors, [], 'no page errors');
  console.log('gui watch e2e: ok');
} finally {
  await close();
}
