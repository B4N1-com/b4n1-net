using B4n1Net;
var client = new NetClient();
var v = client.Version().Trim();
Console.WriteLine("version: " + v);
if (string.IsNullOrEmpty(v)) throw new Exception("no version");
Console.WriteLine("OK");
