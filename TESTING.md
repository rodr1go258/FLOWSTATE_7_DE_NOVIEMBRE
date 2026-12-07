# Pruebas — FlowState

Este documento describe cómo reproducir las pruebas del proyecto y resume la
evidencia obtenida para la entrega. El alcance incluye pruebas unitarias, de
integración, de API, E2E, compatibilidad, rendimiento y usabilidad/responsive.
**Seguridad y regresión quedan fuera de este alcance.**

## Resumen de la estrategia

| Nivel | Herramienta | Cantidad | Qué cubre |
|---|---|---|---|
| Unitarias API | `go test` | 15 | Configuración, auth, metas, wikilinks, health |
| Unitarias web | Vitest | 40 | API mock: auth, notas, metas, tareas, equipos, utilidades |
| Integración API + BD | `go test -tags=integration` | 20 | API HTTP real contra PostgreSQL 16 |
| API (smoke) | `scripts/api-smoke.mjs` | 38 | Comprobaciones sobre la API real |
| E2E | Playwright | 17 | Login, registro, notas, equipos, metas, perfil, ajustes |
| Compatibilidad | Playwright projects | 17 × 4 | Chromium, Firefox, WebKit y iPhone 13 |
| Rendimiento (UI) | Playwright | 1 | Carga inicial < 5 s |
| Performance (API) | k6 | 6 escenarios | Línea base, carga, pico, estrés, resistencia y volumen |
| Automatizadas (UI + API) | Cypress + Cucumber (BDD) | 3 features | Escenarios Gherkin en `apps/web/cypress/` |
| Usabilidad/responsive | Playwright | 2 | Sin desbordamiento horizontal en escritorio y móvil |
| Stack completo | Docker Compose | — | db + migración + API Go + web Next.js |

El pipeline de CI/CD ejecuta las suites unitarias, de integración, E2E y el lint
de infraestructura (Terraform + Ansible) en cada `push` a `dev`, y añade el
despliegue en `main`. Ver `docs/INFRASTRUCTURE.md`.

---

## 1. Pruebas unitarias

### 1.1 API Go (15 pruebas)

```bash
cd apps/api
go build ./...
go vet ./...
go test ./...
```

Cobertura por archivo:

- `internal/config/config_test.go` (5): orígenes CORS por defecto, listas
  separadas por coma, variables obligatorias y valores por defecto.
- `internal/service/auth_service_test.go` (2): códigos de 6 dígitos y rechazo
  de códigos mal formados antes de consultar la base de datos.
- `internal/service/goal_service_test.go` (4): progreso válido, rechazo al
  superar la meta, metas de otro usuario y recurso inexistente.
- `internal/service/wiki_test.go` (3): extracción, deduplicación y limpieza de
  wikilinks, incluidos casos vacíos y texto plano.
- `internal/handler/health_test.go` (1): endpoint `/healthz`.

### 1.2 Web (40 pruebas)

```bash
cd apps/web
npm run test
npx tsc --noEmit
```

Cobertura por archivo:

- `src/__tests__/utils.test.ts` (7): utilidades de fecha, texto y formato.
- `src/__tests__/auth-codes.test.ts` (7): generación/validación de códigos y
  flujo de verificación.
- `src/__tests__/mock-api.test.ts` (6): auth, notas, metas, tareas y equipos.
- `src/__tests__/mock-api-extended.test.ts` (19): casos ampliados de la API
  mock (paginación, filtros, cascadas, invitaciones, errores).
- `src/__tests__/mock.test.ts` (1): comprobación básica del backend mock.

---

## 2. Pruebas de integración (API + PostgreSQL)

Suite: `apps/api/integration/api_integration_test.go` (20 pruebas, build tag
`integration`). Usa un servidor `httptest` real contra **PostgreSQL 16**,
crea un esquema aislado `it_<uuid>` y aplica `migrations/` antes de ejecutar.

```bash
cd apps/api

# Requiere una base PostgreSQL accesible
export INTEGRATION_DATABASE_URL='postgresql://flowstate:flowstate@localhost:5432/flowstate?sslmode=disable'

go test -tags=integration ./integration/... -count=1 -v
```

En PowerShell:

```powershell
$env:INTEGRATION_DATABASE_URL='postgresql://flowstate:flowstate@localhost:5432/flowstate?sslmode=disable'
go test -tags=integration ./integration/... -count=1 -v
```

> Si `INTEGRATION_DATABASE_URL` no está definida, la suite se omite y termina
> con código 0, de modo que `go test ./...` sigue funcionando sin base de datos.

Cobertura:

- Salud y rutas protegidas (token inválido/ausente).
- Registro, envío de código, verificación y login; credenciales inválidas.
- `refresh`, `logout` y `auth/me`.
- Actualización de perfil.
- CRUD de notas, wikilinks, propiedad y paginación.
- Equipos: creación, miembros, invitaciones y compartir notas.
- Metas: ciclo de vida y progreso.
- Tareas: ciclo de vida y filtros.
- Grafo de conocimiento.
- Notificaciones: listado y marcado como leídas.
- Validaciones de entrada.

En CI el job `integration-tests` levanta un servicio PostgreSQL 16 y ejecuta
esta suite automáticamente.

---

## 3. Pruebas de API (smoke)

El script no requiere dependencias externas (Node 20+). Usa una cuenta ya
verificada y pide el código que llega a su buzón al iniciar sesión.

```bash
cd <raíz-del-repo>

API_URL=http://localhost:8080 \
SMOKE_EMAIL=rodrigozeballos521+fs1203f@gmail.com \
SMOKE_PASSWORD='Flowstate2026!' \
SMOKE_INVITE_EMAIL=rodrigozeballos521+fs1203e@gmail.com \
node scripts/api-smoke.mjs
```

En PowerShell:

```powershell
$env:API_URL='http://localhost:8080'
$env:SMOKE_EMAIL='rodrigozeballos521+fs1203f@gmail.com'
$env:SMOKE_PASSWORD='Flowstate2026!'
$env:SMOKE_INVITE_EMAIL='rodrigozeballos521+fs1203e@gmail.com'
node scripts/api-smoke.mjs
```

Comprueba: salud, guards de autenticación, validaciones, login, refresh,
`auth/me`, notas y wikilinks (incluido el caso de columnas nulas), equipos e
invitaciones, metas y progreso, tareas, grafo, notificaciones y limpieza.

Resultado: **38/38 comprobaciones PASS** contra la API local y contra
producción (`https://flowstate-api-sczg.onrender.com`). En una base Docker
recién migrada solo existe un usuario, así que la invitación se omite con
`SMOKE_SKIP_INVITE=1` y el resultado es **36/36 PASS**.

---

## 4. Pruebas E2E (Playwright, 17 pruebas)

```bash
cd apps/web
npx playwright install chromium   # solo la primera vez
npx playwright test --project=chromium
```

La configuración levanta Next.js en `http://localhost:3100` con el backend mock
(`NEXT_PUBLIC_USE_REAL_API=false`) y puede ejecutar los escenarios en cuatro
proyectos: `chromium`, `firefox`, `webkit` y `mobile` (iPhone 13). En CI se
compila Next.js en modo mock, se inicia con `npm run start` y se ejecuta
el proyecto `chromium`.

Archivos y escenarios:

- `e2e/login.spec.ts` (1): login con el usuario demo.
- `e2e/auth-verify.spec.ts` (2): registro → código → verificación → `/today`;
  el botón permanece deshabilitado con menos de 6 dígitos.
- `e2e/knowledge-team.spec.ts` (2): crear una nota y conservarla tras recargar;
  crear un equipo e invitar a un miembro.
- `e2e/performance.spec.ts` (1): `/welcome` carga en menos de 5 s.
- `e2e/responsive.spec.ts` (2): sin desbordamiento horizontal en `/welcome`,
  `/today`, `/knowledge` y `/team`.
- `e2e/app-flows.spec.ts` (9):
  - crear una meta y conservarla tras recargar;
  - crear una tarea, alternar su estado y filtrarla como hecha;
  - sumar progreso actualiza el contador de la meta;
  - editar nombre y handle, y persistir tras recargar;
  - guardar ajustes y cambiar de tema;
  - cerrar sesión vuelve a bienvenida;
  - buscar notas filtra por título y contenido;
  - abrir una nota y alternar edición/vista previa;
  - el detalle de una nota muestra su contenido y vuelve al grafo.

El job `e2e-tests` sube el reporte `playwright-report` como artefacto.

---

## 5. Stack Docker

Requisitos: Docker Engine/Desktop con Compose v2.

Variables necesarias para el flujo real de correo (no se versionan):

```bash
export GMAIL_USER=rodrigozeballos521@gmail.com
export GMAIL_APP_PASSWORD='<app-password>'
export AUTH_EMAIL_FROM=rodrigozeballos521@gmail.com
export AUTH_EMAIL_SECRET='<secreto-compartido>'
export AUTH_EMAIL_URL=http://web:3000/api/auth/send-code
```

```bash
docker compose up -d --build
docker compose ps
```

Servicios:

- `db`: PostgreSQL 16 con volumen `pgdata` y healthcheck.
- `migrate`: aplica `migrations/20260623172511_flowstate-init.sql` una sola vez.
- `api`: API Go en `http://localhost:8080` (healthcheck `/healthz`).
- `web`: Next.js en `http://localhost:3000` (usa la API real del stack).

Verificación rápida:

```bash
curl http://localhost:8080/healthz
curl -I http://localhost:3000/welcome
```

El registro en Docker envía el código de 6 dígitos por Gmail a través de
`/api/auth/send-code`. Tanto el registro como el inicio de sesión devuelven
un `verification_token`. Envía ese identificador y el código del correo
a `POST /api/v1/auth/verify-email` para recibir los tokens de sesión. Si falla
el envío, la API devuelve `503`.

### 5.1 Stack de producción (`docker-compose.prod.yml`)

El stack de producción se validó localmente con las imágenes
`flowstate-local/flowstate-api:local` y `flowstate-local/flowstate-web:local`,
certificados autofirmados y el archivo `.env.prod.local` (no versionado).

```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod.local up -d
docker compose -f docker-compose.prod.yml --env-file .env.prod.local ps
```

Resultado local:

- Servicios `db`, `api`, `web` y `nginx` en estado `healthy`; `migrate`
  terminó con código 0.
- `/healthz` (HTTPS) → `{"status":"ok"}`.
- `/welcome` → `200`, `/openapi.json` → `200`, `/swagger/` → `200`.
- `/api/v1/notes` sin token → `401`.
- Redirección HTTP → HTTPS → `301`.

Para el detalle de la infraestructura (`docker-compose.prod.yml`, Nginx,
Terraform, Ansible y Cloudflare) consulta `docs/INFRASTRUCTURE.md`.

---

## 6. Pruebas automatizadas con Cypress (BDD)

Suites automatizadas de interfaz (UI) y de API escritas en Gherkin (español) con
`@badeball/cypress-cucumber-preprocessor`.

```
apps/web/cypress/
  e2e/ui/login.feature          # UI: login
  e2e/ui/notes-team.feature     # UI: notas con wikilink, equipos e invitaciones
  e2e/api/api.feature           # API: salud, auth guard, login, metas y progreso
  steps/ui.steps.ts  steps/api.steps.ts
```

```bash
cd apps/web
npm install                      # instala cypress y el preprocesador BDD
npm run dev -- --port 3100       # backend mock de la web (UI)
npm run cy:run                   # todas las features
npx cypress run --spec "cypress/e2e/ui/*.feature"
CYPRESS_API_URL=http://localhost:8080 npx cypress run --spec "cypress/e2e/api/*.feature"
```

Las features de API usan `CYPRESS_SMOKE_REFRESH_TOKEN` de una sesión de prueba
ya verificada y `CYPRESS_SMOKE_PASSWORD` para comprobar el desafío de inicio
de sesión. El reporte JSON queda en
`apps/web/cypress/reports/cucumber.json`.

---

## 7. Pruebas de performance (k6)

Scripts en `performance/k6/` (ver su README): `baseline`, `load`, `spike`, `stress`,
`soak` y `volume`. Miden tiempos de respuesta (p90/p95/p99), throughput
(`http_reqs`/s) y tasa de errores contra la API.

La API aplica un límite de 60 peticiones/min por IP; para estas pruebas se debe
levantar con `RATE_LIMIT_PER_MIN` alto (p. ej. `RATE_LIMIT_PER_MIN=100000 docker compose up -d`).
Nunca subir ese valor en producción.

```bash
k6 run --summary-export=performance/results/load.json performance/k6/load.js
```

Tabla de resultados (completar tras ejecutar):

| Escenario | VUs | Duración | p95 (ms) | Throughput (req/s) | Errores |
|---|---|---|---|---|---|
| Línea base | 1 | 1 min | _pendiente_ | _pendiente_ | _pendiente_ |
| Carga | 20 | 6,5 min | _pendiente_ | _pendiente_ | _pendiente_ |
| Pico | 5→100 | 3,5 min | _pendiente_ | _pendiente_ | _pendiente_ |
| Estrés | 20→200 | 6 min | _pendiente_ | _pendiente_ | _pendiente_ |
| Resistencia | 15 | 33 min | _pendiente_ | _pendiente_ | _pendiente_ |
| Volumen | 5 | 500 notas | _pendiente_ | _pendiente_ | _pendiente_ |

---

## 8. Evidencia de la entrega

| Prueba | Comando | Resultado |
|---|---|---|
| Unitarias Go | `go test ./...` | 15 tests PASS |
| Vet Go | `go vet ./...` | PASS |
| Build Go | `go build ./...` | PASS |
| Unitarias web | `npm run test` | 40 tests PASS |
| TypeScript | `npx tsc --noEmit` | PASS |
| Integración API + BD | `go test -tags=integration ./integration/...` | 20/20 PASS local con PostgreSQL 16 en Docker; automatizado en CI |
| API local | `node scripts/api-smoke.mjs` | 38/38 PASS |
| API producción | idem con `API_URL=https://flowstate-api-sczg.onrender.com` | 38/38 PASS |
| API Docker | idem con `SMOKE_SKIP_INVITE=1` | 36/36 PASS |
| Auth Docker real | registro + código Gmail por IMAP + verificación + login | PASS |
| E2E Playwright | `npx playwright test --project=chromium` | 17 tests PASS |
| Stack producción | `docker compose -f docker-compose.prod.yml up -d` | db/migrate/api/web/nginx OK + smoke HTTPS |
| Terraform | `terraform fmt -check` + `terraform validate` | PASS |
| Ansible | `ansible-playbook --syntax-check` + `ansible-lint` | PASS (perfil `production`) |
| CI GitHub | [Historial de FlowState CI/CD](https://github.com/rodr1go258/FLOWSTATE_7_DE_NOVIEMBRE/actions/workflows/pipeline.yml) | Consulta el resultado del commit de entrega |
| Docker Compose | `docker compose up -d --build` | db/migrate/api/web OK |

---

## 9. Exclusiones

- **Seguridad**: pruebas de penetración, análisis de vulnerabilidades y RLS no
  forman parte de esta entrega.
- **Regresión**: no se ejecuta una suite de regresión histórica; el smoke de API,
  la integración y los E2E cubren los flujos críticos actuales.
