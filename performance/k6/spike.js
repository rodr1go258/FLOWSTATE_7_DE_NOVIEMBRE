// Pico: salto brusco de 5 a 100 VUs y recuperación.
import { sleep } from "k6";
import { login, readFlow } from "./lib.js";

export const options = {
  stages: [
    { duration: "30s", target: 5 }, { duration: "15s", target: 100 },
    { duration: "1m", target: 100 }, { duration: "15s", target: 5 }, { duration: "1m", target: 5 },
  ],
  thresholds: { http_req_failed: ["rate<0.05"], http_req_duration: ["p(95)<2000"] },
};
export function setup() { return { token: login() }; }
export default function (d) { readFlow(d.token); sleep(0.5); }
