<?php
// b4n1-net example 1: ask the engine its version. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$version = trim($client->version());
echo "version: {$version}\n";
if ($version === '') { throw new RuntimeException('no version'); }
echo "OK\n";
