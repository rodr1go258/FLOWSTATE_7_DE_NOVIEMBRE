import { defineConfig } from "cypress";
import createBundler from "@bahmutov/cypress-esbuild-preprocessor";
import { addCucumberPreprocessorPlugin } from "@badeball/cypress-cucumber-preprocessor";
import { createEsbuildPlugin } from "@badeball/cypress-cucumber-preprocessor/esbuild";

export default defineConfig({
  e2e: {
    baseUrl: process.env.CYPRESS_BASE_URL || "http://localhost:3100",
    specPattern: "cypress/e2e/**/*.feature",
    supportFile: "cypress/support/e2e.ts",
    video: false,
    defaultCommandTimeout: 15000,
    env: {
      API_URL: process.env.CYPRESS_API_URL || "http://localhost:8080",
    },
    async setupNodeEvents(on, config) {
      await addCucumberPreprocessorPlugin(on, config);
      // Chrome visible: sin avisos del gestor de contraseñas ni del traductor.
      on("before:browser:launch", (browser, launchOptions) => {
        if (browser.family === "chromium" && browser.name !== "electron") {
          launchOptions.args.push(
            "--disable-save-password-bubble",
            "--disable-features=Translate,TranslateUI",
            "--lang=es",
          );
          if (launchOptions.preferences?.default) {
            launchOptions.preferences.default.credentials_enable_service = false;
            launchOptions.preferences.default.profile = {
              ...(launchOptions.preferences.default.profile ?? {}),
              password_manager_enabled: false,
              password_manager_leak_detection: false,
            };
          }
        }
        return launchOptions;
      });
      on(
        "file:preprocessor",
        createBundler({ plugins: [createEsbuildPlugin(config)] }),
      );
      return config;
    },
  },
});
