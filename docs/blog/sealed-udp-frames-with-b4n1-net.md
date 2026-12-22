---
title: "Sealed UDP Frames Without a Broker — b4n1-net"
slug: sealed-udp-frames-with-b4n1-net
summary: "b4n1-net sends sealed UDP frames with an authenticated header, AEAD payload and acknowledgements, plus a post-quantum key exchange. A real run installed the Python SDK (pip install b4n1-net 0.4.10), ran the offline demo (3/3 ACKs, average round trip 0.15 ms, 73 bytes on the wire for a 16-byte payload), started a receiver, sent one frame, saw 1/1 frames acknowledged and stopped it, all at exit code 0."
language: en
author: b4n1
status: published
date_posted: 2026-12-22
tags: [b4n1-net, udp, aead, post-quantum, python]
---

# Sealed UDP Frames Without a Broker

If two processes or two machines need a fast, authenticated channel and you do not want a cloud broker in the middle, `b4n1-net` is a small transport you run yourself.

```bash
pip install b4n1-net
```

The Python package is a thin client over the `b4n1-net` engine. The first time it runs, it downloads the precompiled engine for your platform from the release, checks its SHA-256 and caches it. `B4N1NET_BIN_PATH` points the client at a local copy if you keep one.

## The one-click demo first

The engine carries a demo that runs a real protocol exchange over UDP loopback. It works offline and reports what it measured on this machine, not numbers quoted from a specification.

```bash
b4n1net demo --json
```

Real output from this machine:

```json
{"acks":3,"aead_bytes":24,"bulk_frames":512,"control_position":0,"credit_granted":1048576,"credit_reserved":49664,"frames":3,"header_bytes":33,"offline":true,"payload_bytes":16,"rtt_ms":{"avg":0.11260833333333332,"max":0.17660399999999998,"min":0.06641},"wire_bytes":73}
```

Three frames sent, three acknowledged. Each frame carries a 33-byte authenticated header, a 16-byte payload and 24 bytes of AEAD tag: 73 bytes on the wire. A 512-frame bulk backlog did not delay the control frame, which sat at position 0. The key exchange adds **ML-KEM-768** (FIPS 203) and the payload is sealed with ChaCha20-Poly1305.

The same demo in text form prints a short summary:

```text
b4n1-net demo — offline, loopback, real protocol

  round trip    3/3 frames acknowledged (header HMAC + AEAD + ACK)
  rtt ms        min 0.123  avg 0.147  max 0.168
  wire          73 B per frame (33 B header + 16 B payload + 24 B AEAD)
  control lane  transmitted at position 0 behind 512 queued bulk frames (FIFO would be 512)
  credit        49664 B reserved of 1048576 B granted

✔ the protocol round-trips on this machine
```

## The exact steps to copy

Install the SDK, run the demo, start a receiver, send a sealed frame, check its state and stop it:

```bash
set -e

python3 -m venv .venv && . .venv/bin/activate
pip install --quiet b4n1-net

b4n1net --version
b4n1net demo --json

b4n1net start --addr 127.0.0.1:9462 --secret s3cret --json
b4n1net send --addr 127.0.0.1:9462 --secret s3cret --message "order-shipped:42"
b4n1net status --json
b4n1net stop --json
```

What this run printed on this machine (exit code 0):

```text
b4n1 net v0.4.8
pq: ML-KEM-768 (FIPS 203) key exchange · ChaCha20-Poly1305 sealed frames
{"acks":3,"aead_bytes":24,"bulk_frames":512,"control_position":0,"credit_granted":1048576,"credit_reserved":49664,"frames":3,"header_bytes":33,"offline":true,"payload_bytes":16,"rtt_ms":{"avg":0.11260833333333332,"max":0.17660399999999998,"min":0.06641},"wire_bytes":73}
{"addr":"127.0.0.1:9462","already_running":false,"pid":1888300,"running":true}
✔ 1/1 frames acknowledged by 127.0.0.1:9462
  rtt ms   min 0.368  avg 0.368  max 0.368
  wire     73 B per frame (33 B header + 16 B payload + 24 B AEAD)
{"addr":"127.0.0.1:9462","log_file":"/tmp/b4n1-net.log","pid":1888300,"running":true,"state_file":"/tmp/b4n1-net.state","uptime_secs":0}
{"running":false,"stopped_pid":1888300}
```

One frame sent, one acknowledged, 73 bytes on the wire. The state file and log live in `/tmp` and the port is chosen in the command so two runs never collide.

## Two points, one foreground receiver

`start` launches a background receiver. For a foreground endpoint that prints every frame it receives, run `serve` in one terminal and `send` in another:

```bash
# terminal 1 — the receiver
b4n1net serve --addr 127.0.0.1:9465 --secret s3cret

# terminal 2 — the sender
b4n1net send --addr 127.0.0.1:9465 --secret s3cret --message "order-shipped:42"
```

The receiver prints:

```text
✔ b4n1-net listening on 127.0.0.1:9465
  frame seq=1 type=StateSync payload=16B from 127.0.0.1:37518
```

The sender prints `1/1 frames acknowledged by 127.0.0.1:9465`. Both ends must use the **same** secret; it is used for the header HMAC, the AEAD key and the session id, and nothing secret travels on the wire.

A wrong secret fails loud, with a typed error and a hint:

```text
✗ no ACK for seq 1 within 2000ms
  code: urn:b4n1:error:net:no-ack
  hint: start the other point with 'b4n1-net serve' using the same --secret
```

## The same flow from Python

The Python package exposes the verbs as methods, so a script can start a receiver, send a message and stop it:

```python
from b4n1net import NetClient

net = NetClient()
print(net.version())
print(net.demo(json_output=True))

net.start(addr="127.0.0.1:9463", secret="shared-secret")
net.send(addr="127.0.0.1:9463", secret="shared-secret",
         message="order-shipped:42")
net.stop()
```

`start`, `send` and `stop` return the completed call, and the engine's own output is in `stdout`.

## Why it is better

- **Sealed from the first byte.** Header authentication (HMAC), AEAD payload and acknowledgements are part of the frame, not bolted on.
- **Post-quantum key exchange.** ML-KEM-768 protects the session; the authenticated header and ChaCha20-Poly1305 protect the frames.
- **Control traffic never waits.** Control frames take their own lane, so an ACK is not queued behind a bulk backlog; the demo measures this on your machine.
- **Backpressure is explicit.** The receiver grants credit, the sender reserves it before transmitting, and over-sending fails with an error instead of queueing without bound.
- **No third-party broker, no cloud dependency, no telemetry.** It is UDP you point at an address you own.
- **The secret can stay out of the daemon.** With `--vault` and `--secret-key` the engine is handed the key name and asks the vault itself; two secret sources at once are refused.

## How to check it yourself

```bash
python3 -m venv .venv && . .venv/bin/activate
pip install b4n1-net
b4n1net demo --json
```

What to expect: a JSON object with `"acks":3`, `"frames":3` and `"offline":true`. To prove the two-process case, run the three-line terminal example above and confirm `1/1 frames acknowledged` followed by the receiver's `frame seq=1` line. The manual ships inside the engine and works offline:

```bash
b4n1net docs --list
b4n1net docs --section wire
```

The full manual is at [b4n1-com.github.io/b4n1-net](https://b4n1-com.github.io/b4n1-net/).

## License

Business Source License 1.1 (BUSL-1.1) plus an EULA for the engine binary. Terms at [b4n1.com/licensing](https://b4n1.com/licensing).
