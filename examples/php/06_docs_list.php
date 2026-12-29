<?php
// b4n1-net example 6: list docs. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$docs = trim($client->docs());
echo substr($docs, 0, 300) . "\n";
if ($docs === '') { throw new RuntimeException('empty docs'); }
echo "OK\n";
