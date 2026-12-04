// Resistencia: carga moderada (15 VUs) durante 30 min para detectar fugas/degradación.
// El access token dura 15 min, así que cada VU vuelve a iniciar sesión cada 10 min.
import { sleep } from "k6";
import { baseThresholds, login, readFlow } from "./lib.js";

export const options = {
  stages: [{ duration: "2m", target: 15 }, { duration: "30m", target: 15 }, { duration: "1m", target: 0 }],
  thresholds: baseThresholds,
};

const REFRESH_MS = 10 * 60 * 1000;
let token = null;
let tokenAt = 0;

export default function () {
  if (!token || Date.now() - tokenAt > REFRESH_MS) {
    token = login();
    tokenAt = Date.now();
  }
  readFlow(token);
  sleep(1);
}