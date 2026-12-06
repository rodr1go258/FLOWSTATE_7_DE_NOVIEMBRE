// Ejecuta las pruebas de UI de Cypress y genera un reporte HTML.
//
//   npm run cy:live            -> abre Chrome y ejecuta las pruebas EN VIVO; al final abre el reporte
//   npm run cy:live:electron   -> igual, con el navegador de Cypress (si no tienes Chrome)
//   npm run cy:web             -> ejecuta sin ventana y abre el reporte
//   npm run cy:report          -> solo abre el reporte del último resultado
//
// Requisito: la web corriendo en modo demo en el puerto 3100.
import * as reporter from "multiple-cucumber-html-reporter";
import { existsSync } from "node:fs";
import { spawnSync } from "node:child_process";

const generate = reporter.generate ?? reporter.default?.generate;
const args = process.argv.slice(2);

if (args.includes("--run")) {
  const cy = ["cypress", "run", "--spec", "cypress/e2e/ui/**/*.feature"];
  if (args.includes("--live")) {
    const browser = (args.find((a) => a.startsWith("--browser=")) ?? "--browser=chrome").split("=")[1];
    // Sin --no-exit: así corre todos los .feature seguidos (con --no-exit se detiene tras el primero).
    cy.push("--headed", "--browser", browser, "--env", "STEP_DELAY=1500,TYPE_DELAY=120,LIVE=1");
  }
  const r = spawnSync("npx", cy, { stdio: "inherit", shell: true });
  if (r.status !== 0) console.warn("\nCypress terminó con fallos; se genera el reporte igualmente.\n");
}

if (!existsSync("cypress/reports/cucumber.json")) {
  console.error("No existe cypress/reports/cucumber.json. Ejecuta primero: npm run cy:web");
  process.exit(1);
}

generate({
  jsonDir: "cypress/reports",
  reportPath: "cypress/reports/html",
  openReportInBrowser: true,
  displayDuration: true,
  pageTitle: "FlowState - Pruebas automatizadas (Cypress BDD)",
  reportName: "FlowState - Pruebas automatizadas (Cypress BDD)",
  metadata: {
    browser: { name: "chrome", version: "latest" },
    device: "Equipo local",
    platform: { name: process.platform },
  },
});
console.log("Reporte: cypress/reports/html/index.html");
