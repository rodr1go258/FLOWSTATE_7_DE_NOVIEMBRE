import { Given, When, Then } from "@badeball/cypress-cucumber-preprocessor";

// Escribe y verifica que el valor quedó; reintenta si React lo borró al hidratar.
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

function loginDemo() {
  cy.visit("/");
  cy.wait(1500);
  typeInto('input[placeholder="email"]', "sofia@flowstate.app");
  typeInto('input[placeholder="password"]', "123456");
  cy.get('button[type="submit"]').click();
  cy.location("pathname", { timeout: 40000 }).should("match", /\/today/);
}

function storedNoteTitles(win: Window): string[] {
  const raw = win.localStorage.getItem("flowstate_mock_db_v1");
  return raw ? (JSON.parse(raw).db.notes as { title: string }[]).map((n) => n.title) : [];
}

Given("que abro la página de inicio", () => cy.visit("/"));
Given("que inicié sesión como el usuario demo", loginDemo);

When("ingreso el correo {string} y la contraseña {string}", (email: string, pass: string) => {
  cy.wait(1500);
  typeInto('input[placeholder="email"]', email);
  typeInto('input[placeholder="password"]', pass);
});
When("envío el formulario de login", () => cy.get('button[type="submit"]').click());

When("voy a la sección {string}", (path: string) => {
  cy.visit(path);
  cy.wait(1500);
});

When("creo una nota con título {string} y contenido {string}", (title: string, body: string) => {
  cy.contains("button", "+ nueva", { timeout: 20000 }).should("be.visible").click();
  typeInto('[aria-label="título de la nota"]', title);
  typeInto('textarea[placeholder*="escribe markdown"]', body);
  cy.contains("button", "⌘S").click();
});

When("creo el equipo {string}", (name: string) => {
  cy.contains("button", "+ Crear", { timeout: 20000 }).should("be.visible").click();
  typeInto('input[placeholder="nombre del equipo"]', name);
  cy.contains("button", "crear equipo").click();
  cy.contains(name).should("be.visible");
});

When("invito al miembro {string} como mentor", (email: string) => {
  cy.contains("button", "+ invitar miembro").last().click();
  typeInto('input[placeholder="email@miembro.com"]', email);
  cy.contains("button", /^mentor$/).click();
  cy.contains("button", /^invitar$/).click();
});

Then("soy redirigido a {string}", (path: string) => {
  cy.location("pathname", { timeout: 40000 }).should("eq", path);
});

Then("la nota {string} aparece guardada", (title: string) => {
  cy.window().should((win) => {
    expect(storedNoteTitles(win)).to.include(title);
  });
  cy.reload();
  cy.window().should((win) => {
    expect(storedNoteTitles(win)).to.include(title);
  });
});

Then("veo el miembro {string} en el equipo", (email: string) => {
  cy.contains(email, { timeout: 15000 }).should("be.visible");
});