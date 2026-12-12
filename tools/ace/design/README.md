# Pearl Crimson v0.5 — Retail Tools

Approved aesthetic reference for the Ace retail utilities. Refined Aero with modern minimalism: satin crimson, pearl-white surfaces, ice-blue surroundings, restrained bevels and layered shadows. No white outlines on headings.

## Rules

- Use the original approved dimensional PNG app icons with transparent corners.
- Primary actions: crimson lacquer gradient, dark border, subtle top highlight, white lettering with dark text shadow.
- Secondary and download actions: pearl-white to silver gradient, graphite or crimson lettering, 8 px control radius.
- Panels: 15 px corner radius, restrained surface gradient, fine border, contact and ambient shadows.
- Readability first: near-black titles (#101419), graphite body text (#111820), and dark supporting text (#252e38) on pearl/ice. No decorative text shadows or outlines on light surfaces. Prefer 13–16 px for working labels and supporting copy, 700 weight for controls, and 750–800 for headings. Reserve crimson for accents, selected states and primary actions. Preserve all printed typography and geometry.
- Typography: Segoe UI / system sans-serif. Preserve document typefaces and print geometry.
- Preserve disabled, destructive, selected and focus states. Use reduced-motion support.
- Embed the canonical stylesheet into every distributable HTML tool; use screen-only adapters for existing selectors. Never make standalone tools depend on a remote CSS file.
- Keep the actual printed signage, SKU sheets, barcodes, order forms, pricing tables and their original print rules unchanged. The interface is themed, not the printed document.
- Do not alter business logic, pricing data, app IDs, or storage keys during design updates.

Canonical stylesheet: [pearl-crimson-v0.5.css](pearl-crimson-v0.5.css). The launcher and two existing Ace applications embed the same approved rules with local screen-only adapters.

## Ace logo treatment

Use the original logo silhouette with the [crimson satin](ace-logo-crimson.svg) treatment on light backgrounds, and [pearl relief](ace-logo-pearl.svg) on dark rails. These are screen-only variants derived from the existing embedded artwork. Embed them as SVG data URLs in standalone tools. Preserve the original logos in print and in fixed preprinted-stock/template artwork. Do not alter the logo's shape, proportions, or placement.

## Consolidated sign tools

Sign Builder includes the original 12-card SKU Wall mode, duplex cashier binder, large/medium/small signs and preprinted-stock support. The retired standalone SKU Wall v8 is available in repository history. New installations should use Sign Builder. On first use, a saved standalone SKU Wall layout is imported from the same browser origin only when no existing Sign Builder layout or embedded snapshot exists. The legacy storage entry is retained; existing Sign Builder layouts are never overwritten.

## Installed desktop title bars

Use the Window Controls Overlay manifest display override with standalone fallback. Extend the canonical satin crimson material into the title-bar area only in overlay display mode; keep the draggable icon/name within the `titlebar-area-*` safe rectangle and leave native controls to the browser. Offset sticky toolbars below the title bar. Hide the custom chrome in regular tabs and in print; preserve application IDs, start URLs and scopes. Browser-controlled buttons and their backgrounds can differ from the custom gradient. Existing installations may need to enable the overlay or reinstall to refresh their manifest.

## Desktop icon revisions

Chrome treats installed app icon URLs as immutable for update detection. When changing icon artwork, publish it at a new versioned filename and update the manifest, installation dialog, and launcher card references together. Keep app IDs, scopes and start URLs stable. Leave previous icon assets available for older cached pages. Existing installations may require accepting the app icon update or uninstalling/reinstalling without clearing site data.
