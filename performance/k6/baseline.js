// Línea base: 1 usuario virtual, 1 minuto. Fija los tiempos de referencia.
import { sleep } from "k6";
import { baseThresholds, login, readFlow } from "./lib.js";

export const options = { vus: 1, duration: "1m", thresholds: baseThresholds };
export function setup() { return { token: login() }; }
export default function (d) { readFlow(d.token); sleep(1); }
