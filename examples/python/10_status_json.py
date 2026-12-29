"""b4n1-net example 10: query status in JSON. No network."""
import sys
sys.path.insert(0, "sdks/python")
from b4n1net import NetClient

client = NetClient()
st = client.status(json_output=True)
print("status:", st[:200])
assert st.strip()
print("OK")
