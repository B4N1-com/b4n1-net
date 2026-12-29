"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const h = client.help();
console.log("help has 'demo':", h.includes("demo"));
if (!h.includes("demo")) throw new Error("help missing demo");
console.log("OK");
