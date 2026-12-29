"use strict";
const path = require("node:path");
const { NetClient, SDK_VERSION } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const v = client.version().trim();
console.log("SDK:", SDK_VERSION, "engine:", v.split(/\s+/).pop());
if (!v) throw new Error("no version");
console.log("OK");
