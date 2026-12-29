using B4n1Net;
var client = new NetClient();
var d = client.Docs().Trim();
Console.WriteLine(d.Substring(0, Math.Min(300, d.Length)));
if (string.IsNullOrEmpty(d)) throw new Exception("empty docs");
Console.WriteLine("OK");
