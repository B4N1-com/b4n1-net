<?php

declare(strict_types=1);

// b4n1-net: ask the engine its version and run the offline demo. No network.

require __DIR__ . '/../../sdks/php/src/Client.php';

$client = new B4n1Net\Client();

$version = trim($client->version());
if ($version === '') {
    throw new RuntimeException('the engine did not report a version');
}

$demo = trim($client->demo());
if ($demo === '') {
    throw new RuntimeException('the offline demo returned nothing');
}

$engine = substr($version, (int) strrpos(' ' . $version, ' ')); // last token

echo 'b4n1-net SDK ', B4n1Net\Client::SDK_VERSION, " engine $engine\n";
