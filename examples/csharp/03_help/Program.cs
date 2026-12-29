using B4n1Net;
var client = new NetClient();
var h = client.Help().Trim();
Console.WriteLine(h.Substring(0, Math.Min(300, h.Length)));
if (string.IsNullOrEmpty(h)) throw new Exception("empty help");
Console.WriteLine("OK");
