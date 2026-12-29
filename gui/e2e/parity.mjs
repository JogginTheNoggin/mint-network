// Flag parity (GUI-GREEN-042): every flag poon CMD -h lists is one some
// form of the GUI can send, or is in LEFT_OUT with the reason it is not.
// GREEN-040 checks that every command is reachable; this checks a level
// deeper, so a flag Source adds cannot go missing from the GUI unnoticed.
//
// For each form on each view it fills every field (each choice of a
// select in turn, since a select can show other fields), reads the
// command line the form previews, and keeps the flags in it. It never
// presses a button, so nothing runs.
//
//   node gui/e2e/parity.mjs PATH/TO/poon-gui
import { spawnSync } from 'node:child_process';
import assert from 'node:assert/strict';
import { launch } from './lib.mjs';

const bin = process.argv[2];
const { page, env, errors, close } = await launch(bin);

// Flags every view sets in one place, or that the GUI has no use for.
const EVERYWHERE = {
  root: 'Settings sets it for every view', policy: 'Settings sets it for every view',
  dir: 'the GUI names a policy by -root and -policy instead',
  wallet: 'the Wallet view sets it once, above its forms', o: 'the GUI reads poon\'s JSON, the default',
  wide: 'widens poon\'s text tables; the GUI draws its own from the JSON',
  'passphrase-file': 'poon asks for the passphrase in a masked field instead (D106)',
  'new-passphrase-file': 'poon asks for the new passphrase in a masked field instead (D106)',
  'seed-file': 'a seed is typed into poon\'s masked prompt, never named as a file (D98)',
};
// Flags of one command the GUI leaves to the terminal, each with why.
// Grey can move any of them into a form; the check accepts either.
const LEFT_OUT = {
  node: { 'log-level': 'the live log is for reading; the terminal sets a level', 'log-format': 'the live log is for reading; the terminal sets a format' },
  sim: { ...Object.fromEntries(['build-every', 'builders', 'degree', 'max-latency', 'min-latency', 'pay-every', 'split', 'tries', 'work-every'].map(f => [f, 'a simulator tuning flag; the form says poon sim load -h has them'])) },
  'sim cluster': Object.fromEntries(['nodes', 'builders', 'for', 'settle', 'pay-every', 'kill-every', 'down', 'junk', 'seed', 'dir', 'series', 'min-entry-strength', 'min-layer-strength', 'pools', 'stop-limit'].map(f => [f, 'poon sim cluster is terminal only (Source Round 48, D223)'])),
  'sim sandbox': Object.fromEntries(['nodes', 'builders', 'rate', 'pay-every', 'pay-to', 'pay-to-every', 'leave', 'kill-every', 'down', 'junk', 'nice', 'status-every', 'seed', 'dir', 'series', 'min-entry-strength', 'min-layer-strength', 'pools', 'stop-limit'].map(f => [f, 'poon sim sandbox is terminal only (Source Round 51, D232)'])),
  'series example': Object.fromEntries(['batches', 'releases'].map(f => [f, 'the multi-batch example is for tests and test vectors (S9-09, D433); the Crypto view\'s form prints the plain example'])),
  demo: { quiet: 'Getting started runs demo -quiet; the GUI has no demo form' },
  keygen: { seed: 'for test vectors only, since it is on the command line (D98); the form has poon ask for the seed in a masked field (-seed-file -)' },
  watch: { once: 'the Watch view reconnects by itself, as poon watch without -once does' },
  'policy export': { network: 'the network badge reads it (network.js, GC-10, D552), not a form: the export forms write bundles' },
  'grind schedule': { 'if-version': 'add and set are applied as edits under the node\'s lock and keep changes made meanwhile (D125); Remove sends it' },
  'peers import': { apply: 'Apply, under the preview, runs the previewed line with -apply', 'if-digest': 'Apply sends the digest the preview printed (D157); a preview has none to send' },
  'settings import': { apply: 'Apply, under the preview, runs the previewed line with -apply', 'if-digest': 'Apply sends the digest the preview printed (D151, D155); a preview has none to send' },
  'policy import': { apply: 'Apply, under the preview, runs the previewed line with -apply', 'if-digest': 'Apply sends the digest the preview printed (D151, GUI-023); a preview has none to send' },
  grind: { lease: 'a lease ends a job its client stops renewing; the GUI\'s Start leaves the job to the node, and Run is followed and stops with the page' },
  // S9-28 (Source R82 A, D522): poon claim -parent builds the rival claim.
  claim: { seed: 'not accepted by poon: the seed goes in a masked field (-seed-file -)' },
  'series sign': { seed: 'not accepted by poon: the seed goes in a masked field (-seed-file -)' },
  // G9-09 (GUI R9 A): Release a batch previews poon batch new for batch K;
  // Sign, under the preview, signs the saved batch with poon batch sign.
  'batch new': { ...Object.fromEntries(['next', 'pools', 'new-issuer', 'claim'].map(f => [f, 'a batch that names its own pools, claim address or new issuer is built in the terminal (poon batch new FILE -next, D235) until a GUI round adds a form for it'])), releases: 'Release a batch is for a series whose batches follow from it, where poon needs no earlier release to build batch K; a -next batch (terminal) takes them' },
  peers: { counts: 'the timed Peers panel runs it, leaving the book to Find peers (ORANGE-017); a panel line is not a form' },
  // GREEN-063: terminal-only until the GUI adds them (a finished-offers table; watch by a payment's tid).
  'bounty list': { done: 'finished offers are terminal-only until the Bounty view adds a table for them (GREEN-063)' },
  'wallet watch': { tid: 'watching a payment\'s credit by its tid is terminal-only until the Wallet view adds it (GREEN-063)' },
  // G9-14 (GUI R16 A, D492; R17 A, D506): the History view's address
  // screen reads the address by credit, a read with no form line.
  address: { from: 'the History view\'s address screen pages the credits by it (Read the next credits, D492): a read with no form line' },
};
// Commands whose subcommands share one set of flags, of which the GUI's
// action select shows each action only the ones poon takes for it (only:,
// GREEN-028): the family's forms together must cover the family's flags.
const FAMILIES = ['peer', 'sim', 'policy'];

// A flag sent with its value after = (-open=false) is that flag.
const flagsOf = line => new Set(line.split(' ').filter(t => /^-[a-z]/.test(t)).map(t => t.slice(1).split('=')[0]));
// commandOf is the command's words, before its first flag; x and 1 are
// what this check typed into fields, as a target can come before flags.
const commandOf = line => {
  const w = [];
  for (const t of line.split(' ').slice(1)) { if (t.startsWith('-')) break; if (t !== 'x' && t !== '1') w.push(t); }
  return w;
};

const seen = new Map(); // command words -> flags the GUI can send
const panelCmds = new Set(); // the first two words of each panel's line
const add = line => {
  const c = commandOf(line).join(' ');
  if (!seen.has(c)) seen.set(c, new Set());
  for (const f of flagsOf(line)) seen.get(c).add(f);
};

try {
  // Every view the navigation lists (gui/web/static/views/index.js), so a
  // new view is checked without being named here (GUI-GREEN-044).
  const views = await page.locator('nav a[data-id]').evaluateAll(as => as.map(a => a.dataset.id).filter(id => id !== 'terminal'));
  assert.ok(views.includes('wallet') && views.length > 8, 'the views were read from the navigation');
  for (const v of views) {
    await page.click(`nav a[data-id=${v}]`);
    await page.locator(`nav a[data-id=${v}][aria-current=page]`).waitFor();
    // In the page, so a field that shows once another is filled (only:)
    // is filled on the next pass, as a user would see it appear.
    const lines = await page.evaluate(() => {
      const out = [];
      // The Wallet view's file and series, set once above its forms.
      for (const i of document.querySelectorAll('#main .wallet-pick input')) { i.value = 'x'; i.dispatchEvent(new Event('input', { bubbles: true })); }
      for (const sec of document.querySelectorAll('#main section.panel')) {
        const form = sec.querySelector('form.fields');
        // A panel runs one fixed line; it counts for the subcommand check.
        if (!form) { for (const c of sec.querySelectorAll('.cmd code')) out.push('panel ' + c.textContent); continue; }
        const sel = form.querySelector('select');
        for (const choice of sel ? [...sel.options].map(o => o.value) : [null]) {
          if (sel) { sel.value = choice; form.dispatchEvent(new Event('input', { bubbles: true })); }
          for (let pass = 0; pass < 3; pass++) {
            // Any other select takes its last choice, which is not empty.
            for (const o of form.querySelectorAll('label:not([hidden]) select')) if (o !== sel) o.value = o.options[o.options.length - 1].value;
            for (const i of form.querySelectorAll('label:not([hidden]) input:not([type=file])')) {
              if (i.type === 'checkbox') i.checked = true;
              else i.value = i.inputMode === 'numeric' ? '1' : 'x';
            }
            form.dispatchEvent(new Event('input', { bubbles: true }));
          }
          for (const c of sec.querySelectorAll('.cmd code')) out.push(c.textContent);
        }
      }
      return out;
    });
    // A panel's line has no fields to fill, so only the subcommand check
    // counts it; the flag check is about what forms can send.
    lines.filter(l => !l.startsWith('panel ')).forEach(add);
    lines.filter(l => l.startsWith('panel ')).forEach(l => panelCmds.add(commandOf(l.slice(6)).slice(0, 2).join(' ')));
  }

  // A field that states poon's default in its placeholder ("default 16")
  // must state the one poon -h prints for its flag, so the GUI's hint
  // cannot drift from poon (GUI-GREEN-043). Each such field is filled
  // alone, so the preview says which flag it is.
  const stated = [];
  for (const v of views) {
    await page.click(`nav a[data-id=${v}]`);
    await page.locator(`nav a[data-id=${v}][aria-current=page]`).waitFor();
    stated.push(...await page.evaluate(() => {
      const out = [];
      for (const sec of document.querySelectorAll('#main section.panel')) {
        const form = sec.querySelector('form.fields');
        if (!form) continue;
        const sel = form.querySelector('select');
        for (const choice of sel ? [...sel.options].map(o => o.value) : [null]) {
          if (sel) sel.value = choice;
          for (const i of form.querySelectorAll('input')) { if (i.type === 'checkbox') i.checked = false; else i.value = ''; }
          form.dispatchEvent(new Event('input', { bubbles: true }));
          for (const i of form.querySelectorAll('label:not([hidden]) input')) {
            // Only a stated value: a number, list or name, not prose.
            const m = /\bdefault:? ([0-9][\w.,:-]*|ed25519|sha256|auto)/.exec(i.placeholder || '');
            if (!m) continue;
            i.value = '7777';
            form.dispatchEvent(new Event('input', { bubbles: true }));
            out.push({ line: sec.querySelector('.cmd code').textContent, said: m[1].replace(/,$/, ''), placeholder: i.placeholder });
            i.value = '';
            form.dispatchEvent(new Event('input', { bubbles: true }));
          }
        }
      }
      return out;
    }));
  }
  const drift = [];
  for (const s of stated) {
    const t = s.line.split(' ');
    const k = t.indexOf('7777');
    if (k < 1 || !t[k - 1].startsWith('-')) continue;
    const fl = t[k - 1].slice(1);
    const cmd = commandOf(s.line.replace(' 7777', ''));
    const r = spawnSync(bin, ['poon', ...cmd, '-h'], { env });
    const m = new RegExp(`^ {2}-${fl}(?: \\w+)?\n\\s+(.*)$`, 'm').exec(`${r.stdout}${r.stderr}`);
    // Go's flag help leaves a zero default out.
    const poon = (m && /\(default "?([^")]*)"?\)$/.exec(m[1]) || [, '0'])[1];
    if (poon !== s.said) drift.push(`poon ${cmd.join(' ')} -${fl}: the GUI says default ${s.said}, poon says ${poon}`);
  }
  assert.ok(stated.length > 5, 'fields that state a default were found');
  assert.deepEqual([...new Set(drift)], [], 'a stated default is poon\'s');

  // A field that offers a fixed set of values (a select or boxes marked
  // with data-flag) offers exactly the ones poon -h lists for its flag, so
  // a book state or event kind Source adds shows up here (GUI-GREEN-048).
  // poon lists them as "...: a, b, c" or "a, b or c".
  const offered = [];
  for (const v of views) {
    await page.click(`nav a[data-id=${v}]`);
    await page.locator(`nav a[data-id=${v}][aria-current=page]`).waitFor();
    offered.push(...await page.evaluate(() => [...document.querySelectorAll('#main section.panel [data-flag]')].map(e => ({
      line: e.closest('section.panel').querySelector('.cmd code').textContent,
      flag: e.dataset.flag,
      values: (e.tagName === 'SELECT' ? [...e.options] : [...e.querySelectorAll('input[type=checkbox]')]).map(o => o.value).filter(Boolean),
    }))));
  }
  // Values poon lists that a field leaves to the terminal for now, each
  // with why, as LEFT_OUT does for flags.
  const LEFT_OUT_CHOICES = {};
  // A value LEFT_OUT_CHOICES leaves to the terminal that the field now
  // offers is a stale entry (G9-15).
  const staleChoices = offered.flatMap(o => Object.keys(LEFT_OUT_CHOICES[`${commandOf(o.line).join(' ')} -${o.flag}`] || {}).filter(v => o.values.includes(v)).map(v => `${commandOf(o.line).join(' ')} -${o.flag} ${v}`));
  assert.deepEqual([...new Set(staleChoices)], [], 'no LEFT_OUT_CHOICES entry for a value a field offers');
  const choiceDrift = [];
  for (const o of offered) {
    const cmd = commandOf(o.line);
    const r = spawnSync(bin, ['poon', ...cmd, '-h'], { env });
    const m = new RegExp(`^ {2}-${o.flag}(?: \\w+)?\n\\s+(.*)$`, 'm').exec(`${r.stdout}${r.stderr}`);
    const help = m ? m[1].replace(/\s*\([^()]*\)\s*$/, '') : '';
    const list = (/: ([a-z-]+(?:, [a-z-]+)+)$/.exec(help) || /([a-z-]+(?:, [a-z-]+)* or [a-z-]+)$/.exec(help) || [, ''])[1];
    const leftOut = LEFT_OUT_CHOICES[`${cmd.join(' ')} -${o.flag}`] || {};
    const poon = list.split(/, | or /).filter(Boolean).filter(v => !leftOut[v] || o.values.includes(v));
    if ([...o.values].sort().join() !== [...poon].sort().join()) choiceDrift.push(`poon ${cmd.join(' ')} -${o.flag}: the GUI offers ${o.values.join(', ')}; poon lists ${poon.join(', ') || 'none'}`);
  }
  assert.ok(offered.length >= 4, 'fields that offer a fixed set of values were found');
  assert.deepEqual(choiceDrift, [], 'a field offers exactly the values poon lists');

  // Every subcommand poon lists is run by some view, or LEFT_OUT_SUBS says
  // why not. An action select is a copy of poon's list of subcommands, and
  // a new action would carry flags the family already has, so the flag
  // check alone would miss it (GUI-GREEN-045). The lists come from poon
  // help ("poon peer timeout|block|…", "poon policy export …") and from the
  // help of each command that has its own (poon grind help, poon wallet help).
  const LEFT_OUT_SUBS = {
    'sim cluster': 'Source Round 48 (D223): a real-time stress test that starts many real nodes in one process; terminal only',
    'sim sandbox': 'Source Round 51 (D232): real nodes kept running until Ctrl-C for a person to join; terminal only',
    'completion bash': 'sets up a shell, not the GUI', 'completion zsh': 'sets up a shell, not the GUI', 'completion fish': 'sets up a shell, not the GUI',
    'batch sign': 'Sign, under the Release a batch preview (poon batch new), runs it on the saved batch file once poon batch info has held that file to the preview (GUI-027, G9-09); a preview line never signs',
    // G9-08 (GUI R15 A, D490): Claim a credit runs it under the form as the serial is typed, a read with no line of its own.
    'credit batch': 'Claim a credit\'s batch line runs it as the serial is typed (G9-08, D490); it is a read under the form, not a form line',
  };
  const helpOf = args => { const r = spawnSync(bin, ['poon', ...args], { env }); return `${r.stdout}${r.stderr}`; };
  const subs = new Set();
  for (const m of helpOf(['help']).matchAll(/^ {2}poon ([a-z]+) ([a-z][a-z|-]*)(?= |$)/gm)) {
    for (const sub of m[2].split('|')) subs.add(`${m[1]} ${sub}`);
  }
  for (const cmd of ['grind', 'wallet']) {
    for (const m of helpOf([cmd, 'help']).matchAll(/^ {2}([a-z]+)(?= )/gm)) subs.add(`${cmd} ${m[1]}`);
  }
  assert.ok(subs.has('peer block') && subs.has('grind schedule') && subs.has('wallet pay'), 'the subcommands were read from poon help');
  const ranSubs = new Set([...seen.keys()].map(c => c.split(' ').slice(0, 2).join(' ')).concat([...panelCmds]));
  const missingSubs = [...subs].filter(c => !ranSubs.has(c) && !LEFT_OUT_SUBS[c]).map(c => `poon ${c}`);
  assert.deepEqual(missingSubs, [], 'every subcommand poon lists is run by a view, or LEFT_OUT_SUBS says why not');
  // An entry for a subcommand a view runs is stale (G9-15).
  assert.deepEqual(Object.keys(LEFT_OUT_SUBS).filter(c => ranSubs.has(c)), [], 'no LEFT_OUT_SUBS entry for a subcommand a view runs');

  const gaps = [];
  for (const [cmd, sent] of seen) {
    if (!cmd) continue;
    // poon prints a command's flags to standard error for -h.
    const r = spawnSync(bin, ['poon', ...cmd.split(' '), '-h'], { env });
    const help = `${r.stdout}${r.stderr}`;
    const listed = [...help.matchAll(/^ {2}-([a-z][a-z0-9-]*)/gm)].map(m => m[1]);
    const words = cmd.split(' ');
    const left = Object.assign({}, ...words.map((_, n) => LEFT_OUT[words.slice(0, n + 1).join(' ')] || {}));
    if (FAMILIES.includes(words[0])) {
      for (const [c, fl] of seen) if (c.split(' ')[0] === words[0]) fl.forEach(f => sent.add(f));
    }
    for (const fl of listed) if (!sent.has(fl) && !EVERYWHERE[fl] && !left[fl]) gaps.push(`poon ${cmd} -${fl}`);
  }
  assert.deepEqual(gaps, [], 'every flag poon lists is sent by a form, or LEFT_OUT says why not');
  // A LEFT_OUT entry for a flag a form now sends for that same command is
  // stale: the reason would say the flag is terminal only when it is not
  // (G9-15).
  const staleFlags = Object.entries(LEFT_OUT).flatMap(([cmd, fls]) => Object.keys(fls).filter(fl => seen.has(cmd) && seen.get(cmd).has(fl)).map(fl => `poon ${cmd} -${fl}`));
  assert.deepEqual(staleFlags, [], 'no LEFT_OUT entry for a flag a form sends');
  assert.deepEqual(errors, [], 'no page errors');
  console.log(`gui parity e2e: ok (${seen.size} commands)`);
} finally {
  await close();
}
