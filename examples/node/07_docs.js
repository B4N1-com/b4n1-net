"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const docs = client.docs("quickstart");
console.log("docs length:", docs.length);
if (!docs.trim()) throw new Error("empty docs");
console.log("OK");
