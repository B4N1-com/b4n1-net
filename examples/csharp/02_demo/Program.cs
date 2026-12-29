using B4n1Net;
var client = new NetClient();
var d = client.Demo().Trim();
Console.WriteLine("demo length: " + d.Length);
if (string.IsNullOrEmpty(d)) throw new Exception("empty demo");
Console.WriteLine("OK");
