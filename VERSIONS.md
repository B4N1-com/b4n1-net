# Release history — b4n1-net

The current release is **0.4.16**. Every language package on every channel
carries the same version and downloads the prebuilt engine for its platform on
first use, so nothing is compiled on the client machine.

## 0.4.16 — 2026-12-28

- `ProtocolState` now carries an optional `SealedSession` (`from_sealed` constructor, `seal_frame`/`unseal_frame`/`has_sealed`), connecting the handshake result to frame-level encryption in one step.
- Engine binaries refreshed for all seven platforms; wrappers aligned to 0.4.16.

## 0.4.15 — 2026-12-28

- Frame-level handshake helpers: `propose_frame`/`parse_propose`/`accept_frame`/`parse_accept` plus `establish_initiator`/`establish_responder` lift the hybrid handshake onto `BinaryFrame`s and turn the result into a `SealedSession` in one step.
- Engine binaries refreshed for all seven platforms; wrappers aligned to 0.4.15.

## 0.4.14 — 2026-12-28

- Sealed sessions: `SealedSession` bridges the hybrid handshake's shared key to
  the frame AEAD (ChaCha20-Poly1305), with monotonic send/receive counters
  that advance only after a successful AEAD call (replay-safe, no burned
  counters on failure).
- Engine binaries refreshed for all seven platforms; wrappers aligned to 0.4.14.

## 0.4.13 — 2026-12-28

- Hybrid post-quantum handshake in the library: ML-KEM-768 (FIPS 203) plus
  X25519, with an X25519-only fallback on its own domain.
- Session keys are erased on drop and never printed by `Debug`.
- Engine binaries refreshed for all seven platforms; wrappers aligned to 0.4.13.

## 0.4.12 — 2026-12-28

- Expanded WSS and QUIC transport coverage (handshake failures, empty-key bind,
  oversized payloads, accept/flush edge cases).
- Engine binaries refreshed for all seven platforms; wrappers aligned to 0.4.12.

## 0.4.11 — 2026-12-26

- Engine binaries for all supported platforms are now published as single
  self-contained files (no plugin folders beside them).
- Wrapper version aligned across the seven language packages.

## 0.4.10 — 2026-12-22

- Unified offline licensing (Ed25519 + ML-DSA key ring) in the SDK wrappers.
- Rebuilt engine binaries for all supported platforms.

## 0.4.7 — 2026-12-16

- Refreshed engine and Java resolver: the binary each package fetches is the
  version the package declares.
- Complete SDK version bump across the seven language packages (the C# package
  had been left behind).

## 0.4.6 — 2026-12-01

- Linux binaries rebuilt for 0.4.6 so the packaged engine matches the release.

## 0.4.5 — 2026-11-18

- Seven-language version alignment: one version number identifies the whole
  family.

## 0.4.4 — 2026-11-05

- Licensing integration (community/pro tiers) and cross-built binaries for the
  published platforms.

## 0.4.3 — 2026-10-22

- Bundled binaries refreshed to 0.4.3.

---

Versions before 0.4.3 are not listed here; the engine's own changelog in the
product documentation covers them. What a buyer needs is what changed for them,
not how the release was built.
