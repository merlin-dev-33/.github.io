STORE TOOLS — BIN TAG NATIVE v1.9.1

Windows 10/11 x64. Microsoft Edge required for the app window.
No installer, administrator access, printer driver, or separately installed print service is required.
Double-click Bin_Tag.exe. On first launch enter the Zebra printer IPv4 address,
click Test connection (no label prints), and Save settings. Load sample and print one.
The default stock is 50 × 29 mm / 400 × 232 dots at 8 dots/mm.

This is a portable Go Windows executable containing the existing HTML UI and a
native TCP backend. It opens the UI in a dedicated Microsoft Edge app-mode window,
not a WebView2 control. The local HTTP listener is restricted to 127.0.0.1, uses
a random session token and validates origin, dimensions, copy count and raster
length. The only printer commands emitted are the raster ZPL job format.
The selected IP and settings are stored under %LOCALAPPDATA%\StoreTools\BinTag.
A job "sent" means the socket accepted the bytes; it is not printer-status confirmation.
If a send is interrupted, check the printer before reprinting.
No printer reset, network configuration, or persistent settings-save command is emitted.
Print-width and length commands are part of each label job and may remain active
until another job changes them. Confirm with a single test on the shared printer.
For source rebuild:
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o Bin_Tag.exe .

Barcode selection: a nonempty UPC/GTIN takes priority (UPC-A for 11/12 digits,
EAN-13 for 13 digits); an empty UPC generates Code 128 from the SKU, preserving
leading zeros and letters. Invalid nonempty UPCs block printing instead of
falling back silently. Previous barcode-source overrides are ignored.

v1.6: Standard and Hotsheet templates, each with separate saved layout.
Standard SKU-only Code 128 barcodes are centered in their barcode area.
The Hotsheet has a centered price, underlined cents, full-width description,
optional thermal halftone background, boxed code and footer flag. Boxed code
and footer flag are manually entered because their Eagle field meanings are
not confirmed. Hotsheet UPC/GTIN values are padded to 14 digits and encoded
as Code 128; when UPC is blank, SKU is used instead. Test a physical print
and scan with Eagle before using the new template in production.

Launch and shutdown: HTTP readiness check before opening Edge. The backend
tracks its own native app window (identified by a per-session port in its
title), including while minimized. If the window disappears for two seconds,
the backend exits; a page-close hint (four seconds) and heartbeat timeout
(two minutes) are fallbacks if the native window cannot be identified.
A reload does not stop a tracked app. An abandoned startup times out after
two minutes. Logs: %LOCALAPPDATA%\StoreTools\BinTag\launch.log.
A previously running older version must be closed in Task Manager before
replacing it. Printer settings and calibration are preserved.


v1.7 Image tab: drop a local image, browse, or paste an image from the
clipboard. Supported formats depend on Edge's image decoder; common PNG,
JPEG, WebP, GIF, BMP, SVG and AVIF files are supported. Input limit 50 MB.
Print as a still black-and-white graphic with fit, crop, stretch, quarter-turn
rotation, adjustable margin, darkness, inversion, and photo dithering or sharp
threshold. Transparent areas composite onto white. The preview is the exact
one-bit raster sent through the unchanged direct ZPL backend. Artwork is
session-local; switching tabs preserves the current image and item fields.
The printer's physical resolution limits photographic detail.


v1.8 Notes tab: type a short message, including explicit line breaks, and
print it without SKU, price, or barcode fields. The preview automatically
wraps and fits the note, vertically centers the text, and uses adjustable
horizontal alignment, regular/bold/condensed type, margin and optional
border. Notes remain in memory when switching tabs, but are not saved
between launches. Ctrl+Enter prints using the same exact raster ZPL path.
Overlong notes and content clipped by calibration offsets are blocked.

v1.9.1 — first deployment candidate. Uses the approved Pearl Crimson v0.5
screen design (tools/ace/design/README.md in Store Tools) with canonical CSS
embedded in index.html. The actual printed raster and label modes are unchanged.
The Windows executable includes the new multi-size thermal-printer icon and
file/product version metadata. More Info explains setup and keyboard shortcuts.
The application retains the native Edge-managed title bar.
The release is staged separately from the live Store Tools launcher.

Build: run build.ps1 with Go 1.23+ installed, or use the cross-build command
above. The prebuilt resource_windows_amd64.syso automatically embeds the icon
and metadata; no resource compiler is required. To regenerate the artwork
and resources, run assets/generate_icon.py (requires Pillow), followed by
assets/build_resources.py (standard library only). Windows x64 only.
This application is not digitally code-signed; Windows may show a warning.

Icon compatibility revision: Windows Explorer receives traditional 32-bit DIB
frames with AND masks from 16–128 px and a 256 px PNG frame. If Explorer
shows a cached older icon, download with a new filename.
