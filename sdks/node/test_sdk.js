'use strict';

// Smoke test del wrapper Node de b4n1-net: el módulo carga, declara una
// versión semver y, si hay motor para esta plataforma, el binario responde.
const assert = require('node:assert');
const { NetClient, getBinary, SDK_VERSION } = require('./index.js');

assert.match(SDK_VERSION, /^\d+\.\d+\.\d+$/, 'SDK_VERSION debe ser semver');
assert.strictEqual(typeof NetClient, 'function', 'NetClient debe exportarse');

const binary = getBinary();
if (!binary) {
  console.log('ok (sin motor empaquetado para esta plataforma)');
  process.exit(0);
}

const version = new NetClient(binary).version();
assert.match(version, /b4n1 net v?\d+\.\d+\.\d+/, 'version debe citar el motor');
console.log(`ok ${version}`);
