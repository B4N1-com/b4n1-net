<?php
// b4n1-net example 9: status json. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$st = trim($client->status(true));
echo substr($st, 0, 200) . "\n";
if ($st === '') { throw new RuntimeException('empty status json'); }
echo "OK\n";
