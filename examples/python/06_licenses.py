"""b4n1-net example 6: read the embedded license text. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1net import NetClient

client = NetClient()
lic = client.licenses()
print("licenses length:", len(lic))
assert "proprietary" in lic.lower() or len(lic) > 0
print("OK")
