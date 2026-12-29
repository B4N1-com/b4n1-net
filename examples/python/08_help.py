"""b4n1-net example 8: print the engine help. No network."""
import sys
sys.path.insert(0, "sdks/python")
from b4n1net import NetClient

client = NetClient()
h = client.help()
print("help length:", len(h))
assert len(h) > 0
print("OK")
