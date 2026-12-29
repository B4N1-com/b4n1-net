"use strict";
const path = require("node:path");
const { NetClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new NetClient();
const demo = client.demo(true);
console.log("demo:", demo.slice(0, 120));
if (!demo.trim()) throw new Error("empty demo");
console.log("OK");
