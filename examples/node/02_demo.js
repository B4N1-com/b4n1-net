"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const demo = client.demo();
console.log("demo length:", demo.length);
if (!demo.trim()) throw new Error("empty demo");
console.log("OK");
