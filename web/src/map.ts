// Canvas rendering of the directly-follows graph.

import type { Dfg } from "./api.js";
import { layerByDistance } from "./layout.js";

const NODE_W = 150;
const NODE_H = 34;
const GAP_X = 70;
const GAP_Y = 90;

export function drawMap(canvas: HTMLCanvasElement, g: Dfg): void {
  const ratio = window.devicePixelRatio || 1;
  const rect = canvas.getBoundingClientRect();
  canvas.width = rect.width * ratio;
  canvas.height = rect.height * ratio;
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("canvas 2D context unavailable");
  ctx.scale(ratio, ratio);
  ctx.clearRect(0, 0, rect.width, rect.height);

  const placed = layerByDistance(g);
  const pos = placed.map((p) => ({
    x: 30 + p.slot * (NODE_W + GAP_X),
    y: 30 + p.layer * (NODE_H + GAP_Y),
  }));
  const maxEdge = Math.max(1, ...g.edges.map((e) => e.count));

  ctx.strokeStyle = "#8a97a6";
  for (const e of g.edges) {
    const a = pos[e.from];
    const b = pos[e.to];
    ctx.lineWidth = 1 + 5 * (e.count / maxEdge);
    ctx.beginPath();
    ctx.moveTo(a.x + NODE_W / 2, a.y + NODE_H);
    if (e.from === e.to) {
      ctx.arc(a.x + NODE_W, a.y + NODE_H / 2, 14, Math.PI / 2, -Math.PI / 2, true);
    } else {
      ctx.lineTo(b.x + NODE_W / 2, b.y);
    }
    ctx.stroke();
  }

  ctx.font = "13px system-ui, sans-serif";
  ctx.textBaseline = "middle";
  g.nodes.forEach((node, i) => {
    const { x, y } = pos[i];
    ctx.fillStyle = node.start > 0 ? "#dcebf2" : "#ffffff";
    ctx.strokeStyle = "#2f6f8f";
    ctx.lineWidth = 1.5;
    ctx.fillRect(x, y, NODE_W, NODE_H);
    ctx.strokeRect(x, y, NODE_W, NODE_H);
    ctx.fillStyle = "#1e2328";
    ctx.fillText(`${node.activity}  ${node.count.toLocaleString()}`, x + 8, y + NODE_H / 2, NODE_W - 16);
  });
}
