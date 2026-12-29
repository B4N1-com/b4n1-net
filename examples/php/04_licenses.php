<?php
// b4n1-net example 4: print licenses. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$lic = trim($client->licenses());
echo substr($lic, 0, 200) . "\n";
if ($lic === '') { throw new RuntimeException('empty licenses'); }
echo "OK\n";
