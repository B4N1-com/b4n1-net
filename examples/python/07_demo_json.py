"""b4n1-net example 7: run the offline demo in JSON mode. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1net import NetClient

client = NetClient()
demo = client.demo(json_output=True)
print("demo:", demo[:200])
assert demo.strip()
print("OK")
