import report from "multiple-cucumber-html-reporter";
report.generate({
  jsonDir: "cypress/reports",
  reportPath: "cypress/reports/html",
  openReportInBrowser: false,
  pageTitle: "FlowState - Pruebas",
  reportName: "FlowState - Pruebas Cypress BDD",
  displayDuration: true,
  displayReportTime: true,
  metadata: {
    browser: { name: "electron", version: "118" },
    device: "Local",
    platform: { name: "windows" },
  },
  customData: {
    title: "Ejecucion",
    data: [
      { label: "Proyecto", value: "FlowState" },
      { label: "API", value: "http://localhost:18080" },
    ],
  },
});
