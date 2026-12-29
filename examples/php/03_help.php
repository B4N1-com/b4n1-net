<?php
// b4n1-net example 3: print help. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$help = trim($client->help());
echo substr($help, 0, 300) . "\n";
if ($help === '') { throw new RuntimeException('empty help'); }
echo "OK\n";
