"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const s = client.status(true);
console.log("status:", s.slice(0, 120));
if (!s.trim()) throw new Error("empty status");
console.log("OK");
