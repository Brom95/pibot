#!/usr/bin/env node
// Minimal MCP stdio client for pi-lens-mcp: launch server, initialize, call tools.
import { spawn } from "node:child_process";

const [,, tool, ...rest] = process.argv;
const cwd = process.env.LENS_CWD || process.cwd();

const server = spawn(process.execPath, ["/home/brom/.pi/agent/npm/node_modules/pi-lens/dist/mcp/server.js"], {
  cwd, stdio: ["pipe","pipe","pipe"], env: process.env
});

let buf = "";
const pending = new Map();
server.stdout.on("data", (d) => {
  buf += d.toString();
  let i;
  while ((i = buf.indexOf("\n")) >= 0) {
    const line = buf.slice(0, i).trim(); buf = buf.slice(i+1);
    if (!line) continue;
    let msg; try { msg = JSON.parse(line); } catch { continue; }
    if (msg.id !== undefined && pending.has(msg.id)) {
      pending.get(msg.id)(msg); pending.delete(msg.id);
    }
  }
});
server.stderr.on("data", () => {}); // drop server logs

let nextId = 1;
function rpc(method, params, timeoutMs = 120000) {
  return new Promise((resolve, reject) => {
    const id = nextId++;
    const t = setTimeout(() => { pending.delete(id); reject(new Error("timeout: " + method)); }, timeoutMs);
    pending.set(id, (msg) => { clearTimeout(t); resolve(msg); });
    server.stdin.write(JSON.stringify({ jsonrpc: "2.0", id, method, params }) + "\n");
  });
}
function notify(method, params) {
  server.stdin.write(JSON.stringify({ jsonrpc: "2.0", method, params }) + "\n");
}

await rpc("initialize", {
  protocolVersion: "2024-11-05",
  capabilities: {},
  clientInfo: { name: "pi-workbench-run", version: "1.0.0" }
});
notify("notifications/initialized", {});

if (tool === "list") {
  const r = await rpc("tools/list", {});
  console.log(JSON.stringify(r.result?.tools?.map(t => t.name), null, 1));
} else {
  const args = JSON.parse(rest.join("") || "{}");
  const r = await rpc("tools/call", { name: tool, arguments: args });
  console.log(JSON.stringify(r, null, 1));
}
server.kill();
process.exit(0);
