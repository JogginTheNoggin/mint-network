// End-to-end check of the History view (R41): looking through what a real
// node holds by clicking, with no command to build, on the credit path
// (G9-14, D492): from the pools to a pool entry, a credit, a transaction and
// an address; and the command lines hidden until Settings shows them.
//
//   node gui/e2e/history.mjs PATH/TO/poon-gui [SCREENSHOT_DIR]
import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import assert from 'node:assert/strict';
import { launch, nodeStopped } from './lib.mjs';

const bin = process.argv[2];
const shots = process.argv[3];
// A fresh browser as a user has it: command lines hidden.
const { env, page, errors, close } = await launch(bin, [], { showCommands: false });
const poon = (args, extra = {}) => execFileSync(bin, ['poon', ...args], { env: { ...env, ...extra } }).toString();
const body = page.locator('.history-body');
const shot = async name => { if (shots) await page.screenshot({ path: join(shots, `history-${name}.png`), fullPage: true }); };

try {
  poon(['init', '-example', '-listen', '127.0.0.1:0', '-p2p', 'off']);

  // With no node running, the view says so and links to the Node view.
  await page.click('nav a[data-id=history]');
  await body.locator('.history-no-node a[href="#/node"]').waitFor();

  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Start node")');
  await page.locator('.live-out', { hasText: 'rpc: listening' }).waitFor();
  // Pool 1 on the credit path (G9-14, D492): claims of credits 5, 6 and 7,
  // each in a credit entry, in one pool entry; then a claim of credit 4 in
  // a second pool entry, given a layer of its own.
  const tids = [];
  for (const [serial, seed] of [[5, 'a1'], [6, 'b2'], [7, 'c3']]) {
    tids.push(JSON.parse(poon(['claim', '-serial', String(serial)], { POON_SEED: seed.repeat(32) })).tid);
    poon(['build', 'credit', '-serial', String(serial), '-work', 'auto']);
  }
  const pe1 = JSON.parse(poon(['build', 'pool', '-pool', '1'])).hash;
  poon(['claim', '-serial', '4'], { POON_SEED: 'd4'.repeat(32) });
  poon(['build', 'credit', '-serial', '4', '-work', 'auto']);
  const pe2 = JSON.parse(poon(['build', 'pool', '-pool', '1', '-work', '4000'])).hash;
  const cli = JSON.parse(poon(['history', '-pool', '1']));
  assert.deepEqual(cli.entries.map(e => e.hash), [pe1, pe2]);

  // Command lines are hidden by default, on every view.
  await page.click('nav a[data-id=history]');
  const pools = body.locator('table.history-pools');
  await pools.waitFor();
  // GC-04, GC-12 (D548): the followed series, then one page of pools on
  // the credit path, which carries each pool's credit range; no poon pools.
  assert.deepEqual((await page.locator('.history-cmds .cmd code').allTextContents()).map(l => l.split(' ').slice(0, 3).join(' ')), ['poon series followed', 'poon pools -series'], 'poon series followed, then poon pools');
  assert.equal(await page.locator('.history-cmds .cmd').first().isVisible(), false, 'the command line is hidden by default');
  // The example follows one series: no series column. Only what the credit
  // path prints per pool shows: its credits.
  // The example follows one series: no series column. Height, weight and
  // pending come from poon pools (G9-14, D506).
  assert.deepEqual(await pools.locator('thead th').allInnerTexts(), ['Pool', 'Credits', 'Height', 'Weight', 'Pending']);
  const row1 = pools.locator('tbody tr', { hasText: 'Pool 1' });
  const cpRow = JSON.parse(poon(['pools'])).rows.find(x => x.pool === 1);
  assert.equal(await row1.innerText(), `Pool 1\t4–7\t${cpRow.height}\t${cpRow.weight}\t${cpRow.pending}`);
  await shot('pools');
  // Two followed series (the one series named twice, by a stubbed reply):
  // the screen shows a series column and the first series' pools from one
  // pools read, and Show more reads the next series, one read after
  // another (GC-04, D548).
  const sid = cpRow ? JSON.parse(poon(['pools'])).series : '';
  const twoSeries = async rt => {
    const req = rt.request().postDataJSON();
    if (!(req && req.args && req.args[0] === 'series' && req.args[1] === 'followed')) return rt.fallback();
    await rt.fulfill({ json: { code: 0, out: JSON.stringify({ series: [{ id: sid }, { id: sid }] }), err: '' } });
  };
  await page.route('**/api/run', twoSeries);
  await page.goto(page.url().replace(/#.*/, '#/history?x=1'));
  const two = body.locator('table.history-pools');
  await two.waitFor();
  assert.deepEqual(await two.locator('thead th').allInnerTexts(), ['Series', 'Pool', 'Credits', 'Height', 'Weight', 'Pending']);
  const firstRows = await two.locator('tbody tr').count();
  assert.equal((await page.locator('.history-cmds .cmd code').allTextContents()).filter(l => l.startsWith('poon pools ')).length, 1, 'one pools read before the first rows');
  await body.locator('.history-more button', { hasText: 'Show more' }).click();
  for (const end = Date.now() + 15000; (await two.locator('tbody tr').count()) !== 2 * firstRows;) {
    assert.ok(Date.now() < end, 'the next series\' pools');
    await page.waitForTimeout(50);
  }
  assert.equal(await body.locator('.history-more').count(), 0, 'no Show more after the last series');
  await page.unroute('**/api/run', twoSeries);
  // A press reads at most four pages with no followed pool, then says how
  // far it read, and Show more reads on (GC-19, D553).
  let emptyReads = 0;
  const noneFollowed = async rt => {
    const req = rt.request().postDataJSON();
    if (!(req && req.args && req.args[0] === 'pools')) return rt.fallback();
    emptyReads++;
    const i = req.args.indexOf('-from'), at = i >= 0 ? Number(req.args[i + 1]) : 0;
    await rt.fulfill({ json: { code: 0, out: JSON.stringify({ series: sid, pools: 1e6, from: at, rows: [{ pool: at, start_credit_serial_id: 4 * at, end_credit_serial_id: 4 * at + 3, followed: false }], next: at + 500 }), err: '' } });
  };
  await page.route('**/api/run', noneFollowed);
  await page.goto(page.url().replace(/#.*/, '#/history?x=2'));
  await body.locator('.history-pools-count', { hasText: 'No followed pool in the 2000 pools just read' }).waitFor();
  assert.equal(emptyReads, 4, 'four pages, then it stops');
  await body.locator('.history-more button', { hasText: 'Show more' }).click();
  for (const end = Date.now() + 15000; emptyReads < 8;) { assert.ok(Date.now() < end, 'Show more reads on'); await page.waitForTimeout(50); }
  await page.waitForTimeout(300);
  assert.equal(emptyReads, 8, 'four more on Show more');
  await page.unroute('**/api/run', noneFollowed);
  await page.goto(page.url().replace(/#.*/, '#/history'));
  await row1.waitFor();

  // Clicking the row (not only its link) opens the pool's history of pool
  // entries, oldest first, from poon history.
  await row1.locator('td').nth(1).click();
  const entries = body.locator('table.history-entries');
  await entries.waitFor();
  assert.match(page.url(), /#\/history\?pool=1&series=[0-9a-f]{64}$/);
  assert.equal(await page.locator('.crumbs').innerText(), 'Pools › Pool 1');
  const short = h => `${h.slice(0, 10)}…${h.slice(-6)}`;
  assert.deepEqual(await entries.locator('tbody tr td:first-child').allInnerTexts(), [short(pe1), short(pe2)], 'oldest first');
  assert.equal(await body.locator('.history-summary').innerText(), `Height ${cli.height} · weight ${cli.weight} · showing 2 pool entries from the pool root`);
  assert.equal(await entries.locator('tbody tr').first().locator('td').nth(1).innerText(), '5 (1 transaction), 6 (1 transaction), 7 (1 transaction)');
  assert.equal(await entries.locator('tbody tr').first().locator('td').nth(4).innerText(), String(cli.entries[0].weight));
  await body.locator(`dt:text-is("Selected tip") + dd a.go[title="${pe2}"]`).waitFor({ state: 'attached' });
  // The commands it ran, as poon prints them.
  const lines = await page.locator('.history-cmds .cmd code').allTextContents();
  assert.ok(lines.some(l => /^poon history -pool 1 -series [0-9a-f]{64} -limit 25$/.test(l)), lines.join('\n'));
  await shot('pool');

  // Pages of one pool entry: Next by -after, and back to the pool root.
  const series = new URL(page.url()).hash.match(/series=([0-9a-f]{64})/)[1];
  await page.goto(page.url().replace(/#.*/, `#/history?pool=1&series=${series}&limit=1`));
  await body.locator('.history-summary', { hasText: 'showing 1 pool entry from the pool root' }).waitFor();
  assert.deepEqual(await entries.locator('tbody tr td:first-child').allInnerTexts(), [short(pe1)]);
  await body.locator('.history-pages a', { hasText: 'Next' }).click();
  await entries.locator('tbody tr td:first-child', { hasText: short(pe2) }).waitFor();
  assert.match(page.url(), new RegExp(`after=${pe1}`));
  assert.equal(await body.locator('.history-pages a', { hasText: 'Next' }).count(), 0, 'no Next at the tip');
  await body.locator('.history-pages a', { hasText: 'From the pool root' }).click();
  await entries.locator('tbody tr td:first-child', { hasText: short(pe1) }).waitFor();
  // A pool entry that is not on the selected history says so.
  await page.goto(page.url().replace(/#.*/, `#/history?pool=1&series=${series}&after=${'ab'.repeat(32)}`));
  await body.locator('.history-off-path').waitFor();

  // A pool entry: its facts, the credit entries it names, and its layers.
  await page.goto(page.url().replace(/#.*/, `#/history?pool=1&series=${series}`));
  await entries.locator('tbody tr').nth(1).locator('td').nth(2).click();
  await body.locator('h2', { hasText: /^Pool entry$/ }).waitFor();
  assert.equal(await page.locator('.crumbs').innerText(), `Pools › Pool 1 › Pool entry ${short(pe2)}`);
  assert.match(page.url(), new RegExp(`entry=${pe2}&after=${pe1}`));
  assert.equal(await body.locator('dt:text-is("Weight") + dd').innerText(), String(cli.entries[1].weight));
  assert.equal(await body.locator('dt:text-is("Selected tip") + dd').innerText(), 'yes');
  assert.match(await body.locator('table.history-credit-entries tbody').innerText(), /^4\t[0-9a-f]{10}…[0-9a-f]{6}\t1$/);
  // Its layers, from poon layers -level pool-entry (D385).
  const llCli = JSON.parse(poon(['layers', '-level', 'pool-entry', '-target', pe2, '-pool', '1']));
  await body.locator('table.level-layers-nonces tbody tr').first().waitFor();
  assert.equal(await body.locator('table.level-layers-nonces tbody tr').count(), llCli.nonces.length);
  assert.equal(await body.locator('dt:text-is("Weight of its layers") + dd').innerText(), String(llCli.weight));
  const cmdsNow = await page.locator('.history-cmds .cmd code').allTextContents();
  assert.ok(cmdsNow.some(l => l === `poon layers -level pool-entry -target ${pe2} -pool 1 -series ${series} -limit 256`), cmdsNow.join('\n'));
  // ?layers=1.5 asks poon for whole layers (-limit 1), which it takes.
  const entryHash = page.url().split('#')[1];
  await page.goto(page.url().split('#')[0] + '#' + entryHash + '&layers=1.5');
  await body.locator('table.level-layers-nonces tbody tr').first().waitFor();
  assert.ok((await page.locator('.history-cmds .cmd code').allTextContents()).some(l => / -limit 1$/.test(l)), 'a fractional ?layers is rounded down');
  await page.goto(page.url().split('#')[0] + '#' + entryHash);
  await body.locator('h2', { hasText: /^Pool entry$/ }).waitFor();
  // Previous walks to the pool entry its link names without an ?after=.
  await body.locator('.history-pages a', { hasText: 'Previous pool entry' }).click();
  await body.locator('dt:text-is("Previous") + dd', { hasText: '(the pool root)' }).waitFor();
  assert.match(page.url(), new RegExp(`entry=${pe1}$`));
  assert.equal(await body.locator('.history-pages a', { hasText: 'Next pool entry' }).count(), 1);
  const ceRows = body.locator('table.history-credit-entries tbody tr');
  assert.equal(await ceRows.count(), 3);
  await shot('entry');

  // A credit: its batch and its chain, a link to its proofs, and its pool.
  await ceRows.nth(1).locator('a.go').click();
  await body.locator('h2', { hasText: 'Credit 6' }).waitFor();
  assert.equal(await page.locator('.crumbs').innerText(), 'Pools › Pool 1 › Credit 6');
  const chain6 = JSON.parse(poon(['credit', 'chain', '-serial', '6']));
  assert.equal(await body.locator('dt:text-is("Credit") + dd').innerText(), chain6.credit_id);
  assert.equal(await body.locator('dt:text-is("Credit entries in its chain") + dd').innerText(), String(chain6.length));
  assert.match(await body.locator('dt:text-is("Batch") + dd').innerText(), /^0 \(open\)$/);
  assert.equal(await body.locator('.credit-claim').count(), 0, 'a credit with a credit entry is not offered to claim');
  // Who holds it, from poon unspent (G9-14, D506).
  const hold6 = JSON.parse(poon(['unspent', '-serial', '6']));
  const holders = body.locator('table.history-credit tbody tr');
  await holders.first().waitFor();
  assert.equal(await holders.count(), hold6.length);
  assert.match(await holders.first().innerText(), new RegExp(`^${short(hold6[0].address)}\t${hold6[0].amount}\t${short(hold6[0].tid)}\t${hold6[0].index}$`));
  await shot('credit');
  // Its proofs open on the Credits view with the serial filled in.
  await body.locator('.history-credit-proofs a').click();
  await page.locator('#main h1', { hasText: 'Credits' }).waitFor();
  const proofForm = page.locator('section.panel', { has: page.locator('h2', { hasText: /^A credit and its proof$/ }) });
  assert.equal(await proofForm.locator('input[name=serial]').inputValue(), '6');
  assert.match(await proofForm.locator('.cmd code').innerText(), new RegExp(`^poon proof credit -serial 6 -series ${series}$`));
  await page.goBack();
  await body.locator('h2', { hasText: 'Credit 6' }).waitFor();

  // A transaction, from one poon tx read (D502, D506): what
  // it pays and where it stands. With no serial, the node finds its credit.
  await page.goto(page.url().replace(/#.*/, `#/history?tid=${tids[1]}`));
  await body.locator('h2', { hasText: 'Credit claim' }).waitFor();
  assert.equal(await page.locator('.crumbs').innerText(), `Pools › Pool 1 › Credit 6 › Transaction ${short(tids[1])}`);
  assert.ok((await page.locator('.history-cmds .cmd code').allTextContents()).includes(`poon tx ${tids[1]}`));
  await body.locator('.history-standing', { hasText: 'In the selected history of pool 1, in pool entry' }).waitFor();
  const st = JSON.parse(poon(['settlement', '-serial', '6', '-tid', tids[1]]));
  assert.equal(await body.locator('.settlement-view dt:text-is("Bar (the safe bound)") + dd').innerText(), String(st.bar));
  assert.equal(await body.locator('.settlement-view dt:text-is("Highest level it rests on") + dd').innerText(), st.level);
  await body.locator('details.history-raw').waitFor({ state: 'attached' });
  const out = body.locator('table.history-outputs tbody tr');
  assert.equal(await out.count(), 1);
  await shot('tx');
  // Its pool entry opens from where it stands.
  await body.locator('.history-standing a.go').click();
  await body.locator('dt:text-is("Previous") + dd', { hasText: '(the pool root)' }).waitFor();
  await page.goBack();
  await body.locator('h2', { hasText: 'Credit claim' }).waitFor();

  // The address it paid, read by credit: balance, by credit, holdings.
  await out.locator('a.go').click();
  await body.locator('.history-balance', { hasText: '100' }).waitFor();
  const addr = new URL(page.url()).hash.match(/address=([0-9a-f]+)/)[1];
  const aCli = JSON.parse(poon(['address', addr]));
  assert.equal(await body.locator('table.history-holdings tbody tr').count(), aCli.holdings.length);
  assert.equal(await body.locator('table.history-addr-credits tbody').innerText(), '6\t100');
  assert.ok((await page.locator('.history-cmds .cmd code').allTextContents()).some(l => l === `poon address -series ${series} -limit 4096 ${addr}`));
  await shot('address');
  // A screen that starts at a credit (?from=, the next-credits link) says
  // its figures leave out the credits before it, and links the whole
  // address (GUI-044): no unqualified Balance of one page.
  await page.goto(page.url().replace(/#.*/, `#/history?address=${addr}&from=6`));
  await body.locator('.history-balance').waitFor();
  assert.ok((await page.locator('.history-cmds .cmd code').allTextContents()).some(l => l === `poon address -limit 4096 -from 6 ${addr}`));
  assert.equal(await body.locator('dt:text-is("Balance")').count(), 0, 'one page is not called the Balance');
  await body.locator('dt:text-is("Balance in the credits read")').waitFor();
  assert.match(await body.locator('.history-addr-scope').innerText(), /Credits before 6 are not counted/);
  assert.match(await body.locator('.history-addr-scope a', { hasText: 'The whole address' }).getAttribute('href'), /^#\/history\?address=[0-9a-f]+(&series=[0-9a-f]+)?$/);
  // One read covers poon's most credits (-limit 4096): its Balance is
  // poon's own, the GUI adds nothing up (GUI-044, D508). A reply that says
  // there is more is labelled as the credits read, with the next ones a
  // click away; its pending transactions link with their credit.
  const addrRuns = [];
  const route = async rt => {
    const req = rt.request().postDataJSON();
    const res = await rt.fetch();
    const j = await res.json();
    if (req && req.args && req.args[0] === 'address' && j.code === 0) {
      addrRuns.push(req.args.join(' '));
      const o = JSON.parse(j.out);
      o.next = 7;
      o.pending = [{ credit_id: 'x/7', credit_serial_id: 7, tid: 'cd'.repeat(32), received: 5, spends: 0 }];
      j.out = JSON.stringify(o);
    }
    await rt.fulfill({ response: res, json: j });
  };
  await page.route('**/api/run', route);
  await page.goto(page.url().replace(/#.*/, `#/history?address=${addr}&series=${series}`));
  await body.locator('.history-addr-scope a', { hasText: 'Read the next credits' }).waitFor();
  assert.match(await body.locator('.history-addr-scope a', { hasText: 'Read the next credits' }).getAttribute('href'), /from=7/);
  assert.match(await body.locator('.history-addr-scope').innerText(), /Credits from 7 on are not counted\./);
  await body.locator('dt:text-is("Balance in the credits read")').waitFor();
  assert.equal(addrRuns.length, 1, 'one read, no pages added up');
  assert.equal(await body.locator('table.history-addr-pending tbody').innerText(), `${short('cd'.repeat(32))}\t7\t+5\t`);
  assert.match(await body.locator('table.history-addr-pending tbody a.go').first().getAttribute('href'), /serial=7/);
  await page.unroute('**/api/run', route);
  // Without more, the figures are the whole address's.
  await page.goto(page.url().replace(/#.*/, `#/history?address=${addr}`));
  await body.locator('dt:text-is("Balance")').waitFor();
  assert.equal(await body.locator('.history-addr-scope').count(), 0, 'the whole address needs no note');

  // Find: a transaction id, then an address, then neither.
  const find = async text => {
    await page.locator('.history-search input').fill(text);
    await page.locator('.history-search button').click();
  };
  await find(tids[0]);
  await body.locator('.history-standing', { hasText: 'In the selected history of pool 1' }).waitFor();
  await find(addr);
  await body.locator('.history-found-note').waitFor();
  await body.locator('.history-balance', { hasText: '100' }).waitFor();
  // A credit number opens the credit; one with no credit entry offers Claim it.
  await find('2');
  await body.locator('h2', { hasText: 'Credit 2' }).waitFor();
  assert.equal(await body.locator('dt:text-is("Credit entries in its chain") + dd').innerText(), '0');
  // An unclaimed credit links Claim a credit, its serial filled in.
  await body.locator('.credit-claim a', { hasText: 'Claim it' }).click();
  await page.locator('#main h1', { hasText: 'Wallet' }).waitFor();
  const claimForm = page.locator('section.panel', { has: page.locator('h2', { hasText: /^Claim a credit$/ }) });
  assert.equal(await claimForm.locator('input[name=serial]').inputValue(), '2');
  // GB-18 (D534): when the pending read fails, the screen says so and
  // offers no claim, since it cannot tell that nothing is pending.
  const failPending = async rt => {
    const req = rt.request().postDataJSON();
    if (!(req && req.args && req.args[0] === 'pending')) return rt.fallback();
    await rt.fulfill({ json: { code: 1, out: '', err: 'poon: refused for the test\n' } });
  };
  await page.route('**/api/run', failPending);
  await page.goBack();
  await body.locator('h2', { hasText: 'Credit 2' }).waitFor();
  await body.locator('.history-error', { hasText: 'Could not read what is pending in it.' }).waitFor();
  assert.equal(await body.locator('.credit-claim').count(), 0, 'no claim link when the pending read failed');
  await page.unroute('**/api/run', failPending);
  // A pending claim stands pending in its credit, in poon settlement's words.
  const pendTid = JSON.parse(poon(['claim', '-serial', '3'], { POON_SEED: 'e5'.repeat(32) })).tid;
  await find(pendTid);
  await body.locator('.history-standing', { hasText: 'Pending in credit 3' }).waitFor();
  // Its credit lists it pending, from poon pending -serial, and
  // is not offered to claim; its pool's page lists it by credit (D506).
  await find('3');
  await body.locator('table.history-credit-pending tbody tr').first().waitFor();
  assert.match(await body.locator('table.history-credit-pending tbody').innerText(), new RegExp(`^${short(pendTid)}\t3$`));
  assert.equal(await body.locator('.credit-claim').count(), 0, 'a credit with a pending claim is not offered to claim');
  await page.goto(page.url().replace(/#.*/, `#/history?pool=0&series=${series}`));
  await body.locator('table.history-pending tbody tr').first().waitFor();
  assert.match(await body.locator('table.history-pending tbody a.go').first().getAttribute('href'), new RegExp(`tid=${pendTid}&serial=3`));
  assert.ok((await page.locator('.history-cmds .cmd code').allTextContents()).some(l => l === `poon pending -pool 0 -series ${series}`));
  // A credit outside every batch the node holds: poon's note, no claim link.
  await find('99');
  await body.locator('.history-credit-note', { hasText: 'poon says:' }).waitFor();
  assert.equal(await body.locator('.credit-claim').count(), 0, 'no claim link outside the held batches');
  await find('not-a-hash');
  await body.locator('.history-not-found').waitFor();

  // A look-up link elsewhere opens the History view: the Watch view's
  // tables and the rendered results link here now.
  await page.click('nav a[data-id=pools]');
  const holdings = page.locator('section.panel', { has: page.locator('h2', { hasText: 'Holdings of a credit' }) });
  await holdings.locator('input[name=serial]').fill('6');
  await holdings.locator('button[type=submit]').click();
  await holdings.locator('a.lookup[href^="#/history?address="]').first().click();
  await body.locator('.history-balance').waitFor();

  // The Peers view says which features this node's hello lists (GREEN-067),
  // and, from a sample reply, how many connected peers list each.
  const feats = await page.evaluate(async () => {
    const { releaseNotes } = await import('/views/peers.js');
    return releaseNotes({ features: [{ name: 'entry-weights', ver: 1 }, { name: 'parts', ver: 2 }], counts: { features: { 'entry-weights': 3, parts: 1 } } }).map(p => p.textContent);
  });
  assert.deepEqual(feats, ["This node's hello lists: entry-weights, parts@2.", 'Connected peers listing each feature: entry-weights: 3; parts: 1.']);
  await page.click('nav a[data-id=peers]');
  await page.locator('.own-features', { hasText: /^This node's hello lists: .*entry-weights/ }).waitFor();

  // Words (G9-03): no screen calls a current object by a name from
  // before the credit series (mint, ledger, branch, parent), on a running
  // node with a history. Each view is read once it has drawn.
  const retired = /\b(mints?|ledgers?|branch(es)?|parents?)\b/i;
  const navIds = await page.locator('nav#nav a[data-id]').evaluateAll(as => as.map(a => a.dataset.id));
  assert.ok(navIds.length >= 12, navIds.join(' '));
  assert.doesNotMatch(await page.locator('nav#nav').innerText(), retired, 'menu');
  for (const id of navIds.filter(id => id !== 'terminal')) {
    await page.click(`nav a[data-id=${id}]`);
    await page.locator('#main h1').first().waitFor();
    await page.waitForLoadState('networkidle', { timeout: 5000 }).catch(() => {});
    const text = await page.locator('#main').innerText();
    const m = text.match(retired);
    assert.equal(m, null, `the ${id} view says "${m && m[0]}": ${m && text.slice(Math.max(0, m.index - 80), m.index + 40)}`);
  }
  // Settings shows the command lines, at once and on every view.
  await page.click('nav a[data-id=settings]');
  await page.locator('label.show-commands input').check();
  await page.click('nav a[data-id=history]');
  await pools.waitFor();
  assert.equal(await page.locator('.history-cmds .cmd').first().isVisible(), true, 'shown once Settings turns them on');
  await page.reload();
  await pools.waitFor();
  assert.equal(await page.locator('.history-cmds .cmd').first().isVisible(), true, 'and kept');
  await page.click('nav a[data-id=settings]');
  await page.locator('label.show-commands input').uncheck();

  await page.click('nav a[data-id=node]');
  await page.click('button:has-text("Stop node")');
  await nodeStopped(page);
  assert.deepEqual(errors, [], 'no page errors');
  console.log('history view ok');
} finally {
  await close();
}
