// Application shell: navigation between views and initial data load.

import { api, ApiError } from "./api.js";
import { drawMap } from "./map.js";

function $(id: string): HTMLElement {
  const el = document.getElementById(id);
  if (!el) throw new Error(`missing element #${id}`);
  return el;
}

function showError(err: unknown): void {
  const el = $("error");
  el.classList.remove("hidden");
  const prefix = err instanceof ApiError ? "Server: " : "";
  el.textContent = prefix + (err instanceof Error ? err.message : String(err));
}

function switchView(name: string): void {
  document.querySelectorAll<HTMLElement>(".view").forEach((v) => v.classList.toggle("hidden", v.id !== name));
  document.querySelectorAll<HTMLButtonElement>("nav button").forEach((b) => b.classList.toggle("active", b.dataset.view === name));
}

async function loadVariants(): Promise<void> {
  const rows = await api.variants(200);
  const body = document.querySelector("#variant-table tbody");
  if (!body) return;
  body.replaceChildren(
    ...rows.map((v, i) => {
      const tr = document.createElement("tr");
      const acts = document.createElement("td");
      acts.className = "acts";
      acts.append(...v.activities.map((a) => Object.assign(document.createElement("span"), { textContent: a })));
      tr.append(
        Object.assign(document.createElement("td"), { textContent: String(i + 1) }),
        Object.assign(document.createElement("td"), { textContent: v.cases.toLocaleString() }),
        acts,
      );
      return tr;
    }),
  );
}

async function start(): Promise<void> {
  document.querySelectorAll<HTMLButtonElement>("nav button").forEach((b) => {
    b.addEventListener("click", () => {
      if (!b.dataset.view) return;
      switchView(b.dataset.view);
      if (b.dataset.view === "variants") loadVariants().catch(showError);
    });
  });
  const summary = await api.summary();
  $("summary").textContent = `${summary.cases.toLocaleString()} cases · ${summary.events.toLocaleString()} events · ${summary.activities} activities`;
  const graph = await api.dfg();
  const canvas = $("dfg") as HTMLCanvasElement;
  drawMap(canvas, graph);
  window.addEventListener("resize", () => drawMap(canvas, graph));
}

start().catch(showError);
