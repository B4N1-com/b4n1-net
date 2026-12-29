"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const lic = client.licenses();
console.log("licenses length:", lic.length);
if (!lic.trim()) throw new Error("empty licenses");
console.log("OK");
