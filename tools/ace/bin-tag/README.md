# Bin Tag · v1.9.1 (initial deployment candidate)

<img src="bin-tag-icon.png" alt="Bin Tag icon" width="88">

Portable Windows x64 Zebra label utility, with Standard, Hotsheet, Image and Notes modes.

- [Download Bin_Tag.exe](Bin_Tag.exe)
- [Setup and rebuild guide](source/README.txt)
- [SHA-256 checksum](SHA256SUMS.txt)
- [Source](source/)

Requires Microsoft Edge and a network-connected Zebra ZPL printer. Default stock:
50 × 29 mm, 203 DPI. No installation or separately installed print service.
Enter the printer IPv4 address in Settings, test the connection, save settings,
then print one sample. Printer, raster and label data remain local.

This candidate is staged on a separate branch; the public Store Tools portal has
not been changed. The Windows binary is unsigned. Verify a physical print and
shutdown on a Windows workstation before public rollout.

v1.9.1: corrected native Explorer icon resources to include traditional 32-bit
DIB frames (16–128 px) and 256 px PNG, with correct color-plane metadata.
If Explorer has cached the previous icon, save the new executable under a
different filename.
