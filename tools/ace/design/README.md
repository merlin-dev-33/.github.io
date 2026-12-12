# Pearl Crimson v0.5 — Retail Tools

Approved aesthetic reference for the Ace retail utilities. Refined Aero with modern minimalism: satin crimson, pearl-white surfaces, ice-blue surroundings, restrained bevels and layered shadows. Typography prioritizes legibility: near-black lettering on light surfaces, without decorative text relief.

## Rules

- Use the original approved dimensional PNG app icons with transparent corners.
- Primary actions: crimson lacquer gradient, dark border, subtle top highlight, white lettering with dark text shadow.
- Secondary and download actions: pearl-white to silver gradient, graphite lettering, 8 px control radius. Reserve crimson lettering for meaningful semantic accents.
- Panels: 15 px corner radius, restrained surface gradient, fine border, contact and ambient shadows.
- Readability first: near-black titles (#101419), graphite body text (#111820), and dark supporting text (#252e38) on pearl/ice. No decorative text shadows or outlines on light surfaces. Prefer 13–16 px for working labels and supporting copy, 700 weight for controls, and 750–800 for headings. Reserve crimson for accents, selected states and primary actions. Preserve all printed typography and geometry.
- Typography: Segoe UI / system sans-serif. Preserve document typefaces and print geometry.
- Preserve disabled, destructive, selected and focus states. Use reduced-motion support.
- Embed the canonical stylesheet into every distributable HTML tool; use screen-only adapters for existing selectors. Never make standalone tools depend on a remote CSS file.
- Keep the actual printed signage, SKU sheets, barcodes, order forms, pricing tables and their original print rules unchanged. The interface is themed, not the printed document.
- Do not alter business logic, pricing data, app IDs, or storage keys during design updates.

Canonical stylesheet: [pearl-crimson-v0.5.css](pearl-crimson-v0.5.css). The launcher and two existing Ace applications embed the same approved rules with local screen-only adapters.

## Approved typography standard — readability revision 2

The final readability treatment was approved on December 12, 2026. It supersedes the earlier burgundy headings and layered text relief. Keep the Pearl Crimson identity in the materials, icons and controls rather than in decorative lettering.

| Element | Standard |
| --- | --- |
| Main headings | Near-black `#101419`, 750–800 weight, normal letter spacing |
| Body text and field values | Dark graphite `#111820`, generally 500 weight |
| Supporting text | `#252e38`, generally 13–16 px, 500–600 weight |
| Working field labels | 13 px, 700 weight |
| Buttons and tabs | 13–14 px, 700 weight |
| Primary actions and selected tabs | White lettering on satin crimson; subtle dark text shadow permitted |
| Light-surface typography | No text shadow, outline, glow or decorative relief |

Retain Segoe UI with system sans-serif fallbacks. Reserve crimson lettering for meaningful semantic accents such as destructive actions and price emphasis, not ordinary headings or navigation. Keep disabled states distinct, and never use color alone to communicate state.

### Implementation and acceptance

- Use the canonical `--pc-title-ink`, `--pc-ink` and `--pc-muted` tokens. The screen-only readability rules override the older base typography.
- Embed the canonical CSS in every standalone Ace HTML utility; use local screen-only adapters for size and weight adjustments, including installation dialogs.
- Keep gradient fills, dimensional icons, surface shadows, window chrome and existing control states.
- Keep printable documents, barcode geometry and print typography unchanged.
- Before releasing new utilities, check actual rendering in Chrome at normal desktop scale, narrow window widths and installed-app mode. Verify that text remains legible, controls do not clip, and printed output is unaffected.

## Ace logo treatment

Use the original logo silhouette with the [crimson satin](ace-logo-crimson.svg) treatment on light backgrounds, and [pearl relief](ace-logo-pearl.svg) on dark rails. These are screen-only variants derived from the existing embedded artwork. Embed them as SVG data URLs in standalone tools. Preserve the original logos in print and in fixed preprinted-stock/template artwork. Do not alter the logo's shape, proportions, or placement.

## Consolidated sign tools

Sign Builder includes the original 12-card SKU Wall mode, duplex cashier binder, large/medium/small signs and preprinted-stock support. The retired standalone SKU Wall v8 is available in repository history. New installations should use Sign Builder. On first use, a saved standalone SKU Wall layout is imported from the same browser origin only when no existing Sign Builder layout or embedded snapshot exists. The legacy storage entry is retained; existing Sign Builder layouts are never overwritten.

## Installed desktop title bars

Use the Window Controls Overlay manifest display override with standalone fallback. Extend the canonical satin crimson material into the title-bar area only in overlay display mode; keep the draggable icon/name within the `titlebar-area-*` safe rectangle and leave native controls to the browser. Offset sticky toolbars below the title bar. Hide the custom chrome in regular tabs and in print; preserve application IDs, start URLs and scopes. Browser-controlled buttons and their backgrounds can differ from the custom gradient. Existing installations may need to enable the overlay or reinstall to refresh their manifest.

## Desktop icon revisions

Chrome treats installed app icon URLs as immutable for update detection. When changing icon artwork, publish it at a new versioned filename and update the manifest, installation dialog, and launcher card references together. Keep app IDs, scopes and start URLs stable. Leave previous icon assets available for older cached pages. Existing installations may require accepting the app icon update or uninstalling/reinstalling without clearing site data.

## Installed application identity — mandatory

Each installable utility on the shared GitHub Pages origin must declare a unique, explicit root-relative manifest `id` including the repository and application directory (for example `/.github.io/tools/ace/screen-service/`). A relative `id: "./"` resolves against the start URL's **origin**, not the manifest's directory; it therefore collides across sibling applications. Keep the corrected IDs stable for future releases. The app's start URL, scope and service-worker cache remain directory-local. The launcher may have a broader scope than the child tools, but its identity must still be distinct.

The December 12, 2026 identity correction applies to all five currently published Merlin apps. Previous shortcuts installed under the shared root ID cannot reliably identify their intended application. Uninstall old conflicting entries via Chrome's installed-app list without clearing site data, refresh the launcher, and reinstall each desired application individually. Existing browser-origin storage keys are unchanged. For release testing, install multiple apps in the same Chrome profile, close and reopen each shortcut, and verify the name, icon and actual launch URL.

## Screen Service order entry and cashier quantity

Screen Service v11.17 supports keyboard-first entry. Enter advances through visible fields; Shift+Enter goes back. Up/Down advances through ordinary single-line inputs and selects options in dropdowns. Left/Right moves between fields from dropdowns or at the edge of a text field; Alt+any arrow moves between fields, preserving native date, numeric caret and multiline editing. Ctrl+Enter inserts a newline in notes. Native Tab remains available. Enter on the last field focuses Add Another Screen without creating or printing an order automatically. The add buttons focus the first field of the new screen.

For cashier PDF output, show a high-contrast outlined quantity callout in each item header when quantity exceeds one, emphasize the quantity in the item details, and show the total physical screen count next to the final order total. Keep existing pricing, SKU 44 barcode, diagrams, signatures, and print pagination unchanged.

### v11.18 horizontal keyboard refinement

In the closed order form, Left/Right explicitly navigates to the previous/next visible field from both dropdowns and number inputs, including whole-inch and fraction controls. Up/Down changes dropdown options, skipping disabled or hidden options and dispatching normal input/change events so pricing and conditional fields update. All four arrows navigate from numeric inputs. Text caret and multiline/date controls retain their previous behavior. Alt+Arrow always navigates. The native expanded dropdown remains browser-controlled; close it with Escape to resume field navigation. No changes to pricing or cashier PDF output.

### v11.19 controlled dropdowns — supersedes v11.18 keyboard behavior

Native dropdown popups can consume browser key events, so Screen Service uses focusable, styled dropdown buttons and a controlled listbox while retaining the original native selects as hidden data fields. Left/Right navigates from every order field, including an open dropdown; Up/Down changes dropdown values or navigates ordinary inputs. Space/F4 opens or closes the list, Escape closes it, and Enter advances. Date/notes vertical keys remain native; Alt+Arrow always navigates. Preserve the original data-field values, input/change events, dynamic visibility, pricing and printed PDF. The navigation handler and dropdown CSS were tested in actual Chromium on a representative form fixture; complete deployed PWA and print regression testing remain separate release checks.

### v11.20 unified banker navigation — supersedes earlier keyboard rules

Every closed order-entry field, including customer, date, whole-inch, fraction, quantity, notes, and conditional frame fields, uses the same four-arrow policy: Left/Up goes to the previous visible field; Right/Down goes to the next visible field. Space/F4 opens a dropdown; while open, Up/Down changes the option, and Left/Right moves to the neighboring field. Alt+Up/Down also changes an option when the dropdown is closed; when open, Alt+arrows navigate. Enter/Shift+Enter moves forward/back; Escape closes the list; Ctrl+Enter inserts a note newline. Native Tab and modifier-assisted text editing remain available. Navigation uses a window capture handler and the actual focused control so child elements cannot accidentally change its behavior. This exact handler passed 236 arrow checks in Chromium on a fixture covering all current field types, hidden and visible frame fields, and multiple dynamically added screen cards. The installed Windows app remains a separate verification step.

Screen Service shell cache revision 2 uses network requests with no-store and removes only its own previous cache on activation. Do not alter app identity or customer data for keyboard updates.

### v11.21 contextual help

Keep working forms uncluttered: place the keyboard reference, short technical overview and developer credit in a collapsed-by-default More Info disclosure next to the Customer / Job heading. Use the existing pearl secondary-control styling, near-black typography, and a responsive two-column help panel. The disclosure is screen-only with the order workspace; it must never change keyboard navigation, order calculations or cashier output.

### Toolbar More Info and shared banker entry — Screen Service v11.22 / Sign Builder v25

Place a More Info secondary action immediately after Clear Order / Clear Layout in each utility's primary toolbar. Open a native modal dialog with the keyboard reference, brief technical overview and developer credit; close by button, Escape or clicking the backdrop. Restore focus to the More Info button. Keep help out of printed documents. Screen Service retains the approved v11.20 navigation handler exactly. Sign Builder uses the same four-arrow and Enter policy for all active canvas inputs, with modifier-assisted text editing preserved, and groups retail-sign fields in logical per-sign order. The listener is delegated to window capture and queries live fields so every template, binder side, imported layout and re-render participates. Existing storage, barcode generation, print geometry and business logic are retained.
