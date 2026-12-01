// Thin client for the Tracemine HTTP API. Every response uses the envelope
// {ok, data} or {ok: false, error, task}.

export interface DfgNode { activity: string; count: number; start: number; end: number; }
export interface DfgEdge { from: number; to: number; count: number; totalMs: number; minMs: number; maxMs: number; }
export interface Dfg { nodes: DfgNode[]; edges: DfgEdge[]; cases: number; }
export interface Variant { activities: string[]; cases: number; }
export interface LogSummary { cases: number; events: number; activities: number; resources: number; }

interface Envelope<T> { ok: boolean; data?: T; error?: string; task?: string; }

export class ApiError extends Error {
  constructor(message: string, readonly task?: string) { super(message); }
}

async function get<T>(path: string): Promise<T> {
  const res = await fetch(path);
  let body: Envelope<T>;
  try {
    body = (await res.json()) as Envelope<T>;
  } catch {
    throw new ApiError(`${path}: server returned ${res.status} without JSON`);
  }
  if (!body.ok || body.data === undefined) {
    throw new ApiError(body.error ?? `${path}: request failed`, body.task);
  }
  return body.data;
}

export const api = {
  summary: () => get<LogSummary>("/api/log"),
  dfg: () => get<Dfg>("/api/dfg"),
  variants: (limit = 100) => get<Variant[]>(`/api/variants?limit=${limit}`),
};
