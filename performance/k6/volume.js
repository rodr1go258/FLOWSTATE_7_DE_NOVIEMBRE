// Volumen: inserta 500 notas y 200 tareas, luego mide listados y grafo con ese volumen.
import http from "k6/http";
import { check } from "k6";
import { API, authHeaders, login } from "./lib.js";

export const options = {
  scenarios: {
    seed: { executor: "shared-iterations", vus: 5, iterations: 500, maxDuration: "10m", exec: "seed" },
    read: { executor: "constant-vus", vus: 10, duration: "30s", startTime: "10s", exec: "read" },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    "http_req_duration{name:list-notes}": ["p(95)<1500"],
    "http_req_duration{name:graph-volume}": ["p(95)<3000"],
  },
};
export function setup() { return { token: login() }; }
export  function seed (d) {
  const h = authHeaders(d.token);
  const n = http.post(`${API}/api/v1/notes`,
    JSON.stringify({ title: `Volumen ${__VU}-${__ITER}`, content: "Texto con [[enlace]] " + "x".repeat(500) }), h);
  check(n, { "nota creada": (r) => r.status === 201 });
  if (__ITER % 5 === 0) {
    
    http.post(`${API}/api/v1/tasks`, JSON.stringify({ title: `Tarea volumen ${__VU}-${__ITER}` }), h);
  }

}
export function read(d) {
  const h = authHeaders(d.token);
  const l = http.get(`${API}/api/v1/notes`, { ...h, tags: { name: "list-notes" } });
  check(l, { "listado 200": (r) => r.status === 200 });
  const g = http.get(`${API}/api/v1/graph`, { ...h, tags: { name: "graph-volume" } });
  check(g, { "grafo 200": (r) => r.status === 200 });
}
// Limpieza: borra las notas "Volumen *" creadas (la API no tiene borrado masivo).
export function teardown(d) {
  const h = authHeaders(d.token);
  const list = http.get(`${API}/api/v1/notes`, h).json();
  (Array.isArray(list) ? list : list.data || [])
    .filter((x) => String(x.title).startsWith("Volumen "))
    .forEach((x) => http.del(`${API}/api/v1/notes/${x.id}`, null, h));
}
