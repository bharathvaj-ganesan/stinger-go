# ADR 0001: The UI theme lives in the kit

- **Status:** accepted
- **Date:** 2027-01-02
- **Applies to:** stinger-go and every app built on it. This file is synced, so each app has a copy.

## Context

Smriti first got its theme as a stylesheet of its own, laid over the kit's. Within a day there were two copies of every color, one in stinger-go and one in Smriti, plus heading sizes, link styles, badge colors and the hand cursor that only Smriti had. A change to the look had to be made twice, and a new app would have started without most of it.

## Decision

**stinger-go's UI kit (`web/vendor/stinger`) is the only place where the look is defined. Apps use it and define none of it.**

The kit owns:

| What | Where |
| ---- | ----- |
| Colors for light and dark, corners, text sizes, cursors, font smoothing | `shell/src/index.css` |
| Typefaces and their licence | `fonts/` |
| Buttons, inputs, tabs, badges, cards, dialogs | `ui/src/` |
| Text styles: headings, links, code, numbers | `ui/src/typography.tsx` |
| Page layout, sections, sidebar, sign-in page | `shell/src/` |
| Light, dark or follow the computer (the default) | `shell/src/lib/theme.ts` |

An app owns its pages, their layout (spacing, grids, widths), its name and icon, and its words, such as the text on the sign-in page (`login` in the shell's config).

In `web/src`, an app:

- uses kit components, kit text classes and token classes (`bg-muted`, `text-link`, `rounded-lg`);
- uses `var(--…)` tokens where a library needs styles in JavaScript;
- has no raw colors, no `@font-face` or font names, and no rules that restyle kit components;
- does not redefine the kit's variables.

## Changing the look

1. Make the change in stinger-go, in `web/vendor/stinger`. If an app needs something the kit lacks, such as a new badge color, add it to the kit.
2. Regenerate `web/scripts/theme.patch`, which puts the theme back after the kit is refreshed from its source. The command is in `web/scripts/sync-ui.sh`.
3. Add a CHANGELOG entry and raise `.stinger/VERSION`.
4. In each app, run `make stinger-sync`.

To try an idea on an app's real pages, edit the kit in a scratch copy of that app, then move the edit to stinger-go.

## Consequences

- One change restyles every app, and a new app looks right from its first page.
- A small visual fix for one app needs a stinger-go release and a sync.
- Every app looks alike. An app that needs its own brand needs a new ADR that says which tokens it may set.
- The theme is a patch over the kit's source, so a refresh can conflict. `sync-ui.sh` stops when it does.

## Alternatives considered

- **A theme file in each app.** This is what we had. The copies drift apart.
- **A separate theme package.** Apps already get the kit through sync, so a package would add a second way to ship the same files.
