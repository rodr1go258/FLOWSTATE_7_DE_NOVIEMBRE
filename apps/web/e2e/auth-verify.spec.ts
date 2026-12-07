import { test, expect } from "@playwright/test";

/**
 * Mock mode auth flow: sign up, receive the pending-verification route and
 * enter a six-digit code. The real API path sends the code by email; this E2E
 * validates the UI contract shared by both backends.
 */
test("registro y verificación llevan al usuario a hoy", async ({ page }) => {
  const email = `e2e-${Date.now()}@flowstate.app`;

  await page.goto("/welcome");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Sign Up" }).click();

  await page.getByPlaceholder("nombre").fill("Usuario E2E");
  await page.getByPlaceholder("email").fill(email);
  await page.getByPlaceholder("password").fill("Flowstate2026!");
  await page.locator('button[type="submit"]').click();

  await expect(page).toHaveURL(/\/verify/, { timeout: 15000 });
  await expect(page.getByText(email).first()).toBeVisible();

  await page.getByPlaceholder("000000").fill("123456");
  await page.getByRole("button", { name: "verificar" }).click();

  await expect(page).toHaveURL(/\/today/, { timeout: 15000 });
});

test("un código incompleto mantiene el botón deshabilitado", async ({ page }) => {
  const email = `e2e-short-${Date.now()}@flowstate.app`;

  await page.goto("/welcome");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Sign Up" }).click();
  await page.getByPlaceholder("nombre").fill("Usuario Corto");
  await page.getByPlaceholder("email").fill(email);
  await page.getByPlaceholder("password").fill("Flowstate2026!");
  await page.locator('button[type="submit"]').click();
  await expect(page).toHaveURL(/\/verify/, { timeout: 15000 });

  await page.getByPlaceholder("000000").fill("123");
  await expect(page.getByRole("button", { name: "verificar" })).toBeDisabled();
});

test("valida la contraseña y avisa si el correo ya existe", async ({ page }) => {
  await page.goto("/welcome");
  await page.getByRole("button", { name: "Sign Up" }).click();
  await page.getByPlaceholder("nombre").fill("Usuario Repetido");
  await page.getByPlaceholder("email").fill("SOFIA@FLOWSTATE.APP");
  await page.getByPlaceholder("password").fill("weakpass");
  await page.locator('button[type="submit"]').click();
  const alert = page.locator("form").getByRole("alert");
  await expect(alert).toContainText("Usa al menos 7 caracteres");

  await page.getByPlaceholder("password").fill("Aa1!xyz");
  await page.locator('button[type="submit"]').click();
  await expect(alert).toContainText("Este correo ya está registrado");
});
