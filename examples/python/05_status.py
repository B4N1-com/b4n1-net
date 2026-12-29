"""b4n1-net example 5: check status. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1net import NetClient

client = NetClient()
status = client.status()
print(status[:200])
assert status.strip()
print("OK")
