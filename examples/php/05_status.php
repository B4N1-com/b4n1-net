<?php
// b4n1-net example 5: status. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$st = trim($client->status());
echo substr($st, 0, 200) . "\n";
if ($st === '') { throw new RuntimeException('empty status'); }
echo "OK\n";
