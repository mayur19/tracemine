// Interim process-map layout: nodes are placed in layers by their shortest
// distance from a start activity. The full layered layout (cycle removal,
// crossing minimisation, coordinate assignment) is T-1004 to T-1006.

import type { Dfg } from "./api.js";

export interface Placed { index: number; layer: number; slot: number; }

export function layerByDistance(g: Dfg): Placed[] {
  const n = g.nodes.length;
  const dist = new Array<number>(n).fill(-1);
  const out: number[][] = Array.from({ length: n }, () => []);
  for (const e of g.edges) out[e.from].push(e.to);
  const queue: number[] = [];
  g.nodes.forEach((node, i) => {
    if (node.start > 0) { dist[i] = 0; queue.push(i); }
  });
  for (let head = 0; head < queue.length; head++) {
    const u = queue[head];
    for (const v of out[u]) {
      if (dist[v] < 0) { dist[v] = dist[u] + 1; queue.push(v); }
    }
  }
  const maxLayer = Math.max(0, ...dist);
  const fill = new Map<number, number>();
  return g.nodes.map((_, i) => {
    const layer = dist[i] < 0 ? maxLayer + 1 : dist[i];
    const slot = fill.get(layer) ?? 0;
    fill.set(layer, slot + 1);
    return { index: i, layer, slot };
  });
}
