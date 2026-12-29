"""b4n1-net example 1: ask the engine its version. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1net import NetClient

client = NetClient()
print("version:", client.version())
assert client.version().strip()
print("OK")
