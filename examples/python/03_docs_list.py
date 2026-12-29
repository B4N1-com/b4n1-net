"""b4n1-net example 3: list documentation sections. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1net import NetClient

client = NetClient()
docs = client.docs(list_sections=True)
print(docs[:300])
assert docs.strip()
print("OK")
