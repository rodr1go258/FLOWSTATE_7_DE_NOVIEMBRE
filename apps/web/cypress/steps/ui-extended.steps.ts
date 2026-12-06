import { Given, When, Then } from "@badeball/cypress-cucumber-preprocessor";

// Pasos de la suite ampliada de UI. Reutiliza de ui.steps.ts:
//   "que abro la página de inicio", "que inicié sesión como el usuario demo",
//   "voy a la sección {string}" y "soy redirigido a {string}".

let registeredEmail = "";

// Escribe y verifica el valor; reintenta si React lo borra al hidratar la página.
function typeInto(selector: string, text: string, attempts = 5) {
  cy.get(selector).should("be.visible").clear();
  cy.get(selector).type(text, { delay: 20, parseSpecialCharSequences: false });
  cy.wait(300);
  cy.get(selector).then(($el) => {
    if ($el.val() !== text) {
      if (attempts <= 1) throw new Error(`No se pudo escribir en ${selector}`);
      typeInto(selector, text, attempts - 1);
    }
  });
}

Given("que abro la página de bienvenida", () => {
  cy.visit("/welcome");
  cy.wait(1500); // deja que la página termine de hidratarse
});

When("me registro con el nombre {string} y una contraseña válida", (name: string) => {
  registeredEmail = `cy-${Date.now()}@flowstate.app`;
  cy.contains("button", "Sign Up").click();
  typeInto('input[placeholder="nombre"]', name);
  typeInto('input[placeholder="email"]', registeredEmail);
  typeInto('input[placeholder="password"]', "Flowstate2026!");
  cy.get('button[type="submit"]').click();
});

Then("estoy en la pantalla de verificación y veo mi correo", () => {
  cy.location("pathname", { timeout: 40000 }).should("match", /\/verify/);
  cy.contains(registeredEmail).should("be.visible");
});

When("ingreso el código {string}", (code: string) => {
  typeInto('input[placeholder="000000"]', code);
});

When("ingreso el código {string} y verifico", (code: string) => {
  typeInto('input[placeholder="000000"]', code);
  cy.contains("button", /verificar/i).click();
});

Then("el botón de verificar está deshabilitado", () => {
  cy.contains("button", /verificar/i).should("be.disabled");
});

Then("veo los botones {string} y {string}", (a: string, b: string) => {
  cy.contains("button", a).should("be.visible");
  cy.contains("button", b).should("be.visible");
});

Then("sigo dentro de la aplicación en {string}", (path: string) => {
  cy.location("pathname", { timeout: 40000 }).should("eq", path);
  cy.location("pathname").should("not.match", /\/welcome/);
});

// ---------- Responsivo ----------
Given("que uso un dispositivo de {int}x{int}", (w: number, h: number) => {
  cy.viewport(w, h);
});

When("abro la página {string}", (path: string) => {
  cy.visit(path);
  cy.wait(1500);
  cy.location("pathname", { timeout: 40000 }).should("eq", path);
});

Then("la página no tiene desbordamiento horizontal", () => {
  cy.document().then((doc) => {
    const el = doc.documentElement;
    expect(el.scrollWidth, "scrollWidth <= clientWidth").to.be.at.most(el.clientWidth);
  });
});
