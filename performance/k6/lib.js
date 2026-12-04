import http from "k6/http";
import { check } from "k6";

export const API = (__ENV.API_URL || "http://localhost:8080").replace(/\/$/, "");
const EMAIL = __ENV.SMOKE_EMAIL || "rodrigozeballos521+fs1203f@gmail.com";
const PASSWORD = __ENV.SMOKE_PASSWORD || "Flowstate2026!";

// Umbrales comunes (SLO): errores < 1 % y p95 < 800 ms en lecturas.
export const baseThresholds = {
  http_req_failed: ["rate<0.01"],
  http_req_duration: ["p(95)<800"],
};

export function login() {
  const r = http.post(
    `${API}/api/v1/auth/login`,
    JSON.stringify({ email: EMAIL, password: PASSWORD }),
    { headers: { "Content-Type": "application/json" }, tags: { name: "login" } },
  );
  check(r, { "login 200": (x) => x.status === 200 });
  const b = r.json();
  return b.tokens ? b.tokens.access_token : b.access_token;
}

export function authHeaders(token) {
  return { headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" } };
}

// Flujo de lectura típico de un usuario: salud, notas, metas, tareas, grafo.
export function readFlow(token) {
  const h = authHeaders(token);
  const res = http.batch([
    ["GET", `${API}/healthz`, null, { tags: { name: "healthz" } }],
    ["GET", `${API}/api/v1/notes`, null, { ...h, tags: { name: "notes" } }],
    ["GET", `${API}/api/v1/goals`, null, { ...h, tags: { name: "goals" } }],
    ["GET", `${API}/api/v1/tasks`, null, { ...h, tags: { name: "tasks" } }],
    ["GET", `${API}/api/v1/graph`, null, { ...h, tags: { name: "graph" } }],
  ]);
  res.forEach((r) => check(r, { "status 200": (x) => x.status === 200 }));
}
