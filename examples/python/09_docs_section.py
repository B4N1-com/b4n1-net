"""b4n1-net example 9: read a docs section. No network."""
import sys
sys.path.insert(0, "sdks/python")
from b4n1net import NetClient

client = NetClient()
docs = client.docs(section="quickstart")
print("docs length:", len(docs))
assert len(docs) > 0
print("OK")
