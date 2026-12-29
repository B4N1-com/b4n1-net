"""b4n1-net example 10: query status in JSON. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1net import NetClient

client = NetClient()
st = client.status(json_output=True)
print("status:", st[:200])
assert st.strip()
print("OK")
