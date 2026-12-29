using B4n1Net;
var client = new NetClient();
var h = client.Help().Trim();
if (!h.Contains("b4n1") && !h.Contains("version")) throw new Exception("help missing expected content");
Console.WriteLine("help ok, length=" + h.Length);
Console.WriteLine("OK");
