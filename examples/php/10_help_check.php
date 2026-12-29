<?php
// b4n1-net example 10: help check. No network.
require __DIR__ . '/../../sdks/php/src/Client.php';
use B4n1Net\Client;

$client = new Client();
$help = trim($client->help());
if (strpos($help, 'b4n1') === false && strpos($help, 'version') === false) {
    throw new RuntimeException('help missing expected content');
}
echo "help ok, length=" . strlen($help) . "\n";
echo "OK\n";
