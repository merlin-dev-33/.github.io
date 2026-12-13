# TD-H9 firmware development — RX Recovery R1

Independent, experimental stock-derived firmware research. No vendor firmware binaries, personal radio configuration, workplace frequencies, or third-party updater executables are distributed here.

## Baseline: 2026-12-13

Base: TD-H9 main V1.0.38, marked R1. The English Radio Info labels read `RX-R1 FW Ver:` / `RX-R1 FW Ver` while the numerical version remains unchanged.

The stock speaker arbiter at CPU 0x01E5234C caches commanded speaker state at RAM 0x11B4D. Its conditional early return at 0x01E5235E may skip a needed hardware write if the cache and GPIO output latch disagree. R1 redirects that branch to a 44-byte routine in verified erased padding at 0x01EA78F0. When the cached state matches an ON request from source 11, the stub reads GPIO bank 0x001E5000 bit 3 and calls the original writer at 0x01E52328 if the latch is clear. Other requests retain stock behavior. This reads commanded state, not acoustic output.

47 executable byte differences, 16 label byte differences. No intended TX, tone, frequency-limit or calibration changes. Stock boot region unchanged. The actual root cause remains a hypothesis.

## Reproduction

Obtain the exact vendor stock image separately. Python 3, standard library only.

```sh
python inspect_stock.py TD-H9-V1.0.38.fw
python test_stub.py
python build_patch.py TD-H9-V1.0.38.fw TD-H9-V1.0.38-RX-R1-MARKED.fw
```

The builder pins the original image and app SHA-256 and refuses to overwrite output. Verify output against build_report.json. This is experimental firmware: risk of bricking, unexpected behavior, or failed recovery. Keep stock and device configuration backups; a vendor image is not a backup of radio-specific calibration or configuration. Do not use experimental firmware for essential communications. Use compliant equipment and authorized test conditions. Do not force an updater rejection.

## Validation

Original offline report: 1,024 modeled instruction cases passed (2 repair cases), package/flash/app CRC and app MD5 checks passed. The interpreter is not a full CPU emulator. Original build report predates the hardware test.

Subsequent user-reported hardware observations: updater accepted marked R1, radio booted, Radio Info showed the custom marker, normal reception worked, and the previously intermittent silent reception could not be reproduced in initial bench use. This is not proof of a permanent fix. RX latency, tone rejection, long-run behavior, real-world reception, TX compliance and recovery are not yet verified.

See DEVELOPMENT.md for the running log and roadmap.

## Research references

- https://github.com/melidosian/h9toolbox/blob/main/firmware-research/TD-H9-HANDBOOK.md
- https://github.com/melidosian/h9toolbox/blob/main/firmware-research/h9-firmware-research/evidence/stock/main-audio-gate-arbiter.md
- https://github.com/melidosian/h9toolbox/blob/main/firmware-research/h9-firmware-research/evidence/stock/main-speaker-gate.md
- https://github.com/melidosian/h9toolbox/blob/main/firmware-research/h9-firmware-research/evidence/stock/audio-gate-control.asm
- https://github.com/quarkslab/ghidra-jieli/tree/main/data/languages

These are independent community projects, not endorsements or claims of authorship.
