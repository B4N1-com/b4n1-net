using B4n1Net;

var client = new NetClient();
var version = client.Version();
if (string.IsNullOrWhiteSpace(version))
{
    throw new System.Exception("the installed engine answered an empty version");
}
System.Console.WriteLine("ok");
