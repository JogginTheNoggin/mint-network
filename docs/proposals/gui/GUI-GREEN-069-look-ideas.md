# GUI-GREEN-069: Three look ideas on the new base (Round 5 B)

| Field | Value |
| --- | --- |
| Status | declined |
| Based on | main @ 202151c |
| Area | gui/web/static/style.css (tokens only), optionally a Look setting in views/settings.js and where.js |
| Effort | small each |
| Decided by | The owner, 2026-11-11: the round 5 look stays as it is |

## Summary

The owner wants to see several ideas that are nice but not too crazy. Each idea below changes only CSS tokens and a few card rules on the merged look (the base). I rendered Getting started and Node in light and dark for each; the sheets show the base (top left), A (top right), B (bottom left) and C (bottom right):

- /mnt/project-files/gui-look/sheet-light-start.png
- /mnt/project-files/gui-look/sheet-dark-start.png
- /mnt/project-files/gui-look/sheet-light-node.png
- /mnt/project-files/gui-look/sheet-dark-node.png

## The ideas

**A: Refined steel.** The base with a lighter dark mode (page `#262d39`, panel `#364051`) so panels separate from the page, and quiet done-step buttons. Smallest change; keeps the hard-surface feel.

**B: Soft slate.** Rounded cards (14 px) with a soft shadow, no cut corner, a white header and menu in light mode, a bright blue accent. Friendliest and most familiar; least distinctive.

**C: Paper.** A warm off-white page, green accent, serif headings, warm dark mode. Calm and official; furthest from the site's silver. Needs the owner's taste.

My pick: A as the default, since it fixes the weak dark separation at the least cost; B as an optional "Look" setting for people who like round cards.

## Optional: a Look setting

A select in Settings (Steel, Slate, Paper) that sets a `data-look` attribute beside `data-theme`, stored under a `poon-gui-` key. Each look is a block of tokens under `:root[data-look="..."]`. Nothing else in the page changes. The setting is per browser only.

## Token sets (from the renders)

### A

```css
/* A: Refined steel — today's look, with separation in dark and a calmer done step */
@media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { --bg:#262d39; --panel:#364051; --line:#4f5b70; --edge:#7a879d; } }
:root[data-theme="dark"] { --bg:#262d39; --panel:#364051; --line:#4f5b70; --edge:#7a879d; }
.steps li.step:has(.step-done:not([hidden])) button.primary { background:transparent; color:var(--ink); border-color:var(--line); }
.steps li.step:has(.step-done:not([hidden])) { opacity:.92; }

```

### B

```css
/* B: Soft slate — rounded cards with a soft shadow, no cut corner, a lighter frame */
:root { --bg:#eef1f6; --panel:#fff; --line:#dde2ea; --accent:#2f5fe3; --round:9px; --cut:0px;
  --gun:#ffffff; --gun-2:#eef1f6; --gun-line:#dde2ea; --gun-ink:#1a2233; --gun-muted:#586377; --gun-faint:#6b768a; --gun-signal:#2f5fe3; }
@media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { --bg:#1d232e; --panel:#283040; --line:#3a4559; --accent:#8fb4ff; --accent-ink:#0e1626;
  --gun:#171c26; --gun-2:#232b3a; --gun-line:#313c50; --gun-ink:#eef1f6; --gun-muted:#b6c0d0; --gun-faint:#8f9bb0; --gun-signal:#8fb4ff; } }
.panel,.steps li.step { clip-path:none; border:1px solid var(--line); border-radius:14px; box-shadow:0 1px 2px rgba(15,25,45,.06),0 6px 18px rgba(15,25,45,.06); }
.top { background:var(--gun); border-bottom:1px solid var(--gun-line); }
.brand { color:var(--gun-ink); }
#nav { background:var(--gun); border-right:1px solid var(--gun-line); }
#nav a, #nav a.active { color:var(--gun-ink); }
#nav a.active { background:var(--gun-2); }
.top .where,.top .version { color:var(--gun-muted); }
.top .badge { color:var(--gun-ink); }

```

### C

```css
/* C: Paper — warm neutrals, a light frame, a serif for headings, one green accent */
:root { --bg:#f5f2ea; --panel:#fffdf8; --ink:#1f2420; --muted:#585f57; --line:#ddd6c6; --edge:#b9ad92; --accent:#1f6b4f; --round:6px;
  --gun:#ece7da; --gun-2:#e1dac8; --gun-line:#cfc7b2; --gun-ink:#1f2420; --gun-muted:#585f57; --gun-faint:#6f7468; --gun-signal:#1f6b4f; }
@media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { --bg:#23211d; --panel:#2e2b26; --ink:#f1ede4; --muted:#c3bcad; --line:#4a463e; --edge:#6d675b; --accent:#8fd3b2; --accent-ink:#0f1f17;
  --gun:#1c1a17; --gun-2:#2a2722; --gun-line:#3e3a33; --gun-ink:#f1ede4; --gun-muted:#c3bcad; --gun-faint:#9a9384; --gun-signal:#8fd3b2; } }
h1,h2,.brand { font-family:Georgia,"Iowan Old Style","Palatino Linotype",serif; }
.top { background:var(--gun); border-bottom:1px solid var(--gun-line); }
.brand,.top .badge { color:var(--gun-ink); }
.top .where,.top .version { color:var(--gun-muted); }
#nav { background:var(--gun); border-right:1px solid var(--gun-line); }
#nav a, #nav a.active { color:var(--gun-ink); }
#nav a.active { background:var(--gun-2); }

```

## White's checklist, for this change

| Line | Answer |
| --- | --- |
| 2. CHANGELOG and FEATURES | Only if a look is chosen |
| 8. Browser storage | A Look setting would add one `poon-gui-look` key |
| 9. `/api/` shapes | Unchanged |

## Cost and risk

Nothing built here; the CSS above is tested only as an overlay in screenshots.
