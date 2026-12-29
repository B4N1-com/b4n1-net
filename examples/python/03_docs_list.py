"""b4n1-net example 3: list documentation sections. No network."""
import sys
sys.path.insert(0, "sdks/python")
from b4n1net import NetClient

client = NetClient()
docs = client.docs(list_sections=True)
print(docs[:300])
assert docs.strip()
print("OK")
