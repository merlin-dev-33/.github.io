# Development log

## 2026-12-13 — R1 initial hardware milestone

- Symptoms on stock V1.0.38: green RX indication with silent speaker; intermittent late audio; short transmissions sometimes missed. Monitor toggles, TX transitions and calibration changes sometimes restored audio; cold starts did not reliably reproduce the issue.
- Hypothesis: cached speaker state and PA3 latch diverge. An alternate explanation remains RF audio DAC, routing, tone acquisition, or other timing/state problems.
- Stock image pinned; branch and code cave checked; experimental R1 package rebuilt. Added visible English firmware label, preserving numeric version.
- Offline validation: 1024 modeled control-flow cases, integrity checks. No full CPU emulation.
- Hardware: user reported successful flash and boot, custom label visible, RX functional; silent bug not reproduced in preliminary use. No quantitative before/after measurement yet.
- Freeze R1 as experimental baseline; do not stack patches until field evidence.

## Acceptance plan

- Record repeated cold boots and short/long authorized test transmissions; count failures and measure audio onset latency.
- Test matching, mismatching and disabled RX CTCSS; monitor off for mismatch tests.
- Compare internal speaker and accessories; compare stock versus R1 under controlled conditions if recovery is verified.
- Preserve original calibration, firmware and settings backup. Do not use experimental firmware for essential communications or unverified TX operation.

## Roadmap

1. R1: reliability baseline and regression test log.
2. Diagnostics: timestamped RX state, RF RSSI/noise, CTCSS decision, audio gate and GPIO latch; low-impact ring buffer.
3. UI resources: custom fonts, colors, icons, boot art, configurable display screens. Map resource formats before edits.
4. Desktop RF Studio: USB serial command protocol, tuning, RSSI sweep, waterfall visualization, diagnostics and logging. 115200 baud is a candidate starting rate; confirm on hardware. Sweep measurements are sequential, not raw wideband IQ. Investigate audio streaming and higher baud rates; raw IQ access unproven.
5. Bluetooth audio routing research: investigate supported profiles and decoded-audio paths; use conducted/shielded tests and authorized communications only. Preserve PTT safety, timeout and RF restrictions.
6. Expanded receive research: AM/airband receive and hardware limits. No unauthorized aviation transmission or frequency unlocks.
7. Longer term: reusable hardware abstraction functions, documented firmware build pipeline and modular applications.

Separate verified behavior from hypotheses in each new entry. Never publish stock or patched vendor binaries by default.
