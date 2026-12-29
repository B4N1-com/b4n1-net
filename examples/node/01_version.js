"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const v = client.version().trim();
console.log("version:", v);
if (!v) throw new Error("no version");
console.log("OK");
