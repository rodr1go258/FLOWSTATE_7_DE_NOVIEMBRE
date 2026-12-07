import { After, Before, Given, When, Then } from "@badeball/cypress-cucumber-preprocessor";

// Pasos de la suite ampliada de API. Estado propio, independiente de api.steps.ts.
const api = () => Cypress.env("API_URL") as string;
type Ctx = Record<string, string>;
let ctx: Ctx = {};
let token = "";
let last: Cypress.Response<any>;

Before(() => {
  ctx = { ts: String(Date.now()), largo: "x".repeat(201) };
  token = "";
});

// Sustituye {{nombre}} por valores del contexto (ts, email, nota, meta, ...).
const fill = (s: string) => s.replace(/\{\{(\w+)\}\}/g, (_m, k: string) => ctx[k] ?? "");
const get = (obj: any, path: string) => path.split(".").reduce((o, k) => (o == null ? o : o[k]), obj);

function send(
  method: string,
  path: string,
  auth: "si" | "no" | "invalido",
  body?: string,
) {
  const headers: Record<string, string> = {};
  if (auth === "si") headers.Authorization = `Bearer ${token}`;
  if (auth === "invalido") headers.Authorization = "Bearer token.invalido.123";
  return cy
    .request({
      method,
      url: `${api()}${fill(path)}`,
      headers,
      body: body ? JSON.parse(fill(body)) : undefined,
      failOnStatusCode: false,
    })
    .then((r) => {
      last = r;
    });
}

// ---------- Sesión ----------
Given("que inicio sesión en la API con la cuenta de prueba", () => {
  ctx.password = Cypress.env("SMOKE_PASSWORD");
  ctx.refresh = Cypress.env("SMOKE_REFRESH_TOKEN");
  if (!ctx.refresh) throw new Error("Configura CYPRESS_SMOKE_REFRESH_TOKEN con una sesión ya verificada.");
  cy.request({
    method: "POST",
    url: `${api()}/api/v1/auth/refresh`,
    body: { refresh_token: ctx.refresh },
    log: false,
  }).then((r) => {
    token = r.body.access_token;
    return cy.request({
      url: `${api()}/api/v1/auth/me`,
      headers: { Authorization: `Bearer ${token}` },
      log: false,
    });
  }).then((r) => {
    ctx.email = r.body.email;
    ctx.userId = r.body.id;
  });
});

// ---------- Datos previos ----------
function createEntity(path: string, body: object, key: string) {
  return cy
    .request({
      method: "POST",
      url: `${api()}${path}`,
      headers: { Authorization: `Bearer ${token}` },
      body,
    })
    .then((r) => {
      expect(r.status).to.be.oneOf([200, 201]);
      ctx[key] = r.body.id;
    });
}

Given("que existe una nota llamada {string}", (title: string) =>
  createEntity("/api/v1/notes", { title: fill(title), content: "Contenido inicial" }, "nota"));
Given("que existe una nota con el contenido {string}", (content: string) =>
  createEntity("/api/v1/notes", { title: `Nota wikilink ${ctx.ts}`, content }, "nota"));
Given("que existe un equipo llamado {string}", (name: string) =>
  createEntity("/api/v1/teams", { name: fill(name), description: "Equipo previo" }, "equipo"));
Given("que existe una meta con objetivo {int}", (target: number) =>
  createEntity("/api/v1/goals", { title: `Meta previa ${ctx.ts}`, target, unit: "u" }, "meta"));
Given("que existe una tarea llamada {string}", (title: string) =>
  createEntity("/api/v1/tasks", { title: fill(title) }, "tarea"));
Given("la tarea cambia al estado {string}", (status: string) => {
  cy.request({
    method: "PATCH",
    url: `${api()}/api/v1/tasks/${ctx.tarea}`,
    headers: { Authorization: `Bearer ${token}` },
    body: { status },
  }).then((r) => expect(r.status).to.eq(200));
});

// ---------- Acciones ----------
When("hago GET {string} con sesión", (p: string) => send("GET", p, "si"));
When("hago GET {string} sin sesión", (p: string) => send("GET", p, "no"));
When("hago GET {string} con un token inválido", (p: string) => send("GET", p, "invalido"));
When("hago DELETE {string} con sesión", (p: string) => send("DELETE", p, "si"));
When("hago POST {string} con sesión y cuerpo:", (p: string, body: string) => send("POST", p, "si", body));
When("hago POST {string} sin sesión y cuerpo:", (p: string, body: string) => send("POST", p, "no", body));
When("hago PATCH {string} con sesión y cuerpo:", (p: string, body: string) => send("PATCH", p, "si", body));

// ---------- Verificaciones ----------
Then("la respuesta tiene código {int}", (code: number) => {
  expect(last.status, `cuerpo: ${JSON.stringify(last.body)}`).to.eq(code);
});
Then("la respuesta tiene un código 2xx", () => {
  expect(last.status, `cuerpo: ${JSON.stringify(last.body)}`).to.be.within(200, 299);
});
Then("el campo {string} de la respuesta es {string}", (field: string, expected: string) => {
  expect(String(get(last.body, field))).to.eq(fill(expected));
});
Then("el campo {string} de la respuesta existe", (field: string) => {
  expect(get(last.body, field), field).to.exist;
});
Then("el campo {string} de la respuesta es un UUID", (field: string) => {
  expect(String(get(last.body, field))).to.match(/^[0-9a-f-]{36}$/i);
});
Then("el campo {string} de la respuesta es una lista", (field: string) => {
  expect(Array.isArray(get(last.body, field)), field).to.eq(true);
});
Then("guardo el campo {string} de la respuesta como {string}", (field: string, name: string) => {
  ctx[name] = String(get(last.body, field));
});
Then("la lista contiene exactamente {int} elementos donde {string} es {string}",
  (n: number, field: string, value: string) => {
    expect(Array.isArray(last.body), "la respuesta debe ser una lista").to.eq(true);
    const found = (last.body as any[]).filter((e) => String(e[field]) === fill(value));
    expect(found.length).to.eq(n);
  });

// ---------- Limpieza (mejor esfuerzo) ----------
After(() => {
  if (!token) return;
  const del = (path: string) =>
    cy.request({
      method: "DELETE",
      url: `${api()}${path}`,
      headers: { Authorization: `Bearer ${token}` },
      failOnStatusCode: false,
    });
  if (ctx.tarea) del(`/api/v1/tasks/${ctx.tarea}`);
  if (ctx.meta) del(`/api/v1/goals/${ctx.meta}`);
  if (ctx.nota) del(`/api/v1/notes/${ctx.nota}`);
});
