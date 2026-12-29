// End-to-end check of the Work view against a real node: the devices and
// jobs poon grind lists, a job run and followed live with its plan and
// rate, Stop ending it as an interrupt does (exit 0), and a reload taking
// a running job up again, and SIGHUP reloading the node it hosts.
//
//   node gui/e2e/work.mjs PATH/TO/poon-gui [SCREENSHOT_DIR]
import { execFileSync } from 'node:child_process';
import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import assert from 'node:assert/strict';
import { launch, nodeStopped } from './lib.mjs';

const bin = process.argv[2];
const shots = process.argv[3];
const { env, pid, page, errors, close } = await launch(bin);
const poon = (args, extra = {}) => execFileSync(bin, ['poon', ...args], { env: { ...env, ...extra } }).toString();
const section = title => page.locator('section.panel', { has: page.locator('h2', { hasText: title }) }).first();

try {
  poon(['init', '-example', '-listen', '127.0.0.1:0', '-p2p', 'off']);
  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Start node")');
  await page.locator('.live-out', { hasText: 'rpc: listening' }).waitFor();

  await page.click('nav a[data-id=work]');
  // Devices: the table poon grind devices prints, with the CPU in it.
  // Drawn as a table (D208): the CPU row, which a node answered for, and
  // the line that no GPU was found, on a machine with none. A machine with
  // an OpenCL device (the CI runner has one) lists it instead, and then
  // has no such line.
  const devs = section('Devices');
  await devs.locator('table.grind-devices tr.device-cpu', { hasText: 'cpu' }).waitFor();
  await devs.locator('.devices-from', { hasText: 'running node' }).waitFor();
  if (await devs.locator('table.grind-devices tr.device-gpu').count()) assert.equal(await devs.locator('.devices-no-gpu').count(), 0, 'no "No GPU" line when a GPU is listed');
  else await devs.locator('.devices-no-gpu').waitFor();
  await devs.locator('details.raw').waitFor({ state: 'attached' });
  // A GPU row as poon prints one, drawn by the same code: its id, what auto
  // picks it for, and poon's note when it cannot grind. (GPU grinding is
  // tested only on a machine with one.)
  const drawn = await page.evaluate(async () => {
    const { devicesTable } = await import('/views/work.js');
    const t = devicesTable({ devices: [
      { id: 'cpu', kind: 'cpu', name: 'A CPU', threads: 4, hashes: ['sha256'], generic: true, auto_for: ['sha3-256'] },
      { id: 'gpu:0', kind: 'gpu', name: 'A GPU', hashes: ['sha256', 'sha512-256'], auto_for: ['sha256', 'sha512-256'] },
      { id: 'gpu:1', kind: 'gpu', name: 'Another GPU', hashes: [], note: 'no OpenCL driver' }], from_node: true });
    document.body.append(t); // innerText needs it laid out
    const out = { rows: [...t.querySelectorAll('tbody tr')].map(r => r.innerText), noGpu: !!t.querySelector('.devices-no-gpu') };
    t.remove();
    return out;
  });
  assert.deepEqual(drawn.rows, ['cpu\tA CPU\tsha256 (any other hash, slower)\tsha3-256\t4 threads', 'gpu:0\tA GPU\tsha256, sha512-256\tsha256, sha512-256\t', 'gpu:1\tAnother GPU\tnone\tnone\tno OpenCL driver']);
  assert.equal(drawn.noGpu, false, 'no "no GPU" line when one is listed');

  // A pending transaction, ground into an entry by a job on "pending".
  poon(['claim', '-serial', '5'], { POON_SEED: 'a1'.repeat(32) });
  const run = section('Run a job');
  const target = run.locator('input[name=target]');
  const forIn = run.locator('label', { hasText: /^For/ }).locator('input');
  await target.fill('pending');
  await forIn.fill('3s');
  assert.match(await run.locator('.cmd code').innerText(), /^poon grind run -for 3s pending$/);
  await run.locator('button:has-text("Run and follow")').click();
  await run.locator('tbody tr', { hasText: 'entry' }).first().waitFor({ timeout: 20000 });
  await run.locator('.run-status', { hasText: '(exit 0)' }).waitFor({ timeout: 30000 });

  // Layers on the tip: the plan poon picked, a rate, then its end.
  await target.fill('tip');
  await forIn.fill('4s');
  assert.match(await run.locator('.cmd code').innerText(), /^poon grind run -for 4s tip$/);
  await run.locator('button:has-text("Run and follow")').click();
  await run.locator('.grind-plan', { hasText: 'device' }).waitFor({ timeout: 20000 });
  await run.locator('.rate-chart').waitFor({ timeout: 20000 });
  // The job's one start shows its spec beside the plans (D112).
  await run.locator('.grind-plan h3', { hasText: /^Job$/ }).waitFor();
  assert.match(await run.locator('.counts').innerText(), /H\/s/);
  // The run keeps going while another view is shown.
  await page.click('nav a[data-id=pools]');
  assert.ok(await page.locator('nav a[data-id=work].busy').count(), 'the Work tab shows the running job');
  await page.click('nav a[data-id=work]');
  await run.locator('.run-status', { hasText: '(exit 0)' }).waitFor({ timeout: 30000 });
  if (shots) await page.screenshot({ path: join(shots, 'work.png'), fullPage: true });

  // Without -for, Stop interrupts it: poon stops the node's job and exits 0.
  await forIn.fill('');
  await run.locator('button:has-text("Run and follow")').click();
  await run.locator('.grind-plan', { hasText: 'device' }).waitFor({ timeout: 20000 });
  // A reload takes the running job up again with its Stop (GUI-010): Run
  // stays off, so a second grind cannot start beside it.
  await page.reload();
  await page.click('nav a[data-id=work]');
  await run.locator('button:has-text("Stop"):enabled').waitFor({ timeout: 20000 });
  await run.locator('.grind-plan', { hasText: 'device' }).waitFor({ timeout: 20000 });
  assert.ok(await run.locator('button:has-text("Run and follow")').isDisabled(), 'Run is off while the job runs');
  assert.ok(await page.locator('nav a[data-id=work].busy').count(), 'the Work tab shows the adopted job');
  await run.locator('button:has-text("Stop")').click();
  await run.locator('.run-status', { hasText: '(exit 0)' }).waitFor({ timeout: 30000 });

  // The node lists both jobs as ended.
  const jobs = section('Jobs');
  await jobs.locator('button:has-text("Refresh")').click();
  await jobs.locator('table.grind-jobs tr', { hasText: 'stopped' }).first().waitFor();

  // A job left to the node shows as a row with Stop, which runs
  // poon grind stop ID; the rates read as H/s, as in the live counter.
  const bg = section('Start a job in the background');
  await bg.locator('button[type=submit]').click();
  await bg.locator('.run-status.ok').waitFor();
  await jobs.locator('button:has-text("Refresh")').click();
  const going = jobs.locator('table.grind-jobs tr', { has: page.locator('button', { hasText: 'Stop' }) });
  await going.first().waitFor();
  assert.match(await jobs.locator('table.grind-jobs').innerText(), /H\/s/);
  await going.first().locator('button', { hasText: 'Stop' }).click();
  for (const end = Date.now() + 20000; await going.count();) {
    assert.ok(Date.now() < end, 'the stopped job lost its Stop button');
    await page.waitForTimeout(100);
  }
  // At a level on the credit path (G9-11, S8-08, S8-15): Pools' Build a
  // credit entry leads to Add a layer, filled with the level, hash and
  // pool poon printed, and a job grinds layers on a pool entry by its
  // hash and pool id. No form sends -entry.
  poon(['claim', '-serial', '6'], { POON_SEED: 'a2'.repeat(32) });
  await page.click('nav a[data-id=pools]');
  const bc = section('Build a credit entry');
  // The series the build ran with goes to Add a layer too (Red R13 B
  // note 2), whatever Add a layer's Series held before.
  const sid = JSON.parse(poon(['follow'])).follow[0].series;
  await section('Add a layer').locator('input[name=series]').fill('another');
  await bc.locator('input[name=serial]').fill('6');
  await bc.locator('input[name=series]').fill(sid);
  assert.match(await bc.locator('.cmd code').innerText(), new RegExp(`^poon build credit -serial 6 -series ${sid}$`));
  await bc.locator('button[type=submit]').click();
  await bc.locator('.run-status.ok').waitFor();
  await bc.locator('.build-next button', { hasText: 'Add a layer to it' }).click();
  const layer = section('Add a layer');
  assert.equal(await layer.locator('select[name=level]').inputValue(), 'credit-entry');
  const built = await layer.locator('input[name=target]').inputValue();
  assert.match(built, /^[0-9a-f]{64}$/);
  const pool = await layer.locator('input[name=pool]').inputValue();
  assert.equal(await layer.locator('input[name=series]').inputValue(), sid);
  assert.match(await layer.locator('.cmd code').innerText(), new RegExp(`^poon work -pool ${pool} -level credit-entry -target ${built} -series ${sid}$`));
  await layer.locator('button[type=submit]').click();
  await layer.locator('.run-status.ok').waitFor({ timeout: 30000 });
  assert.match(await layer.locator('.area').innerText(), /credit-entry/);
  // The level select offers no level on the selected tip, and then no
  // target: poon work adds the layer on the pool's tip.
  await layer.locator('select[name=level]').selectOption('');
  assert.equal(await layer.locator('input[name=target]').isVisible(), false, 'no target without a level');
  assert.ok(!/-entry|-target/.test(await layer.locator('.cmd code').innerText()), 'no -entry or -target without a level');
  // A level with no target is the tip at that level (S9-27, D507): a layer
  // on the pool's selected pool entry.
  await layer.locator('select[name=level]').selectOption('pool-entry');
  await layer.locator('input[name=target]').fill('');
  await layer.locator('input[name=tries]').fill('4096');
  assert.equal(await layer.locator('input[name=target]').getAttribute('required'), null, 'Target is optional: empty is the tip');
  assert.match(await layer.locator('.cmd code').innerText(), new RegExp(`^poon work -pool ${pool} -level pool-entry -tries 4096`));
  await layer.locator('button[type=submit]').click();
  await layer.locator('.run-status.ok').waitFor({ timeout: 30000 });
  assert.match(await layer.locator('.area').innerText(), /pool-entry/);
  await layer.locator('input[name=tries]').fill('');
  // Level batch (D527, GC-08): a batch version id as Target, and Pool and
  // serial hidden and not sent even when filled (GC-17, D550).
  await layer.locator('select[name=level]').selectOption('batch');
  assert.equal(await layer.locator('input[name=pool]').isVisible(), false, 'no Pool at level batch');
  assert.equal(await layer.locator('input[name=serial]').isVisible(), false, 'no serial at level batch');
  assert.equal(await layer.locator('input[name=target]').isVisible(), false, 'the tip Target is hidden');
  await layer.locator('input[name=batchTarget]').fill('ab'.repeat(32));
  assert.match(await layer.locator('.cmd code').innerText(), new RegExp(`^poon work -level batch -target ${'ab'.repeat(32)}`));
  await layer.locator('input[name=batchTarget]').fill('');
  await layer.locator('select[name=level]').selectOption('pool-entry');
  assert.equal(await layer.locator('input[name=pool]').inputValue(), String(pool), 'Pool kept for the other levels');
  const pe = JSON.parse(poon(['build', 'pool', '-pool', pool]));
  // GC-07 (D555): a rival claim of credit 6 on the credit path, on the
  // pool entry before the one holding the claim now; the reply's pool
  // entry leads to Add a layer, filled with its hash.
  const rival = section('Build a rival claim');
  await rival.locator('input[name=serial]').fill('6');
  await rival.locator('input[name=parent]').fill('before-claim');
  assert.match(await rival.locator('.cmd code').innerText(), /^poon claim -seed-file - -serial 6 -parent before-claim/);
  await rival.locator('button[type=submit]').click();
  const ask = rival.locator('form.ask');
  await ask.waitFor();
  assert.equal(await ask.locator('input').getAttribute('type'), 'password', 'the seed is asked in a masked field');
  await ask.locator('input').fill('b3'.repeat(32));
  await ask.locator('input').press('Enter');
  await rival.locator('.run-status.ok').waitFor({ timeout: 30000 });
  await rival.locator('.build-next', { hasText: 'The pool entry is built' }).waitFor();
  await rival.locator('.build-next button', { hasText: 'Add a layer to it' }).click();
  assert.equal(await layer.locator('select[name=level]').inputValue(), 'pool-entry');
  const rivalHash = await layer.locator('input[name=target]').inputValue();
  assert.match(rivalHash, /^[0-9a-f]{64}$/, 'Add a layer has the rival pool entry hash');
  assert.ok((await rival.locator('.area').innerText()).includes(rivalHash.slice(0, 10)), 'the reply shows that pool entry');
  await layer.locator('input[name=target]').fill('');
  await page.click('nav a[data-id=work]');
  assert.equal(await run.locator('input[name=poolId]').isVisible(), false, 'no pool id without a level');
  await run.locator('select[name=level]').selectOption('pool-entry');
  await run.locator('input[name=poolId]').fill(pe.pool_id);
  await target.fill(pe.hash);
  await forIn.fill('2s');
  assert.equal(await run.locator('.cmd code').innerText(), `poon grind run -level pool-entry -pool-id ${pe.pool_id} -for 2s ${pe.hash}`);
  await run.locator('button:has-text("Run and follow")').click();
  await run.locator('.run-status', { hasText: '(exit 0)' }).waitFor({ timeout: 30000 });
  // tip at the pool-entry level needs no pool id (S9-27, D507).
  await run.locator('input[name=poolId]').fill('');
  await target.fill('tip');
  assert.equal(await run.locator('.cmd code').innerText(), 'poon grind run -level pool-entry -for 2s tip');
  await run.locator('button:has-text("Run and follow")').click();
  await run.locator('.run-status', { hasText: '(exit 0)' }).waitFor({ timeout: 30000 });
  await run.locator('select[name=level]').selectOption('');
  await forIn.fill('');
  await target.fill('tip');

  // Device fields offer the ids poon grind devices printed, and auto.
  assert.equal(await run.locator('input[name=device]').getAttribute('list'), 'grind-devices');
  const ids = await page.locator('#grind-devices option').evaluateAll(os => os.map(o => o.value));
  assert.ok(ids.includes('auto') && ids.includes('cpu'), `device choices ${ids}`);
  if (shots) await page.screenshot({ path: join(shots, 'work-jobs.png'), fullPage: true });

  // The schedule (GREEN-026): a job added through poon grind schedule add
  // shows as a row, the running node starts it at once, and Remove drops
  // it again with its job.
  const sched = section('Schedule');
  // A long view lists its panels at the top (GREEN-030); a title scrolls
  // to its panel and leaves the hash, the router, alone.
  const hash = await page.evaluate(() => location.hash);
  await page.locator('nav.jump button', { hasText: /^Schedule$/ }).click();
  await page.waitForFunction(() => {
    const h = [...document.querySelectorAll('section.panel h2')].find(h => h.textContent === 'Schedule');
    return h && Math.abs(h.closest('section').getBoundingClientRect().top - h.closest('.pane').getBoundingClientRect().top) < 40 && document.activeElement === h;
  });
  assert.equal(await page.evaluate(() => location.hash), hash, 'the jump list leaves the hash alone');
  const add = section('Schedule a job');
  assert.ok(!(await add.locator('label', { hasText: /^For/ }).count()), 'a scheduled job has no For');
  assert.equal(await add.locator('input[name=untilFrom]').count(), 0, 'no until-from: the old version\'s tx: and entry targets are gone');
  await add.locator('input[name=hours]').fill('0-23');
  assert.match(await add.locator('.cmd code').innerText(), /^poon grind schedule add tip -hours 0-23$/);
  await add.locator('button[type=submit]').click();
  await add.locator('.run-status.ok').waitFor();
  const row = sched.locator('table.grind-schedule tbody tr', { hasText: '0-23' });
  await row.waitFor({ timeout: 10000 });
  await jobs.locator('button:has-text("Refresh")').click();
  await going.first().waitFor({ timeout: 10000 });
  const defs = section('Schedule defaults');
  await defs.locator('input[name=threads]').fill('1');
  await defs.locator('button[type=submit]').click();
  await sched.locator('.counts', { hasText: 'device auto, 1 thread.' }).waitFor({ timeout: 10000 });
  // Each default field shows what is set now (GREEN-033).
  await defs.locator('input[name=threads][placeholder^="now 1 (up to "]').waitFor();
  assert.equal(await defs.locator('input[name=device]').getAttribute('placeholder'), 'now auto');
  // No layer floor or rate: they go with CO-12d (D612 G26).
  for (const n of ['floor', 'rate']) assert.equal(await defs.locator(`input[name=${n}]`).count(), 0, `no ${n} field`);
  // Two quick Removes (GUI-013): the first turns every Remove off until
  // the table is drawn again, so the second cannot go by a shifted number.
  for (const t of ['pending', 'tip']) {
    await add.locator('input[name=target]').fill(t);
    await add.locator('input[name=hours]').fill(t === 'pending' ? '1-2' : '3-4');
    await add.locator('button[type=submit]').click();
    await add.locator('.run-status.ok').waitFor();
    await sched.locator('table.grind-schedule tbody tr', { hasText: t === 'pending' ? '1-2' : '3-4' }).waitFor({ timeout: 10000 });
  }
  const removes = sched.locator('table.grind-schedule tbody button', { hasText: 'Remove' });
  await sched.locator('table.grind-schedule tbody tr').nth(2).waitFor();
  // The click and the checks run in one go in the page, so the Remove
  // cannot finish first: while it runs every Remove is off, and so are Add
  // and Set (GUI-014), since a change submitted now would start from the
  // schedule the Remove is replacing. A submit by other means is dropped.
  await add.locator('input[name=hours]').fill('5-6');
  const during = await page.evaluate(() => {
    const sec = t => [...document.querySelectorAll('section.panel')].find(s => s.querySelector('h2')?.textContent === t);
    const rm = [...sec('Schedule').querySelectorAll('table.grind-schedule tbody button')];
    rm[0].click();
    const addSec = sec('Schedule a job');
    const out = { remove: rm[1].disabled, add: addSec.querySelector('.actions button').disabled, set: sec('Schedule defaults').querySelector('.actions button').disabled };
    const before = addSec.querySelector('.area').firstChild;
    addSec.querySelector('form.fields').requestSubmit();
    out.addRan = addSec.querySelector('.area').firstChild !== before;
    return out;
  });
  assert.deepEqual(during, { remove: true, add: true, set: true, addRan: false }, 'one schedule change at a time');
  await sched.locator('table.grind-schedule tbody tr', { hasText: '0-23' }).waitFor({ state: 'detached', timeout: 10000 });
  await sched.locator('table.grind-schedule tbody tr', { hasText: '1-2' }).locator('button', { hasText: 'Remove' }).click();
  await sched.locator('table.grind-schedule tbody tr', { hasText: '1-2' }).waitFor({ state: 'detached', timeout: 10000 });
  // The row goes when the panel starts reading the schedule again, before
  // the new table is drawn; wait for the job that stays (3-4) to be drawn.
  await sched.locator('table.grind-schedule tbody tr', { hasText: '3-4' }).waitFor({ timeout: 10000 });
  assert.equal(await sched.locator('table.grind-schedule tbody tr').count(), 1, 'one job left, and the dropped Add added none');
  // Once the table is drawn again, Add works, and its job is in the table
  // with the others' changes kept.
  assert.ok(!(await add.locator('.actions button[type=submit]').isDisabled()), 'Add is on again');
  await add.locator('button[type=submit]').click();
  await sched.locator('table.grind-schedule tbody tr', { hasText: '5-6' }).waitFor({ timeout: 10000 });
  assert.equal(await sched.locator('table.grind-schedule tbody tr').count(), 2, 'the added job and the one left');
  await sched.locator('table.grind-schedule tbody tr', { hasText: '5-6' }).locator('button', { hasText: 'Remove' }).click();
  await sched.locator('table.grind-schedule tbody tr', { hasText: '5-6' }).waitFor({ state: 'detached', timeout: 10000 });
  await sched.locator('table.grind-schedule tbody tr', { hasText: '3-4' }).waitFor();
  // A stale row (GREEN-031): the schedule changes outside this page, so
  // the tip row's number 1 now names a pending job. Remove sends -target
  // tip, poon refuses, and the table is read again with the pending job
  // kept.
  poon(['grind', 'schedule', 'add', 'pending', '-hours', '5-6']);
  poon(['grind', 'schedule', 'remove', '1']);
  await sched.locator('table.grind-schedule tbody tr', { hasText: '3-4' }).locator('button', { hasText: 'Remove' }).click();
  await sched.locator('table.grind-schedule tbody tr', { hasText: '5-6' }).waitFor({ timeout: 10000 });
  assert.equal(await sched.locator('table.grind-schedule tbody tr').count(), 1, 'the stale Remove removed nothing');
  // ... and says so, in poon's words, above the table drawn again (GUI-016).
  const refused = sched.locator('.remove-refused');
  await refused.waitFor();
  assert.match(await refused.innerText(), /^Not removed: .+[.!?] The table is current now\.$/s);
  // A job added elsewhere changes the schedule's version: Remove on a row
  // that is still right is refused by -if-version, shown, and the row stays.
  // Here reading the schedule again fails too, so the refusal does not
  // claim the table is current; Refresh then draws it.
  poon(['grind', 'schedule', 'add', 'tip', '-hours', '7-8']);
  const failRead = route => {
    const body = route.request().postDataJSON() || {};
    const args = body.args || [];
    // Only the read: grind schedule with no subcommand, so the Remove itself
    // reaches poon and is refused there.
    const read = args[0] === 'grind' && args[1] === 'schedule' && !['remove', 'add', 'set'].includes(args[2]);
    if (route.request().method() === 'POST' && read) return route.fulfill({ status: 503, contentType: 'application/json', body: '{"error":"test: schedule read refused"}' });
    return route.continue();
  };
  const errorsBefore = errors.length;
  await page.route('**/api/jobs', failRead);
  // The last refusal is still on show; wait for the new one, not that one.
  await refused.evaluateAll(ps => ps.forEach(p => { p.dataset.old = '1'; }));
  const fresh = sched.locator('.remove-refused:not([data-old])');
  await sched.locator('table.grind-schedule tbody tr', { hasText: '5-6' }).locator('button', { hasText: 'Remove' }).click();
  await fresh.waitFor({ timeout: 10000 });
  assert.match(await fresh.innerText(), /^Not removed: .+[.!?]$/s);
  assert.doesNotMatch(await fresh.innerText(), /current now/, 'no claim the table is current when it could not be read');
  assert.doesNotMatch(await fresh.innerText(), /test: schedule read refused/, 'the refusal is poon\'s, not the failed read');
  await page.unroute('**/api/jobs', failRead);
  // The browser logs the refused read it was made to see.
  errors.splice(errorsBefore, errors.length - errorsBefore, ...errors.slice(errorsBefore).filter(e => !/status of 503/.test(e)));
  await sched.locator('.panel-head button', { hasText: 'Refresh' }).click();
  await sched.locator('table.grind-schedule tbody tr', { hasText: '7-8' }).waitFor({ timeout: 10000 });
  assert.equal(await sched.locator('table.grind-schedule tbody tr').count(), 2, 'the refused Remove kept its row');
  assert.equal(await refused.count(), 0, 'a redraw clears the old refusal');
  // A Remove that works leaves no refusal on show.
  await sched.locator('table.grind-schedule tbody tr', { hasText: '7-8' }).locator('button', { hasText: 'Remove' }).click();
  await sched.locator('table.grind-schedule tbody tr', { hasText: '7-8' }).waitFor({ state: 'detached', timeout: 10000 });
  assert.equal(await refused.count(), 0, 'no refusal after a Remove that worked');
  await sched.locator('table.grind-schedule tbody tr', { hasText: '5-6' }).locator('button', { hasText: 'Remove' }).click();
  await sched.locator('.empty', { hasText: 'No scheduled jobs' }).waitFor({ timeout: 10000 });
  for (const end = Date.now() + 20000; ;) {
    await jobs.locator('button:has-text("Refresh")').click();
    await page.waitForTimeout(300);
    if (!(await going.count())) break;
    assert.ok(Date.now() < end, 'the removed schedule\'s job stopped');
  }
  if (shots) await page.screenshot({ path: join(shots, 'work-schedule.png'), fullPage: true });

  // GB-23 (GO-04): a node.json job this release refuses (a key it does not
  // know, as a newer poon may write) is listed by poon grind jobs with id 0,
  // state refused and poon's reason, and has no Stop. The Schedule keeps it
  // as written: its row lists the field the columns do not hold, and its
  // Remove still works. The Health check shows doctor's policy warning, and
  // a schedule write poon refuses shows poon's error.
  const policyFile = join(env.POON_HOME, 'policies', 'default', 'node.json');
  const pol = JSON.parse(readFileSync(policyFile, 'utf8'));
  pol.grind = pol.grind || {};
  pol.grind.jobs = [...(pol.grind.jobs || []), { target: 'tip', hours: '1-2', newer_key: 7 }];
  writeFileSync(policyFile, JSON.stringify(pol, null, 2));
  poon(['reload']);
  const refusedJob = jobs.locator('table.grind-jobs tbody tr', { hasText: 'refused: unknown key newer_key' });
  for (const end = Date.now() + 10000; !(await refusedJob.count()); await page.waitForTimeout(300)) {
    assert.ok(Date.now() < end, 'the refused job is listed');
    await jobs.locator('button:has-text("Refresh")').click();
  }
  assert.equal(await refusedJob.locator('.pill').textContent(), 'refused');
  assert.equal(await refusedJob.locator('td').first().innerText(), '0');
  assert.equal(await refusedJob.locator('button', { hasText: 'Stop' }).count(), 0, 'a refused job has no Stop');
  await sched.locator('.panel-head button').click();
  const refusedRow = sched.locator('table.grind-schedule tbody tr', { hasText: '1-2' });
  await refusedRow.waitFor({ timeout: 10000 });
  assert.equal(await refusedRow.locator('.schedule-other').innerText(), 'newer_key 7');
  await add.locator('input[name=target]').fill('later-thing');
  await add.locator('input[name=hours]').fill('');
  await add.locator('button[type=submit]').click();
  await add.locator('.run-status.bad').waitFor({ timeout: 10000 });
  assert.match(await add.locator('.area').innerText(), /target is tip, pending, or a hash with a level/);
  await page.click('nav a[data-id=node]');
  const healthWarn = section('Health check').locator('li.doctor-warn', { hasText: '1 grind job in node.json is refused' });
  await healthWarn.waitFor({ timeout: 20000 });
  assert.match(await healthWarn.innerText(), /refused: unknown key newer_key/);
  await page.click('nav a[data-id=work]');
  const refusedRow2 = section('Schedule').locator('table.grind-schedule tbody tr', { hasText: '1-2' });
  await refusedRow2.waitFor({ timeout: 10000 });
  await refusedRow2.locator('button', { hasText: 'Remove' }).click();
  await section('Schedule').locator('.empty', { hasText: 'No scheduled jobs' }).waitFor({ timeout: 10000 });

  // GUI-045: a job's pools above 2^53 show as node.json holds them, in
  // Jobs and in the Schedule's pools column (both are read with parseJSON;
  // JSON.parse showed 9007199254740992). The number is written into
  // node.json as text, since JSON.stringify would round it too.
  const BIG_POOL = '9007199254740993';
  const pol2 = JSON.parse(readFileSync(policyFile, 'utf8'));
  pol2.grind = pol2.grind || {};
  pol2.grind.jobs = [...(pol2.grind.jobs || []), { target: 'tip', hours: '1-2', pools: ['BIG_POOL'] }];
  writeFileSync(policyFile, JSON.stringify(pol2, null, 2).replace('"BIG_POOL"', BIG_POOL));
  poon(['reload']);
  const bigJob = jobs.locator('table.grind-jobs tbody tr', { hasText: /pools 900719925474099\d/ });
  for (const end = Date.now() + 10000; !(await bigJob.count()); await page.waitForTimeout(300)) {
    assert.ok(Date.now() < end, 'the job with a big pool is listed');
    await jobs.locator('button:has-text("Refresh")').click();
  }
  assert.match(await bigJob.locator('td').nth(1).innerText(), new RegExp(`pools ${BIG_POOL}( |$)`), 'Jobs names the exact pool');
  await section('Schedule').locator('.panel-head button').click();
  const bigRow = section('Schedule').locator('table.grind-schedule tbody tr', { hasText: /900719925474099\d/ });
  await bigRow.waitFor({ timeout: 10000 });
  assert.equal(await bigRow.locator('td').nth(3).innerText(), BIG_POOL, 'the Schedule\'s pools column names the exact pool');
  await bigRow.locator('button', { hasText: 'Remove' }).click();
  await section('Schedule').locator('.empty', { hasText: 'No scheduled jobs' }).waitFor({ timeout: 10000 });

  // Without a terminal SIGHUP is a reload (GUI-011): the node the GUI
  // hosts reloads its node policy, and poon-gui keeps running.
  await page.click('nav a[data-id=node]');
  process.kill(pid, 'SIGHUP');
  await page.locator('.live-out', { hasText: 'reloading its node policy' }).waitFor({ timeout: 20000 });
  await page.locator('.run-status.live', { hasText: 'running: poon node' }).waitFor();
  // The reload restarts the node on the new policy: wait until it listens
  // again, so what follows talks to the reloaded node.
  for (const end = Date.now() + 20000; ;) {
    const log = await page.locator('.live-out').first().innerText();
    if (log.split('rpc: listening').length > 2) break;
    assert.ok(Date.now() < end, 'the node listens again after the reload');
    await page.waitForTimeout(100);
  }
  await page.click('nav a[data-id=work]');
  await section('Devices').locator('table.grind-devices tr.device-cpu').waitFor();
  await page.click('nav a[data-id=node]');
  // A node.json change left for a reload (GREEN-038): Followed pools says
  // so while poon status reports policy_changed (Source GREEN-037), and its
  // Reload now runs poon reload, after which the notice is gone.
  const series = JSON.parse(poon(['follow'])).follow[0].series;
  poon(['unfollow', '-series', series, '-pool', '1', '-no-reload']);
  assert.match(poon(['status']), /"policy_changed": true/);
  const notice = section('Followed pools').locator('.policy-changed');
  await section('Followed pools').locator('button:has-text("Refresh")').click();
  await notice.waitFor({ timeout: 10000 });
  await notice.locator('button', { hasText: 'Reload now' }).click();
  await section('Reload the node policy').locator('.run-status.ok').waitFor({ timeout: 10000 });
  await notice.waitFor({ state: 'detached', timeout: 10000 });
  await page.click('button:has-text("Stop node")');
  await nodeStopped(page);

  // GB-10: a form whose onResult throws reports it as a page error, and the
  // form still draws the output as printed and gives its button back.
  const thrown = errors.length;
  const gb10 = await page.evaluate(async () => {
    const { form } = await import('/views.js');
    const f = form({ openInTerminal: () => {} }, { title: 'GB-10', fields: [], args: () => ['version'], onResult: () => { throw new Error('gb10 draw failed'); } });
    document.querySelector('#main').append(f.el);
    f.form.requestSubmit();
    for (let i = 0; i < 200 && !f.el.querySelector('.run-status.ok'); i++) await new Promise(r => setTimeout(r, 50));
    await new Promise(r => setTimeout(r, 100));
    const out = { enabled: !f.form.querySelector('button[type=submit]').disabled, drawn: !!f.el.querySelector('.area .result, .area details.raw') };
    f.el.remove();
    return out;
  });
  assert.deepEqual(gb10, { enabled: true, drawn: true });
  assert.deepEqual(errors.slice(thrown).filter(e => /gb10 draw failed/.test(e)).length, 1, 'the throw is reported once');
  errors.splice(thrown);
  assert.deepEqual(errors, [], 'no page errors');
  console.log('gui work e2e: ok');
} finally {
  await close();
}
