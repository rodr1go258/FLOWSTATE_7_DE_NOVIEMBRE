// Carga: tráfico esperado (20 VUs) sostenido 5 minutos.
import { sleep } from "k6";
import { baseThresholds, login, readFlow } from "./lib.js";

export const options = {
  stages: [{ duration: "1m", target: 20 }, { duration: "5m", target: 20 }, { duration: "30s", target: 0 }],
  thresholds: baseThresholds,
};
export function setup() { return { token: login() }; }
export default function (d) { readFlow(d.token); sleep(1); }
