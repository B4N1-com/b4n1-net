using B4n1Net;
var client = new NetClient();
var s = client.Status(true).Trim();
Console.WriteLine(s.Substring(0, Math.Min(200, s.Length)));
if (string.IsNullOrEmpty(s)) throw new Exception("empty status json");
Console.WriteLine("OK");
