// run.js reads a mermaid flowchart and lays it out with the original dagre engine,
// printing node stands and edge pairs as JSON so the Go view can paint and measure it.
const fs = require("fs");
const dagre = require("dagre");

const src = fs.readFileSync(process.argv[2], "utf8");
const labels = {};
const edges = [];
const order = [];
for (const line of src.split("\n")) {
  const m = line.match(/^\s*([A-Za-z0-9_]+)\s*(-->|-..>)\s*(\|[^|]*\|)?\s*([A-Za-z0-9_]+)\s*(\["([^"]*)"\]|\[(.*)\]|\{(.*)\})?\s*$/);
  if (!m) continue;
  const a = m[1], b = m[4];
  for (const id of [a, b]) {
    if (!order.includes(id)) order.push(id);
  }
  const lab = m[6] !== undefined ? m[6] : (m[7] !== undefined ? m[7] : (m[8] !== undefined ? m[8] : null));
  if (lab) labels[b] = lab;
  edges.push([a, b]);
}
const g = new dagre.graphlib.Graph();
g.setGraph({ rankdir: "TB", ranksep: 72, nodesep: 60 });
g.setDefaultEdgeLabel(() => ({}));
for (const id of order) {
  const lab = labels[id] || id;
  g.setNode(id, { width: 9 * lab.length + 30, height: 70 });
}
for (const [a, b] of edges) g.setEdge(a, b);
dagre.layout(g);
const nodes = order.map((id) => { const n = g.node(id); return { id, x: n.x, y: n.y, w: n.width, h: n.height }; });
console.log(JSON.stringify({ nodes, edges }));
