using B4n1Net;
var client = new NetClient();
var d = client.Demo(true).Trim();
Console.WriteLine(d.Substring(0, Math.Min(200, d.Length)));
if (string.IsNullOrEmpty(d)) throw new Exception("empty demo json");
Console.WriteLine("OK");
