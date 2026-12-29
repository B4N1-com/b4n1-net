# Examples — b4n1-net

Sovereign transport: sealed frames (HMAC header + AEAD payload + ACK) over UDP.
Every example runs offline, on loopback.

## 1. Measured round trip, no setup

```bash
b4n1-net demo
```

It prints the real numbers for this machine: frames ACKed, round-trip time,
bytes per frame and control-frame position behind a backlog.

## 2. Two endpoints by hand

```bash
export B4N1_NET_SECRET="$(openssl rand -hex 32)"

b4n1-net serve --addr 127.0.0.1:9460 &
b4n1-net send  --addr 127.0.0.1:9460 --message "hello" --json
b4n1-net stop
```

The secret travels through the environment: never in `argv`, where
`/proc/<pid>/cmdline` would expose it.

## 3. From a wrapper (Node)

```js
const { NetClient } = require('b4n1-net');

const client = new NetClient();        // bundled engine for this platform
console.log(client.version());
console.log(client.demo(true));        // JSON demo
```

## 4. From a wrapper (Ruby)

```ruby
require "b4n1net"

client = B4n1Net::Client.new
puts client.version
puts client.demo
```

## 5. Manual, offline, from the binary

```bash
b4n1-net docs --list
b4n1-net docs --section quickstart
```
