using B4n1Net;
var client = new NetClient();
var l = client.Licenses().Trim();
Console.WriteLine(l.Substring(0, Math.Min(200, l.Length)));
if (string.IsNullOrEmpty(l)) throw new Exception("empty licenses");
Console.WriteLine("OK");
