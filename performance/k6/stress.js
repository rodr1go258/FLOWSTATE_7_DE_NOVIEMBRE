// Estrés controlado: rampa escalonada hasta encontrar el punto de degradación.
import { sleep } from "k6";
import { login, readFlow } from "./lib.js";

export const options = {
  stages: [
    { duration: "1m", target: 20 }, { duration: "1m", target: 50 }, { duration: "1m", target: 100 },
    { duration: "1m", target: 150 }, { duration: "1m", target: 200 }, { duration: "1m", target: 0 },
  ],
  thresholds: { http_req_failed: ["rate<0.10"] }, // se tolera degradación; interesa dónde ocurre
};
export function setup() { return { token: login() }; }
export default function (d) { readFlow(d.token); sleep(0.5); }
