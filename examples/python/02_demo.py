"""b4n1-net example 2: run the offline demo. No network."""
import sys
sys.path.insert(0, "sdks/python")
from b4n1net import NetClient

client = NetClient()
demo = client.demo()
print(demo[:200])
assert demo.strip()
print("OK")
