// End-to-end check of GUI-038: the screens say which network they act on.
// With Settings empty the header used to read "default node policy" for a
// test node and a real one alike. Now a badge names the network, from the
// node policy poon reads, and the Pay, Claim and Bounty Pay confirms say it.
//
//   node gui/e2e/network.mjs PATH/TO/poon-gui
import { execFileSync } from 'node:child_process';
import assert from 'node:assert/strict';
import { launch } from './lib.mjs';

const bin = process.argv[2];
const { env, page, errors, close } = await launch(bin);
const poon = args => execFileSync(bin, ['poon', ...args], { env }).toString();
const badge = page.locator('#network');
const section = title => page.locator('section.panel', { has: page.locator('h2', { hasText: title }) });

try {
  // A fresh home has no node policy: no badge.
  await page.locator('#main h1').first().waitFor();
  assert.equal(await badge.isHidden(), true, 'no badge before a node policy exists');

  // Getting started → Set up a test node: the test network badge.
  await page.goto(page.url().split('#')[0] + '#/start');
  const policyStep = page.locator('li.step-policy');
  await policyStep.locator('button', { hasText: 'Set up a test node' }).click();
  await badge.filter({ hasText: 'Test network: coins are worth nothing' }).waitFor();
  assert.match(await badge.getAttribute('class'), /network-test/);
  assert.equal(await page.locator('#where').innerText(), 'default node policy');

  // A confirm that spends names the network. Each is dismissed: nothing runs.
  const confirmOf = async (form, fill) => {
    let msg = null;
    const onDialog = d => { msg = d.message(); d.dismiss(); };
    page.once('dialog', onDialog);
    await fill(form);
    await form.locator('button[type=submit]').click();
    for (let i = 0; i < 50 && msg === null; i++) await page.waitForTimeout(20);
    return msg;
  };
  await page.click('nav a[data-id=wallet]');
  const pay = section('Pay');
  const payTest = await confirmOf(pay.first(), async f => {
    await f.locator('label', { hasText: 'To address' }).locator('input').fill('ab12');
    await f.locator('label', { hasText: 'Amount' }).locator('input').fill('5');
  });
  assert.match(payTest, /^On the test network: these coins are worth nothing\.\n\nRun poon wallet pay /);
  const claimTest = await confirmOf(section('Claim a credit'), async f => {
    await f.locator('label', { hasText: 'Credit serial' }).locator('input').fill('3');
  });
  assert.match(claimTest, /^On the test network: these coins are worth nothing\.\n\nRun poon wallet claim /);
  await page.click('nav a[data-id=bounty]');
  const bpay = await confirmOf(section('Pay a claim'), async f => {
    await f.locator('label', { hasText: 'Offer id' }).locator('input').fill('ab12');
  });
  assert.match(bpay, /^On the test network: these coins are worth nothing\.\n\nRun poon bounty pay /);
  // A confirm that spends nothing is as it was.
  const cancel = await confirmOf(section('Cancel an offer'), async f => {
    await f.locator('label', { hasText: 'Offer id' }).locator('input').fill('ab12');
  });
  assert.match(cancel, /^Run poon bounty cancel /);

  // Then Set up this node: the real node policy becomes current. The badge
  // turns to the real network, and Getting started says so.
  await page.goto(page.url().split('#')[0] + '#/start');
  await policyStep.locator('button', { hasText: 'Set up this node' }).click();
  await policyStep.locator('.real-note', { hasText: 'The screens now use the real network' }).waitFor();
  await badge.filter({ hasText: 'Real network' }).waitFor();
  assert.match(await badge.getAttribute('class'), /network-real/);
  await page.click('nav a[data-id=wallet]');
  const payReal = await confirmOf(section('Pay').first(), async () => {});
  assert.match(payReal, /^On the real network\.\n\nRun poon wallet pay\b/);

  // Settings' Node policy testnet points the screens back at the test node.
  await page.click('nav a[data-id=settings]');
  await page.locator('label', { hasText: 'Node policy' }).locator('input').fill('testnet');
  await page.click('button:has-text("Save")');
  await badge.filter({ hasText: 'Test network' }).waitFor();
  await page.locator('label', { hasText: 'Node policy' }).locator('input').fill('');
  await page.click('button:has-text("Save")');
  await badge.filter({ hasText: 'Real network' }).waitFor();

  // The node policy changes outside this page, in a shell or another tab
  // (GUI-039). A money confirm reads the network again before it asks,
  // and the badge does when the page is shown or focused.
  poon(['policy', 'use', 'testnet']);
  await page.click('nav a[data-id=wallet]');
  assert.equal(await badge.innerText(), 'Real network', 'the badge has not looked again yet');
  const payAfter = await confirmOf(section('Pay').first(), async () => {});
  assert.match(payAfter, /^On the test network: these coins are worth nothing\.\n\nRun poon wallet pay\b/);
  await badge.filter({ hasText: 'Test network' }).waitFor();
  // Wallet Submit sends a co-signed payment, so it names the network too.
  const submitQ = await confirmOf(section('Submit a co-signed payment'), async f => {
    await f.locator('input').first().fill('pay.json');
  });
  assert.match(submitQ, /^On the test network: these coins are worth nothing\.\n\nRun poon wallet submit /);
  poon(['policy', 'use', 'default']);
  await page.evaluate(() => window.dispatchEvent(new Event('focus')));
  await badge.filter({ hasText: 'Real network' }).waitFor();

  // What is confirmed is what runs (GUI-040): the network is read again
  // before Pay's confirm, and typing during that wait changes nothing.
  // The read is held until "00" has been typed after "5" and Enter.
  let release;
  const netReads = [];
  const held = new Promise(res => { release = res; });
  const hold = async route => {
    const req = route.request().postDataJSON();
    if (req && req.args && req.args[0] === 'policy' && req.args[1] === 'export') { netReads.push(req.args.join(' ')); await held; }
    await route.continue();
  };
  await page.route('**/api/run', hold);
  const payForm = section('Pay').first();
  await payForm.locator('label', { hasText: 'To address' }).locator('input').fill('ab12');
  const amount = payForm.locator('label', { hasText: 'Amount' }).locator('input');
  await amount.fill('5');
  let asked = null;
  page.once('dialog', d => { asked = d.message(); d.accept(); });
  await amount.press('Enter');
  await page.keyboard.type('00');
  release();
  await payForm.locator('.run-status').first().waitFor();
  await page.unroute('**/api/run', hold);
  // The network is poon's answer to policy export -network (D229, GC-10, D552), not the whole policy.
  assert.ok(netReads.length > 0 && netReads.every(l => /^policy export -network( |$)/.test(l)), `network reads: ${netReads.join('; ')}`);
  for (let i = 0; i < 100 && asked === null; i++) await page.waitForTimeout(20);
  assert.match(asked, /-amount 5\b/, 'the confirm shows the amount as typed before Enter');
  const jobs = await page.evaluate(async () => (await (await fetch('/api/jobs')).json()));
  const paid = jobs.reverse().find(j => j.args[0] === 'wallet' && j.args[1] === 'pay');
  assert.equal(paid.args[paid.args.indexOf('-amount') + 1], '5', 'the job runs the confirmed amount');

  // A network read that never answers does not leave a money form locked:
  // after the wait (10 s, shortened here) the confirm says the network
  // could not be read, and the form takes typing again (GUI/Red note, #442).
  await page.evaluate(async () => (await import('/network.js')).setReadWait(300));
  const never = async route => {
    const req = route.request().postDataJSON();
    if (req && req.args && req.args[0] === 'policy' && req.args[1] === 'export') return; // no answer
    await route.continue();
  };
  await page.route('**/api/run', never);
  let stuck = null;
  page.once('dialog', d => { stuck = d.message(); d.dismiss(); });
  await payForm.locator('button[type=submit]').click();
  for (let i = 0; i < 150 && stuck === null; i++) await page.waitForTimeout(20);
  assert.match(stuck || '', /^Which network this acts on could not be read\.\n\nRun poon wallet pay\b/);
  assert.equal(await payForm.locator('form.fields').evaluate(f => f.inert), false, 'the form is unlocked');
  await page.unroute('**/api/run', never);
  await page.evaluate(async () => { const n = await import('/network.js'); n.setReadWait(10000); await n.refresh(); });
  await badge.filter({ hasText: 'Real network' }).waitFor();

  // At 360 px the wallet picker's fields stay inside its panel (GUI/Red
  // note, #442): the panel's clip cuts nothing.
  await page.setViewportSize({ width: 360, height: 800 });
  const pickBox = await page.locator('section.wallet-pick').boundingBox();
  for (const n of ['wallet-file', 'wallet-series']) {
    const b = await page.locator(`section.wallet-pick input[name=${n}]`).boundingBox();
    assert.ok(b.x + b.width <= pickBox.x + pickBox.width + 0.5, `${n} ends inside the panel at 360 px (${b.x + b.width} > ${pickBox.x + pickBox.width})`);
  }
  await page.setViewportSize({ width: 1280, height: 800 });

  // Overlapping reads (GUI-041): every read takes 300 ms, the policy turns
  // to the test node outside the page, and a focus read starts while Pay's
  // own read runs. Pay's read ends first and is overtaken; the confirm must
  // still name the network as it is now, not the badge's old answer.
  const slowRead = async route => {
    const req = route.request().postDataJSON();
    if (req && req.args && req.args[0] === 'policy' && req.args[1] === 'export') await new Promise(res => setTimeout(res, 300));
    await route.continue();
  };
  await page.route('**/api/run', slowRead);
  assert.equal(await badge.innerText(), 'Real network');
  poon(['policy', 'use', 'testnet']);
  let overlapped = null;
  page.once('dialog', d => { overlapped = d.message(); d.dismiss(); });
  await payForm.locator('button[type=submit]').click();
  await page.waitForTimeout(100);
  await page.evaluate(() => window.dispatchEvent(new Event('focus')));
  for (let i = 0; i < 150 && overlapped === null; i++) await page.waitForTimeout(20);
  assert.match(overlapped || '', /^On the test network: these coins are worth nothing\.\n\nRun poon wallet pay\b/, 'an overtaken read answers with the newest');
  poon(['policy', 'use', 'default']);
  await page.evaluate(async () => (await import('/network.js')).refresh());
  await badge.filter({ hasText: 'Real network' }).waitFor();
  await page.unroute('**/api/run', slowRead);

  // A Simulate run that tested nothing does not say the nodes agreed.
  const verdicts = await page.evaluate(async () => {
    const { simVerdict } = await import('/views/crypto.js');
    const text = o => simVerdict(o).map(p => p.textContent).join(' | ');
    return [text({ agree: true, conserve: true, included: 0, vacuous: true }), text({ agree: true, conserve: true, included: 3, interrupted: true }),
      text({ agree: true, conserve: true, included: 4 }), text({ agree: false, conserve: true, included: 0, vacuous: true }),
      // A partition (CO-10, D623): the verdict is winner == heavier_side.
      text({ agree: true, conserve: true, heavier_side: 1, winner: 1, paid: 67 }), text({ agree: true, conserve: true, heavier_side: 1, winner: 0, paid: 5 }),
      text({ agree: true, conserve: true, included: 4, tied: 2 })];
  });
  assert.doesNotMatch(verdicts[0], /every node agreed|no coins were made or lost/);
  assert.match(verdicts[0], /agreement and conservation were not tested/);
  assert.match(verdicts[1], /agreement and conservation were not tested/);
  assert.match(verdicts[2], /every node agreed on every pool; no coins were made or lost; 4 payments included/);
  assert.match(verdicts[4], /no coins were made or lost; the network ended on the heavier side; 67 payments paid\.$/);
  assert.match(verdicts[5], /the network did NOT end on the heavier side/);
  assert.match(verdicts[6], /4 payments included; 2 pools tied \(different tips of the same weight\)\.$/);
  assert.match(verdicts[3], /the nodes did NOT agree; conservation was not tested/);

  assert.deepEqual(errors, [], 'no page errors');
  console.log('gui network e2e: ok');
} finally {
  await close();
}
