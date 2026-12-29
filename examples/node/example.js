/**
 * b4n1-net: ask the engine its version and run the offline demo. No network.
 */

"use strict";

const path = require("node:path");

const { NetClient, SDK_VERSION } = require(path.join(__dirname, "../../sdks/node"));

const client = new NetClient();

const version = client.version().trim();
if (!version) throw new Error("the engine did not report a version");

const demo = client.demo();
if (!demo.trim()) throw new Error("the offline demo returned nothing");

console.log("b4n1-net SDK", SDK_VERSION, "engine", version.split(/\s+/).pop());
