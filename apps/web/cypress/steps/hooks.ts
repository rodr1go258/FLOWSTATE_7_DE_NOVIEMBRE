import { After, AfterStep } from "@badeball/cypress-cucumber-preprocessor";

// Pausa opcional después de cada paso para poder verlo en vivo.
// Se activa con: --env STEP_DELAY=1500 (milisegundos). Sin la variable no espera.
AfterStep(() => {
  const ms = Number(Cypress.env("STEP_DELAY") || 0);
  if (ms > 0) cy.wait(ms);
});

// En modo en vivo se mantiene unos segundos el resultado final de cada escenario a la vista.
After(() => {
  if (Cypress.env("LIVE")) cy.wait(4000);
});
