<?php
// b4n1-net example 8: docs section. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$sec = trim($client->docs('quickstart'));
echo substr($sec, 0, 200) . "\n";
if ($sec === '') { throw new RuntimeException('empty section'); }
echo "OK\n";
