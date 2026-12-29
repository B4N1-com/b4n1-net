"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const s = client.status();
console.log("status:", s.slice(0, 80));
if (!s.trim()) throw new Error("empty status");
console.log("OK");
