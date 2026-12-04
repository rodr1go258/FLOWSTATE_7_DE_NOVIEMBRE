import { Given, When, Then } from "@badeball/cypress-cucumber-preprocessor";

const api = () => Cypress.env("API_URL") as string;
let token = "";
let last: Cypress.Response<any>;
let goalId = "";

Given("que inicié sesión en la API con {string} y {string}", (emailVar: string, passVar: string) => {
  const email = Cypress.env(emailVar) || "rodrigozeballos521+fs1203f@gmail.com";
  const password = Cypress.env(passVar) || "Flowstate2026!";
  cy.request("POST", `${api()}/api/v1/auth/login`, { email, password }).then((r) => {
    expect(r.status).to.eq(200);
    token = r.body.access_token ?? r.body.tokens?.access_token ?? r.body.data?.access_token;
    expect(token, "access token").to.be.a("string");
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