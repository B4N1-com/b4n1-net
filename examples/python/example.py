"""b4n1-net: ask the engine its version and run the offline demo. No network."""

import b4n1net
from b4n1net import NetClient

client = NetClient()
version = client.version()
assert version.strip(), "the engine did not report a version"

demo = client.demo()
assert demo.strip(), "the offline demo returned nothing"

print("b4n1-net SDK", b4n1net.SDK_VERSION, "engine", version.strip().split()[-1])
