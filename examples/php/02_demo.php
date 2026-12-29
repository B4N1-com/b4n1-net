<?php
// b4n1-net example 2: run the offline demo. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$demo = trim($client->demo());
echo "demo length: " . strlen($demo) . "\n";
if ($demo === '') { throw new RuntimeException('empty demo'); }
echo "OK\n";
