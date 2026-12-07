import { Given, When, Then } from "@badeball/cypress-cucumber-preprocessor";

const api = () => Cypress.env("API_URL") as string;
let token = "";
let last: Cypress.Response<any>;
let goalId = "";

Given("que tengo una sesión de la cuenta de prueba en la API", () => {
  const refreshToken = Cypress.env("SMOKE_REFRESH_TOKEN");
  if (!refreshToken) throw new Error("Configura CYPRESS_SMOKE_REFRESH_TOKEN con una sesión ya verificada.");
  cy.request({
    method: "POST",
    url: `${api()}/api/v1/auth/refresh`,
    body: { refresh_token: refreshToken },
    log: false,
  }).then((r) => {
    expect(r.status).to.eq(200);
    token = r.body.access_token;
    expect(Boolean(token), "access token recibido").to.eq(true);
  });
});

When("consulto GET {string}", (path: string) => {
  cy.request({ url: `${api()}${path}`, failOnStatusCode: false }).then((r) => (last = r));
});
When("consulto GET {string} sin token", (path: string) => {
  cy.request({ url: `${api()}${path}`, failOnStatusCode: false }).then((r) => (last = r));
});
When("consulto GET {string} con token", (path: string) => {
  cy.request({
    url: `${api()}${path}`,
    headers: { Authorization: `Bearer ${token}` },
    failOnStatusCode: false,
  }).then((r) => (last = r));
});
When("creo una meta {string} con objetivo {int}", (title: string, target: number) => {
  cy.request({
    method: "POST",
    url: `${api()}/api/v1/goals`,
    headers: { Authorization: `Bearer ${token}` },
    body: { title, target, unit: "pts" },
  }).then((r) => {
    expect(r.status).to.be.oneOf([200, 201]);
    goalId = r.body.id ?? r.body.data?.id;
  });
});
When("registro progreso de {int} en la meta", (amount: number) => {
  cy.request({
    method: "POST",
    url: `${api()}/api/v1/goals/${goalId}/progress`,
    headers: { Authorization: `Bearer ${token}` },
    body: { amount },
  }).then((r) => (last = r));
});

Then("el código de respuesta es {int}", (code: number) => expect(last.status).to.eq(code));
Then("la meta tiene progreso {int}", (n: number) => {
  expect((last.body.current ?? last.body.data?.current)).to.eq(n);
});

import { After } from "@badeball/cypress-cucumber-preprocessor";

After(() => {
  if (goalId && token) {
    cy.request({
      method: "DELETE",
      url: `${api()}/api/v1/goals/${goalId}`,
      headers: { Authorization: `Bearer ${token}` },
      failOnStatusCode: false,
    });
    goalId = "";
  }
});