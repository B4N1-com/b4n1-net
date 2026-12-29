"""b4n1-net example 4: print help. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1net import NetClient

client = NetClient()
help_text = client.help()
print(help_text[:300])
assert help_text.strip()
print("OK")
