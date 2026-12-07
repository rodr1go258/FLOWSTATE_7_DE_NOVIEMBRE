import { test, expect, type Page } from "@playwright/test";

async function loginDemo(page: Page) {
  await page.goto("/");
  await page.waitForLoadState("networkidle");
  await page.getByPlaceholder("email").fill("sofia@flowstate.app");
  await page.getByPlaceholder("password").fill("123456");
  await page.locator('button[type="submit"]').click();
  await expect(page).toHaveURL(/\/today/, { timeout: 15000 });
}

test.describe("progresión: metas y tareas", () => {
  test("crear una meta la conserva tras recargar", async ({ page }) => {
    await loginDemo(page);
    await page.goto("/progression");
    await page.waitForLoadState("networkidle");

    const title = `Meta E2E ${Date.now()}`;
    await page.getByRole("button", { name: "+ Meta" }).click();
    await page.getByPlaceholder("título").fill(title);
    await page.getByPlaceholder("objetivo (ej: 10)").fill("4");
    await page.getByPlaceholder("unidad (ej: papers)").fill("caps");
    await page.getByRole("button", { name: "crear meta" }).click();

    await expect(page.getByRole("heading", { name: title, exact: true })).toBeVisible();

    await page.reload();
    await expect(page.getByRole("heading", { name: title, exact: true })).toBeVisible({ timeout: 15000 });
  });

  test("crear una tarea, alternar su estado y filtrarla como hecha", async ({ page }) => {
    await loginDemo(page);
    await page.goto("/progression");
    await page.waitForLoadState("networkidle");

    const title = `Tarea E2E ${Date.now()}`;
    await page.getByRole("button", { name: "+ tarea", exact: true }).click();
    await page.getByPlaceholder("título de la tarea").fill(title);
    await page.getByRole("button", { name: "crear", exact: true }).click();

    const row = page.locator("div.group").filter({ hasText: title });
    await expect(row).toBeVisible();
    await expect(row.getByText("pendiente", { exact: true })).toBeVisible();

    // todo -> in_progress -> done
    await row.getByText(title, { exact: true }).click();
    await expect(row.getByText("wip", { exact: true })).toBeVisible();
    await row.getByText(title, { exact: true }).click();
    await expect(row.getByText("hecha", { exact: true })).toBeVisible();

    await page.getByRole("button", { name: "Hechas", exact: true }).click();
    await expect(page.getByText(title, { exact: true })).toBeVisible();
  });

  test("sumar progreso actualiza el contador de la meta", async ({ page }) => {
    await loginDemo(page);
    await page.goto("/progression");
    await page.waitForLoadState("networkidle");

    const card = page.locator(".glass-card").filter({ hasText: "Leer 10 papers" });
    await expect(card.getByText(/3\s*\/\s*10/)).toBeVisible();
    await card.getByRole("button", { name: "+5", exact: true }).click();
    await expect(card.getByText(/8\s*\/\s*10/)).toBeVisible();
  });
});

test.describe("perfil y ajustes", () => {
  test("editar nombre y handle se refleja y persiste", async ({ page }) => {
    await loginDemo(page);
    await page.goto("/profile");
    await page.waitForLoadState("networkidle");

    const name = `Sofia E2E ${Date.now()}`;
    const handle = `sofia_e2e_${Date.now()}`;

    await page.getByRole("button", { name: "editar", exact: true }).click();
    await page.getByPlaceholder("Nombre").fill(name);
    await page.getByPlaceholder("@handle").fill(handle);
    await page.getByRole("button", { name: "guardar", exact: true }).click();

    await expect(page.getByRole("heading", { name, exact: true })).toBeVisible();
    await expect(page.getByRole("main").getByText(`@${handle}`, { exact: true })).toBeVisible();

    await page.reload();
    await expect(page.getByRole("heading", { name, exact: true })).toBeVisible({ timeout: 15000 });
    await expect(page.getByRole("main").getByText(`@${handle}`, { exact: true })).toBeVisible();
  });

  test("los ajustes guardan preferencias y cambian de tema", async ({ page }) => {
    await loginDemo(page);
    await page.goto("/settings");
    await page.waitForLoadState("networkidle");

    await expect(page.getByRole("heading", { level: 1, name: "Configuración" })).toBeVisible();

    // Notificaciones: alterna el switch y guarda.
    const notificationsToggle = page.locator("label", { hasText: "Notificaciones" }).getByRole("button");
    await notificationsToggle.click();
    await page.getByRole("button", { name: "guardar cambios" }).click();
    await expect(page.getByRole("button", { name: "✓ guardado" })).toBeVisible();

    // El tema por defecto es oscuro; al alternarlo, <html> pasa a claro.
    const themeToggle = page.locator("label", { hasText: "Tema oscuro" }).getByRole("button");
    await themeToggle.click();
    await expect(page.locator("html")).toHaveClass(/light/, { timeout: 10000 });
  });

  test("cerrar sesión devuelve a la pantalla de bienvenida", async ({ page }) => {
    await loginDemo(page);
    await page.goto("/profile");
    await page.waitForLoadState("networkidle");

    page.on("dialog", (dialog) => dialog.accept());
    await page.getByRole("button", { name: "cerrar sesión", exact: true }).click();

    await expect(page).toHaveURL(/\/welcome/, { timeout: 15000 });
    await expect(page.getByPlaceholder("email")).toBeVisible();
  });
});

test.describe("conocimiento y notas", () => {
  test("buscar notas filtra la lista por título y contenido", async ({ page }) => {
    await loginDemo(page);
    await page.goto("/knowledge");
    await page.waitForLoadState("networkidle");

    await expect(page.getByRole("button", { name: /Bienvenida a Flow-state/ })).toBeVisible();
    await expect(page.getByRole("button", { name: /grafo de conocimiento/ })).toBeVisible();

    // "onboarding" solo aparece en la nota de bienvenida (título/contenido/tags).
    await page.getByPlaceholder("buscar...").fill("onboarding");

    await expect(page.getByRole("button", { name: /Bienvenida a Flow-state/ })).toBeVisible();
    await expect(page.getByRole("button", { name: /grafo de conocimiento/ })).toBeHidden();

    await page.getByPlaceholder("buscar...").fill("");
    await expect(page.getByRole("button", { name: /grafo de conocimiento/ })).toBeVisible();
  });

  test("abrir una nota y alternar entre edición y vista previa", async ({ page }) => {
    await loginDemo(page);
    await page.goto("/knowledge");
    await page.waitForLoadState("networkidle");

    await page.getByRole("button", { name: /otras notas/ }).click();
    await expect(page.getByLabel("título de la nota")).toHaveValue("otras notas");

    await page.getByRole("button", { name: "preview", exact: true }).click();
    await expect(page.getByRole("button", { name: "grafo de conocimiento", exact: true })).toBeVisible();

    await page.getByRole("button", { name: "edit", exact: true }).click();
    await expect(page.getByRole("textbox", { name: "Contenido de la nota" })).toBeVisible();
  });

  test("el detalle de una nota muestra su contenido y vuelve al grafo", async ({ page }) => {
    await loginDemo(page);

    await page.getByRole("link", { name: /grafo de conocimiento/ }).click();
    await expect(page).toHaveURL(/\/note\//, { timeout: 15000 });
    await expect(page.getByRole("heading", { name: "grafo de conocimiento" })).toBeVisible();
    await expect(page.getByText(/Un grafo conecta tus notas/)).toBeVisible();

    await page.getByRole("link", { name: "← /knowledge" }).click();
    await expect(page).toHaveURL(/\/knowledge/, { timeout: 15000 });
  });
});
