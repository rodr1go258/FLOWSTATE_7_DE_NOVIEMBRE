# Pruebas de performance (k6)

Escenarios: línea base, carga, pico, estrés controlado, resistencia y volumen.
Métricas: tiempos de respuesta (avg/p90/p95/p99), throughput (`http_reqs`/s) y tasa de errores.

```bash
# instalar k6: https://grafana.com/docs/k6/latest/set-up/install-k6/
export API_URL=http://localhost:8080   # o https://flowstate-api-sczg.onrender.com
export SMOKE_REFRESH_TOKEN=... # de una sesión de prueba ya verificada

k6 run --summary-export=results/baseline.json performance/k6/baseline.js
k6 run --summary-export=results/load.json     performance/k6/load.js
k6 run --summary-export=results/spike.json    performance/k6/spike.js
k6 run --summary-export=results/stress.json   performance/k6/stress.js
k6 run --summary-export=results/soak.json     performance/k6/soak.js
k6 run --summary-export=results/volume.json   performance/k6/volume.js
```

Notas: el login tiene rate limit; los scripts renuevan la sesión de prueba con el refresh token.
Contra Render (plan gratuito) la primera petición puede tardar ~50 s: calentar con
`curl $API_URL/healthz` antes. No ejecutar estrés/pico contra producción sin avisar.
