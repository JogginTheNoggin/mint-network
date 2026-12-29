// End-to-end check of a series that grows on a running node (D166, D235):
// the Series that grow panel, a claim on a batch that does not exist yet
// shown as waiting, Add a release (a picked file, sent as -), and the
// panel after; then a series whose batches name their own pools, with a
// rival version of a batch, in Batches of a series (G9-04).
// Usage: node gui/e2e/variable.mjs path/to/poon-gui
import { join } from 'node:path';
import { writeFileSync } from 'node:fs';
import { spawnSync } from 'node:child_process';
import assert from 'node:assert/strict';
import { launch, nodeStopped } from './lib.mjs';

const bin = process.argv[2];
if (!bin) { console.error('usage: node gui/e2e/variable.mjs POON_GUI_BINARY'); process.exit(2); }

const { home, env, page, errors, close } = await launch(bin);
const section = title => page.locator('section.panel', { has: page.locator('h2', { hasText: title }) }).first();
const poon = (...args) => {
  const r = spawnSync(bin, ['poon', ...args], { env });
  assert.equal(r.status, 0, `poon ${args.join(' ')}: ${r.stderr}`);
  return String(r.stdout);
};

try {
  // An issuer, a series of batches of one pool of 4 credits with no limit
  // on batches, signed, and its batch 2 released: all made by poon, as an
  // issuer would. Batch 0 is implied.
  const seed = join(home, 'issuer-seed');
  writeFileSync(seed, '5e'.repeat(32));
  const issuer = JSON.parse(poon('keygen', '-seed-file', seed)).address;
  const params = join(home, 'series.json');
  writeFileSync(params, poon('series', 'new', '-pool-size', '4', '-min-pools', '1', '-max-pools', '1', '-max-batches', 'none', '-issuer', issuer));
  const signed = join(home, 'signed.json');
  writeFileSync(signed, poon('series', 'sign', params, '-seed-file', seed));
  const b2 = join(home, 'batch-2.json');
  writeFileSync(b2, poon('batch', 'new', params, '-batch', '2'));
  const release = poon('batch', 'sign', params, b2, '-seed-file', seed);
  poon('init', '-series', signed, '-listen', '127.0.0.1:0', '-p2p', 'off');

  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Start node")');
  await page.locator('.live-out', { hasText: 'rpc: listening' }).waitFor();
  const vs = section('Series that grow');
  assert.equal(await vs.locator('.cmd code').innerText(), `poon series followed`);
  // Before any release: batch 0 only, batch 1 next, 4 credits.
  for (let i = 0; !(await vs.locator('table.variable-series').count()); i++) {
    assert.ok(i < 40, 'the Series that grow panel never drew its table');
    await vs.locator('button:has-text("Refresh")').click();
    await page.waitForTimeout(250);
  }
  // While the node reloads the panel may show poon's error instead.
  const row = async () => (await vs.locator('table.variable-series tbody tr').count()) ? vs.locator('table.variable-series tbody tr').first().innerText() : '';
  assert.match(await row(), /\t1\t1\t4\t/, 'one batch, batch 1 next, 4 credits');

  // A claim on serial 9 (batch 2) waits for a release: poon says so, and
  // the GUI shows it as waiting, not as a failure.
  await page.click('nav a[data-id=pools]');
  const rival = section('Build a rival claim');
  await rival.locator('input[name=serial]').fill('9');
  await rival.locator('input[name=parent]').fill('root');
  await rival.locator('button[type=submit]').click();
  const ask = rival.locator('form.ask');
  await ask.waitFor();
  await ask.locator('input').fill('a1'.repeat(32));
  await ask.locator('input').press('Enter');
  await rival.locator('.run-status.waiting', { hasText: 'waiting for a release (exit 3)' }).waitFor();

  // Add a release: the file picked in the browser goes to poon as -.
  await page.click('nav a[data-id=node]');
  const add = section('Add a release');
  await add.locator('input[name=pick]').setInputFiles({ name: 'release-2.json', mimeType: 'application/json', buffer: Buffer.from(release) });
  assert.equal(await add.locator('.cmd code').innerText(), `poon batch add -`);
  page.once('dialog', d => d.accept());
  await add.locator('button[type=submit]').click();
  await add.locator('.run-status.ok').waitFor();
  // The line over the result says what the node did with it, from poon's
  // in_place or reloading (GUI-GREEN-053).
  assert.match(await add.locator('.result .applied').innerText(), /^Saved to node\.json; the running node (applied it at once, with no reload|is reloading to apply it)\.$/);
  // The node follows batches 1 and 2 (the release proves batch 1); the
  // panel then says so.
  for (let i = 0; !/\t3\t3\t12\t/.test(await row()); i++) {
    assert.ok(i < 60, `the panel never showed batch 2 released: ${await row()}`);
    await vs.locator('button:has-text("Refresh")').click();
    await page.waitForTimeout(250);
  }
  assert.match(await row(), /batch 2$/, 'the newest release is batch 2');

  await page.click('button:has-text("Stop node")');
  await nodeStopped(page);

  // G9-04: a series whose batches name their own pools has a batch chain
  // and can have rival versions of a batch. Two releases of batch 0, of
  // one pool and of two, both signed by the issuer, are given to a node
  // under another node policy through Add a release (poon batch add);
  // Batches of a series then shows the chain and, with Versions, the
  // selected version and its rival, as poon batch list -versions prints.
  const own = join(home, 'own-series.json');
  writeFileSync(own, poon('series', 'new', '-pool-size', '4', '-min-pools', '1', '-max-pools', '2', '-max-batches', 'none', '-issuer', issuer));
  const ownSigned = join(home, 'own-signed.json');
  writeFileSync(ownSigned, poon('series', 'sign', own, '-seed-file', seed));
  const rels = [];
  for (const n of ['1', '2']) {
    const bf = join(home, `own-batch-0-${n}.json`);
    writeFileSync(bf, poon('batch', 'new', own, '-next', '-pools', n));
    rels.push(poon('batch', 'sign', own, bf, '-seed-file', seed));
  }
  const relList = join(home, 'own-releases.json');
  writeFileSync(relList, JSON.stringify([JSON.parse(rels[0])]));
  poon('init', '-policy', 'rival', '-series', ownSigned, '-listen', '127.0.0.1:0', '-p2p', 'off');
  await page.click('nav a[data-id=settings]');
  await page.locator('#main h1', { hasText: 'Settings' }).waitFor();
  await page.locator('#main label', { hasText: /^Node policy/ }).locator('input').fill('rival');
  await page.click('button:has-text("Save")');
  await page.locator('#where', { hasText: '-policy rival' }).waitFor();
  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Start node")');
  await page.locator('.live-out', { hasText: 'rpc: listening' }).waitFor();
  for (const [i, text] of rels.entries()) {
    const addOwn = section('Add a release');
    await addOwn.locator('input[name=pick]').setInputFiles({ name: `release-0-${i}.json`, mimeType: 'application/json', buffer: Buffer.from(text) });
    assert.equal(await addOwn.locator('.cmd code').innerText(), `poon batch add -policy rival -`);
    page.once('dialog', d => d.accept());
    await addOwn.locator('button[type=submit]').click();
    await addOwn.locator('.run-status.ok').waitFor();
  }
  await page.click('nav a[data-id=crypto]');
  const bl = section('Batches of a series');
  await bl.locator('input[name=file]').fill(own);
  await bl.locator('input[name=releases]').fill(relList);
  await bl.locator('input[name=versions]').check();
  assert.equal(await bl.locator('.cmd code').innerText(), `poon batch list ${own} -releases ${relList} -versions -policy rival`);
  const want = JSON.parse(poon('batch', 'list', own, '-releases', relList, '-versions', '-policy', 'rival'));
  assert.equal(want.versions.filter(v => v.batch === 0).length, 2, 'the node holds two versions of batch 0');
  await bl.locator('button[type=submit]').click();
  await bl.locator('table.batches tbody tr').first().waitFor();
  assert.match(await bl.locator('table.batches tbody tr').first().innerText(), /^0\t0 to 3\t0 to 0\t/, 'batch 0 of the release given: credits 0 to 3 in pool 0');
  const vt = bl.locator('table.versions');
  await vt.waitFor();
  assert.equal(await vt.locator('tbody tr').count(), want.versions.length, 'one row a version');
  assert.equal(await vt.locator('tbody tr', { hasText: 'selected' }).count(), 1, 'one selected version');
  assert.equal(await vt.locator('tbody tr .rival').count(), 1, 'and its rival');
  // Each version's batch id is whole in its title and copies on a click (GC-18, D551).
  for (const v of want.versions) await vt.locator(`code.hex[title^="${v.batch_id}"]`).first().waitFor();
  assert.match(await bl.locator('.batch-versions p.hint').innerText(), /Click a version's batch id to copy it whole/);
  assert.match(await bl.locator('.batch-versions p.hint').innerText(), /^Rival versions of batch 0: the node follows the selected version/);
  // G9-12: follow batch 0 of that series whole, by its number.
  await page.click('nav a[data-id=node]');
  const fm = section('Follow more');
  await fm.locator('input[name=series]').fill(want.series_id);
  await fm.locator('input[name=batch]').fill('0');
  await fm.locator('input[name=replace]').check();
  assert.equal(await fm.locator('.cmd code').innerText(), `poon follow -policy rival -series ${want.series_id} -batch 0 -replace`);
  await fm.locator('button[type=submit]').click();
  await fm.locator('.run-status.ok').waitFor();
  assert.deepEqual(JSON.parse(poon('follow', '-policy', 'rival')).follow, [{ series: want.series_id, batches: [0] }], 'the node follows batch 0 of the series, whole');
  await section('What the node follows').locator('button:has-text("Refresh")').click();
  await section('What the node follows').locator('.follow-view', { hasText: 'batches' }).waitFor();
  assert.equal(await section('What the node follows').locator('.follow-skipped').count(), 0, 'no batch left out');
  // G9-13 (D427): batches the running node left out of the follow budget
  // are named as poon prints them, from a reply shaped as poon follow's.
  const skippedView = await page.evaluate(async () => {
    const { followView } = await import('/views/node.js');
    const v = followView({ follow: [], pools: [], skipped: ['series ab12: batch 7: 5000 pools pass the 4096 sections left'] });
    return { note: v.querySelector('.follow-skipped p').textContent, items: [...v.querySelectorAll('.follow-skipped li')].map(l => l.textContent) };
  });
  assert.match(skippedView.note, /^The running node did not follow this batch: batches followed by number share one budget/);
  assert.deepEqual(skippedView.items, ['series ab12: batch 7: 5000 pools pass the 4096 sections left']);
  await page.click('button:has-text("Stop node")');
  await nodeStopped(page);

  // G9-08: claims on open and closed batches. A series that allows closed
  // batches: batch 0 is closed to another key's address, batch 1 is open.
  // Claim a credit says which kind each credit's batch is, from the
  // releases poon series followed prints; the open claim goes through and
  // poon's refusal of the closed one is shown as printed.
  const otherSeed = join(home, 'other-seed');
  writeFileSync(otherSeed, '7f'.repeat(32));
  const other = JSON.parse(poon('keygen', '-seed-file', otherSeed)).address;
  const cs = join(home, 'closed-series.json');
  writeFileSync(cs, poon('series', 'new', '-pool-size', '4', '-min-pools', '1', '-max-pools', '1', '-max-batches', 'none', '-closed', '-issuer', issuer));
  const csSigned = join(home, 'closed-signed.json');
  writeFileSync(csSigned, poon('series', 'sign', cs, '-seed-file', seed));
  const cb0 = join(home, 'closed-batch-0.json');
  writeFileSync(cb0, poon('batch', 'new', cs, '-next', '-pools', '1', '-claim', other));
  const cr0 = poon('batch', 'sign', cs, cb0, '-seed-file', seed);
  const cr0List = join(home, 'closed-releases.json');
  writeFileSync(cr0List, JSON.stringify([JSON.parse(cr0)]));
  const cb1 = join(home, 'closed-batch-1.json');
  writeFileSync(cb1, poon('batch', 'new', cs, '-next', '-pools', '1', '-releases', cr0List));
  const cr1 = poon('batch', 'sign', cs, cb1, '-seed-file', seed, '-releases', cr0List);
  poon('init', '-policy', 'closed', '-series', csSigned, '-listen', '127.0.0.1:0', '-p2p', 'off');
  for (const rel of [cr0, cr1]) {
    const rf = join(home, 'closed-release.json');
    writeFileSync(rf, rel);
    poon('batch', 'add', '-policy', 'closed', rf);
  }
  const pass = join(home, 'pass');
  writeFileSync(pass, 'pw');
  const wfile = join(home, 'closed-wallet.json');
  poon('wallet', 'create', '-wallet', wfile, '-passphrase-file', pass);
  await page.click('nav a[data-id=settings]');
  await page.locator('#main h1', { hasText: 'Settings' }).waitFor();
  await page.locator('#main label', { hasText: /^Node policy/ }).locator('input').fill('closed');
  await page.click('button:has-text("Save")');
  await page.locator('#where', { hasText: '-policy closed' }).waitFor();
  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Start node")');
  await page.locator('.live-out', { hasText: 'rpc: listening' }).waitFor();
  await page.click('nav a[data-id=wallet]');
  await page.fill('.wallet-pick input', wfile);
  const cl = section('Claim a credit');
  const kind = cl.locator('p.batch-kind');
  await cl.locator('input[name=serial]').fill('1');
  await kind.waitFor();
  assert.equal(await kind.innerText(), `Credit 1 is in batch 0, a closed batch: every claim in it pays its claim address ${other.slice(0, 16)}…, so only the wallet holding that address's key can claim it.`);
  await cl.locator('input[name=serial]').fill('5');
  await kind.filter({ hasText: 'open batch' }).waitFor();
  assert.equal(await kind.innerText(), 'Credit 5 is in batch 1, an open batch: anyone can claim it, and the claim pays this wallet\'s address.');
  const claimOnce = async () => {
    page.once('dialog', d => d.accept());
    await cl.locator('button[type=submit]').click();
    const ask = cl.locator('form.ask');
    await ask.waitFor();
    await ask.locator('input').fill('pw');
    await ask.locator('input').press('Enter');
  };
  await claimOnce();
  await cl.locator('.run-status.ok').waitFor();
  await cl.locator('input[name=serial]').fill('1');
  await kind.filter({ hasText: 'closed batch' }).waitFor();
  await claimOnce();
  await cl.locator('.run-status.bad').waitFor();
  assert.match(await cl.locator('.area').innerText(), /the credit is in a closed batch, whose claim pays only the batch's claim address/, 'poon\'s refusal is shown as printed');
  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Stop node")');
  await nodeStopped(page);

  // GUI-045: pool numbers above 2^53 stay exact. A series whose batch 0
  // holds 2^53+1 pools has pool 9007199254740993 in batch 1. After Build a
  // credit entry there, Add a layer to it names that pool, not
  // 9007199254740992 (the build reply is read with parseJSON), and Search
  // with filters offers the next page of pools from the exact pool. The
  // releases list is written as text: JSON.stringify would round it.
  const BIG_POOL = '9007199254740993', BIG_SERIAL = '36028797018963974';
  const bs = join(home, 'big-series.json');
  writeFileSync(bs, poon('series', 'new', '-pool-size', '4', '-min-pools', '1', '-max-pools', 'none', '-max-batches', 'none', '-issuer', issuer));
  const bsSigned = join(home, 'big-signed.json');
  writeFileSync(bsSigned, poon('series', 'sign', bs, '-seed-file', seed));
  const bb0 = join(home, 'big-batch-0.json');
  writeFileSync(bb0, poon('batch', 'new', bs, '-next', '-pools', BIG_POOL));
  const br0 = poon('batch', 'sign', bs, bb0, '-seed-file', seed);
  const br0List = join(home, 'big-releases.json');
  writeFileSync(br0List, `[${br0}]`);
  const bb1 = join(home, 'big-batch-1.json');
  writeFileSync(bb1, poon('batch', 'new', bs, '-next', '-pools', '1', '-releases', br0List));
  const br1 = poon('batch', 'sign', bs, bb1, '-seed-file', seed, '-releases', br0List);
  poon('init', '-policy', 'big', '-series', bsSigned, '-listen', '127.0.0.1:0', '-p2p', 'off');
  for (const rel of [br0, br1]) {
    const rf = join(home, 'big-release.json');
    writeFileSync(rf, rel);
    poon('batch', 'add', '-policy', 'big', rf);
  }
  await page.click('nav a[data-id=settings]');
  await page.locator('#main h1', { hasText: 'Settings' }).waitFor();
  await page.locator('#main label', { hasText: /^Node policy/ }).locator('input').fill('big');
  await page.click('button:has-text("Save")');
  await page.locator('#where', { hasText: '-policy big' }).waitFor();
  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Start node")');
  await page.locator('.live-out', { hasText: 'rpc: listening' }).waitFor();
  const bigSeed = join(home, 'big-claim-seed');
  writeFileSync(bigSeed, 'a1'.repeat(32));
  assert.equal(JSON.parse(poon('claim', '-policy', 'big', '-serial', BIG_SERIAL, '-seed-file', bigSeed)).tid.length, 64, 'the claim is pending');
  await page.click('nav a[data-id=pools]');
  const bc = section('Build a credit entry');
  await bc.locator('input[name=serial]').fill(BIG_SERIAL);
  await bc.locator('button[type=submit]').click();
  await bc.locator('.run-status.ok').waitFor();
  assert.match(await bc.locator('.result').innerText(), new RegExp(`^pool\n${BIG_POOL}$`, "m"), "the reply names the exact pool");
  await bc.locator('.build-next button', { hasText: 'Add a layer to it' }).click();
  const lf = section('Add a layer');
  assert.equal(await lf.locator('input[name=pool]').inputValue(), BIG_POOL, 'Add a layer names the exact pool');
  assert.match(await lf.locator('.cmd code').innerText(), new RegExp(`^poon work -policy big -pool ${BIG_POOL} -level credit-entry -target [0-9a-f]{64}`), 'and so does its command line');
  await page.click('nav a[data-id=history]');
  const fs = section('Search with filters');
  await fs.locator('select[name=what]').selectOption('pools');
  await fs.locator('input[name=from]').fill('9007199254740991');
  await fs.locator('input[name=limit]').fill('2');
  await fs.locator('button[type=submit]').click();
  await fs.locator('.read-next').waitFor();
  assert.equal(await fs.locator('.read-next').innerText(), `Next pools (from ${BIG_POOL})`, 'the next page starts at the exact pool');
  await fs.locator('.read-next').click();
  await fs.locator('.cmd code', { hasText: `poon pools -policy big -from ${BIG_POOL} -limit 2` }).waitFor();
  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Stop node")');
  await nodeStopped(page);
  assert.deepEqual(errors, [], 'no page errors');
  console.log('gui variable e2e: ok');
} finally {
  await close();
}
