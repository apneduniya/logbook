# Logbook web: design rules

**The look:** a dark slate app with a sidebar, rounded panels and one accent colour from a palette the person picks, after Hackatime's dashboard and T3's apps. The owner accepted it on 2026-12-08. It replaces the B3 "mono HUD" direction; the B3 rules that still hold are kept below, and some components still speak in its ink-and-pixel voice. These rules say how to choose; they are not a checklist to apply everywhere.

The tokens live in `src/routes/layout.css` (the default palette, so the first paint is right) and `src/lib/appearance.ts` (every palette, set on `:root` when the page loads).

## References (why this direction)

| Reference                               | What we took                                                                                                                   |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Hackatime's dashboard (what teens know) | A sidebar of sections, breakdown pies for projects, languages, editors and systems, a palette picker with Hackatime's palettes |
| T3 Chat and T3 Code                     | The default slate palette, the T3 palettes, rounded panels on a slightly lighter surface                                       |
| Hackatime's docs                        | Editor guides with screenshots in light and dark, and a docs shell with a rail of guides                                       |
| Invoice layouts                         | The review page as one document: meta block, totals, itemised lines                                                            |
| Sentry's issue page                     | Figures at the head, the body on the left, a rail of actions on the right                                                      |
| GitHub Actions run list                 | List rows with a status glyph, not a pill                                                                                      |
| Harvest and Toggl Track approvals       | One total with its split; the decision as "APPROVED by …" plus a comment                                                       |
| GitHub's and Linear's consent screens   | One framed sheet: who asks, what each scope allows, where you go back to                                                       |
| Linear's OAuth app page                 | An app as a record: facts apart from credentials                                                                               |

## Theme and palettes

- **The default** is the slate palette "Default" (`t3-code`) in dark mode: ground `#171b23`, surface `#1e2430`, ink `#e5e9f0`, accent `#78b7f5`.
- **18 palettes:** 6 T3 ones (Default, Chat, Grove, Ocean, Ember, Iris) and 12 from Hackatime (Classic, Midnight, Neon, Catppuccin Mocha and Latte, Gruvbox Dark, GitHub Dark and Light, Nord, Rose Pine and Rose Pine Dawn, AMOLED). Each gives ground, surface, raised, text, muted, faint, rule, feature, secondary and accent.
- **Modes:** System, Light and Dark, picked in Settings → Appearance. Dark uses the palette's own colours, so a light palette (GitHub Light) stays light. Light uses one shared paper set (ground `#f4f2ed`, ink `#26232c`) with the palette's accent.
- **Saved in the browser only** (`localStorage`, `logbook.appearance.v2`), never on the server. Without a saved choice, or when storage fails, the default applies.
- **Contrast is kept, not hoped for.** `appearanceTokens` moves a palette's accent towards black on a light ground, or white on a dark one, until it reads at 4.5:1, and text on the accent takes whichever of ink (`#17131c`) and white reads better. Every dark palette keeps its own accent in dark mode. A test checks every palette in both modes.
- **The page says what it shows:** `color-scheme` and `data-color-mode` on `:root` follow the ground on screen, not the mode's name. Native controls follow it, and so does CSS that must match the page (editor guide screenshots).

## Tokens

| Token                                           | Use                                                                                                                                                                                                    |
| ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `--color-ground`                                | The page                                                                                                                                                                                               |
| `--color-surface`                               | Panels, the sidebar, cards                                                                                                                                                                             |
| `--color-surface-raised`, `--color-fill`        | Hover rows, inputs' wells, code, idle minutes                                                                                                                                                          |
| `--color-ink`, `--color-ink-2`, `--color-ink-3` | Text: primary, secondary (sentences, hints), tertiary (labels, meta, field borders on the public pages)                                                                                                |
| `--color-rule`                                  | Hairlines: panel borders, dividers, field borders when signed in                                                                                                                                       |
| `--color-accent` (`-strong`, `-contrast`)       | The accent (below); `-contrast` is text on an accent fill                                                                                                                                              |
| `--hatch`                                       | Agent-alone minutes                                                                                                                                                                                    |
| `--dash-*`                                      | The same palette under the dashboard's and landing page's names (`--dash-surface`, `--dash-accent`, `--dash-accent-soft` for the palette's secondary colour, `--dash-tooltip`, `--dash-chart-ring`, …) |

Write colours as tokens. The only fixed colours are chart series (below), the light mode set in `appearance.ts` and the ban notice's red.

## The accent

The accent marks what is current, chosen or primary:

- fills: the sidebar's current section, the primary button (`.cta`) and Sign in, the wordmark's tile, progress bars, and counted minutes in signed-in minute strips;
- text and edges: links in the docs, the live badge, a chosen palette card, a focused field (signed in), a hovered button's border (signed in).

It is never a verdict: decisions stay ink stamps (`DecisionStamp`). It never names a category: chart series have their own colours. Warnings are sentences, not colour; the one exception is `/banned`, whose red notice follows Hackatime's.

## Type: three voices, each with a job

| Voice | Font           | Used for                                                                                                                |
| ----- | -------------- | ----------------------------------------------------------------------------------------------------------------------- |
| Sans  | Geist          | Everything people read: navigation, headings, panel heads, sentences, buttons, form labels                              |
| Mono  | Geist Mono     | Numbers in rows, dates, durations, small labels (`.lbl`), panel meta                                                    |
| Pixel | Departure Mono | A few marks only: page titles (`h1.px`), segmented controls and copy buttons (caps), the decision stamp, the live badge |

- **Sentences are sans,** even small help text. Use `.hint`: Geist at 13 px, `ink-2`, 60 characters wide at most. A full sentence in tiny mono is the hardest text on the page to read.
- **Panel heads are sentence case in sans** (`Panel`: 14 px, weight 650), with the meta in mono on the right.
- The root font size is 13 px, so Tailwind's spacing steps are 3.25 px (`px-4` is 13 px). Write a panel edge's padding in pixels (`px-[14px]`), never as a spacing step.
- The fonts are self-hosted: no font requests leave the site.

## Layout

- **Signed in:** a 280 px sidebar (`Header.svelte`) beside the page, whose column is at most 1,440 px wide. From 721 to 900 px the sidebar is a 74 px rail of icons. Under 721 px it becomes a top bar: the photo and name with Logout on the right, the sections in a scrolling row under them.
- **Home** is the Svelte components in `src/lib/home/`, styled by the `rd-*` classes in `dashboard.css`.
- **Panels** (`Panel`, and `DashPanel` on Home) have a 1 px `--color-rule` border, a 14 px radius (17 px on Home), the surface colour and no shadow. Heads are 48 px tall (54 px on Home); bodies are padded about 20 px.
- **Grids:** the review and app pages put panels on an 8/4 grid (`calc((100% - 12px) * 8 / 12)`) with 12 px gaps; Home uses 2 and 3 equal columns that stack under 850 px; Projects is a grid of cards (3, then 2, then 1 column).
- **Edges:** every element starts on its panel's left edge. Nothing bleeds past a column, including hover tints, which stay inside the element.
- **Docs** (`/docs`) leave the app shell: a top bar with the wordmark and search, a rail of sections and editor guides on the left, the article (at most 900 px) and "On this page" on the right. Under 1,120 px the right rail goes; under 760 px it is one column.
- **Public pages** (the signed-out home, a review link signed out, consent) have the public header: the wordmark and, except on consent, reading links and Sign in.
- **Shadows** are for things that float: tooltips and menus, the landing page's example figure and the ban notice. Never on panels.
- The page's own scrollbar is hidden; panels that scroll show a thin one.

## Navigation

- The sidebar's sections are Home, Projects, Submissions, Docs, Settings, Admin (maker admins only) and My OAuth Apps (`#lib/sections.ts`). The current section is an accent fill; at most one is current (`/apps/review` is Admin's).
- The photo and name at the top open your public profile. The agent's state and Logout sit at the bottom.
- In the docs, the current section or guide is a filled row; the editor list opens on a guide's page.

## Interaction

- **Within a page, a chosen segment or filter is an inverted ink block** (`Segmented`), never an underline. The accent fill is the sidebar's alone. Settings' palette and mode pickers outline the chosen card in the accent instead, because they preview colours.
- **Links:** in prose, the accent; in lists and headers, muted at rest and ink on hover. Arrows (→, ↗) only on links that go somewhere else.
- **Buttons:**
  - Secondary (`.btn`): signed in, a rounded surface button with a hairline border that takes the accent on hover; on public pages, bordered and filling with ink on hover.
  - Primary (`.cta`): the accent fill signed in and on the signed-out home; solid ink elsewhere. Use it for the one action a page is for: "Start tracking", Allow on the consent page.
  - Destructive actions ask once inline (`ConfirmButton`) instead of opening a modal. The trigger is a bordered button, not muted text, because it acts. Its error shows by its own row, never in a page-level notice.
  - Deciding actions that need a reason (reject, adjust) use `ReasonConfirm`: the same inline ask, with a reason field (and hours for adjust) checked on submit. A failure keeps what was typed.
  - Copy buttons (`CopyField`) are small pixel caps inside the value's box. A review link is copied, never printed in full; a one-time secret is masked until "Show".
- **Form fields** show their border at rest (`--color-rule` signed in, `ink-3` on public pages); signed in they round to 8 px and take the accent on focus.
- **Errors on fields** show after the field is left or a save is tried, not from the first keystroke.
- **Disabled:** don't disable a submit button to signal invalid input; let it explain on submit. Buttons disable only while busy.
- **Focus** is always visible: a 1 px ink outline, 2 px out; signed-in fields take an accent outline instead.
- **Motion:** 120 to 150 ms colour and transform transitions, and the live badge's dot. Everything stops under `prefers-reduced-motion`.

## Charts

- **Series colours are fixed,** not from the palette, so a project or language keeps its colour whatever the theme: 8 for the pies and 7 for the project timeline (`#lib/home`), with grey `#667085` for "Other". The pie's selected slice stays coloured and the others dim.
- **Tooltips** float with a shadow and follow the pointer; the same numbers are also in the legend or a visually hidden table, so screen readers get them.
- A chart whose numbers appear only on hover carries a visually hidden table.
- Copy never promises an interaction the device lacks: hover hints are hidden on touch screens.
- **Minute strips** (`MinuteStrip`) use the review packet's alphabet: counted is ink (the accent when signed in), agent alone hatched, cut and idle fill, unbacked outlined, and a mismatch is ink with a notch (a shorter bar). Up to two hours draw a cell per minute; longer windows draw runs. Commits are ticks above the strip whose detail line shows under it on hover, focus or tap. Every strip has a hidden table of its runs.

## Avatars and marks

- **A person** is their Slack profile photo, loaded from Cachet (`https://cachet.dunkirk.sh/users/<slack_id>/r`, a Hack Club community service that redirects to Slack's CDN, `avatars.slack-edge.com`). That is why the CSP's `img-src` allows those two hosts and no others. Loading it tells Cachet the person's Slack ID and IP address; the in-app privacy docs say so.
- Without a Slack ID, or when the photo fails to load, they get the pixel identicon drawn from their username (`Identicon`).
- **An app's mark** is the identicon of its slug. There are no uploaded logos.
- Editor icons are Hackatime's, served with its editor guides (`static/hackatime-docs`, MIT).

## Review page

- An audited timesheet read like an invoice: the SUBMISSION meta block, three figures with counted the biggest, a one-sentence evidence line with its tag, then itemised panels.
- On desktop it uses the 8/4 grid, with a rail of JUSTIFICATION, DECISION and, for program members, SUBMITTER (the submitter check). On phones it is one column, and for program members the decision moves up under the figures.
- It never shows who submitted (ADR 0023).
- Times are UTC and say so. Hours are programs' one-decimal hours (`12.4 h`). Line amounts and day totals use the usual `4h 00m`.
- The decided stamp is inverted ink with a second hairline rule 3 px outside it, like a rubber stamp, so it never reads as a solid ink button. The small stamp in list rows has no rule.
- On desktop the DECISION panel stays in view (sticky) while the document scrolls. On phones the page stacks in source order; the decision (for members) or the justification (for the submitter) is rendered again under the figures and the rail's copy hides, so tab order matches what people see.
- Days strips share one window of the day: the active hours with at least half an hour either side, on whole hours. Commit ticks closer than a 24 px target share one button whose detail lists each commit.
- Warnings are sans sentences with a 2 px ink rule on the left. They are never coloured.

## Submissions

- The list is a run list: an ink glyph (○ verifying, ● ready, ✕ failed, — withdrawn), never a pill. Counted hours and their evidence (`870 min verified`, `2 differ · 35 unbacked`) stay on one line each on desktop; on phones they and the dateline wrap rather than cut the program's name.
- Row actions start on their column's left edge, so Copy link lines up from row to row whatever else a row offers. While Withdraw asks, Copy link steps aside.
- A command people paste is shown whole and copyable. Its placeholders are caps words (`PROJECT`), never `<angle brackets>`, which a shell reads as redirects.
- "Submit these hours" reuses the settings form layout (label left, field right).

## Apps and consent

- **An app's page** is a record: FACTS beside CREDENTIALS on the 8/4 grid, the INBOX across the page (it needs the width), then REVIEWERS, the owner's FRAUD SQUAD ACCESS application and DELETE APP.
- **Owner-only actions are hidden** for reviewers, never shown disabled.
- **A one-time secret** sits in a `CopyField`, masked until "Show", with one sentence saying it can't be shown again. Afterwards only "Set <date> UTC" is shown, never a masked value that looks retrievable.
- **Mono fields:** `.field` resets the font, so fields for URIs, slugs and usernames add `.field.mono` locally.
- **The consent page** has only the wordmark in its header. One sheet about 520 px wide, centred in space, holds the two identicons (the app's → yours), "<App> by <owner> wants to:", scope rows with their label in `.lbl` on the right, the host you go back to in mono, then Allow and Deny side by side from the left edge, at the same 44 px height. The trust sentence and the way to remove access sit under the sheet as `.hint`. No checkboxes per scope (there are no partial grants) and no colour.
- **Dead ends are sentences without buttons:** an ended request or a broken app link says what happened and what to do, and offers no button that would only fail.

## Docs

- In-app docs are short and link to the full docs site where it says more (`#lib/docs/pages.ts`).
- Editor guides keep Hackatime's screenshots, which come in light and dark: the page shows the one that matches `data-color-mode`. Their words are the upstream guides adapted for Logbook (`src/lib/docs/hackatime/README.md`), and the page footer credits the source and its MIT licence.

## Words

- **Counted:** credited by the agent.
- **At the keyboard:** raw editor time.
- **Agent alone, idle:** time that wasn't counted.
- **Total time** on Home adds counted and agent-alone time (and, on All Time, imported Hackatime history); it is labelled as total, never as counted.

Never call raw time "coding time" or "hours worked". Sentences are plain and short, in second person. Example content in the UI is labelled "example" and made up.

## Signed-out home

- The hero holds one promise, one sentence and the primary action, "Start tracking" (Hack Club sign-in), with "See what Logbook does" beside it. The picture is an example dashboard of a made-up account, labelled as an example.
- The sections under it answer the questions people ask, in order: why (Philosophy), what it does (Features), whether their editor works (Integrations, with the editor icons), how to start (Setup) and the FAQ.
- Privacy copy names what reaches the server (activity metadata such as project, language and file names, and counted minutes) and what never does (code, prompts, keystrokes). "Only timings leave your laptop" was wrong and was removed.

## Don'ts (already tried and rejected)

- A dotted background, corner ticks and an outer frame around the page.
- Bright white index tabs on panel heads.
- An evidence panel on the dashboard (evidence belongs to submissions).
- The accent as a verdict or as a chart series.
- Fake logos: an app's mark is the identicon of its slug.
- Decorative bits that answer no question.
- "Fig. 1" style numbering when there is no Fig. 2.
