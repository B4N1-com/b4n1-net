"""b4n1-net example 5: check status. No network."""
import sys
sys.path.insert(0, "sdks/python")
from b4n1net import NetClient

client = NetClient()
status = client.status()
print(status[:200])
assert status.strip()
print("OK")
