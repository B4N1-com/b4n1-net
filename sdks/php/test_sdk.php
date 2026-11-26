<?php

declare(strict_types=1);

// Smoke test del wrapper PHP de b4n1-net: la clase carga, declara una versión
// semver y, si hay motor para esta plataforma, el binario responde.
require_once __DIR__ . '/src/Client.php';

use B4n1Net\Client;

if (!preg_match('/^\d+\.\d+\.\d+$/', Client::SDK_VERSION)) {
    fwrite(STDERR, "SDK_VERSION no es semver: " . Client::SDK_VERSION . "\n");
    exit(1);
}

$binary = Client::resolveBinary();
if ($binary === null) {
    echo "ok (sin motor empaquetado para esta plataforma)\n";
    exit(0);
}

$version = (new Client($binary))->version();
if (strpos($version, 'b4n1 net') === false) {
    fwrite(STDERR, "version no cita el motor: $version\n");
    exit(1);
}

echo "ok $version\n";
