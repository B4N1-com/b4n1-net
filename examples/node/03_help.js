"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const h = client.help();
console.log("help length:", h.length);
if (!h.trim()) throw new Error("empty help");
console.log("OK");
