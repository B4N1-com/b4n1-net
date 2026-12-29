<?php
// b4n1-net example 7: demo as json. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$demo = trim($client->demo(true));
echo substr($demo, 0, 200) . "\n";
if ($demo === '') { throw new RuntimeException('empty demo json'); }
echo "OK\n";
