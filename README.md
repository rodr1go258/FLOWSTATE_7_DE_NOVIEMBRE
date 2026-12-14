# FlowState

Aplicación de gestión del conocimiento personal con notas enlazadas, metas,
tareas, equipos y escritorio remoto. Monorepo con frontend Next.js, backend Go y
PostgreSQL, desplegado automáticamente en Oracle Cloud con Terraform, Ansible y
Cloudflare.

## Stack

| Capa | Tecnología |
|---|---|
| Frontend | Next.js 16 (React 19), TypeScript, Tailwind |
| Backend | Go 1.26 + Gin |
| Base de datos | PostgreSQL 16 |
| Pruebas | Go test, Vitest, Playwright, Cypress (BDD), k6 |
| Contenedores | Docker + Docker Compose |
| Infraestructura | Terraform (Oracle Cloud + Cloudflare) |
| Configuración | Ansible (Ubuntu 24.04) |
| CI/CD | GitHub Actions |
| DNS/TLS | Cloudflare (SSL/TLS Full) |

## Estructura

```
.
├── apps/
│   ├── api/                 # Backend Go + Gin
│   │   ├── cmd/server/      # Punto de entrada
│   │   ├── internal/        # Config, handlers, servicios, repositorios
│   │   └── integration/     # Pruebas de integración (PostgreSQL real)
│   └── web/                 # Frontend Next.js
│       ├── app/             # Rutas y páginas
│       ├── src/             # Componentes, lib y tests unitarios
│       ├── e2e/             # Pruebas E2E de Playwright
│       └── cypress/         # Pruebas BDD (UI + API)
├── migrations/              # Esquema PostgreSQL
├── infra/
│   ├── terraform/           # VCN, subredes, VM OCI, IP pública y DNS Cloudflare
│   └── ansible/             # Docker, firewall, VNC y despliegue
├── deploy/nginx/            # Configuración de Nginx para producción
├── docker-compose.yml       # Stack de desarrollo
├── docker-compose.prod.yml  # Stack de producción
├── .github/workflows/       # Pipeline CI/CD + CodeQL
├── docs/                    # Documentación técnica
├── TESTING.md               # Estrategia y comandos de pruebas
└── .env.example             # Variables de entorno de ejemplo
```

## Requisitos

- Docker Engine/Desktop con Compose v2.
- Go 1.26+ (solo si ejecutas la API fuera de Docker).
- Node.js 20+ (solo si ejecutas la web fuera de Docker).
- Opcional: Terraform 1.9+, Ansible 2.17+ para desplegar infraestructura.

## Inicio rápido (local con Docker)

```bash
cp .env.example .env
# edita .env con DATABASE_URL, JWT_SECRET y, si usas correo, GMAIL_*

docker compose up -d --build
docker compose ps
```

Servicios y URLs:

- Web: `http://localhost:3000`
- API: `http://localhost:8080` (`/healthz`, `/swagger/`, `/openapi.json`)
- PostgreSQL: `localhost:5433`

Verificación:

```bash
curl http://localhost:8080/healthz
curl -I http://localhost:3000/welcome
```

### Ejecución sin Docker

```bash
# API
cd apps/api
go run ./cmd/server

# Web (en otra terminal)
cd apps/web
npm ci
npm run dev
```

La web usa un backend mock por defecto (`NEXT_PUBLIC_USE_REAL_API=false`). Para
usar la API real, define `NEXT_PUBLIC_USE_REAL_API=true` y
`NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1`.

## Pruebas

```bash
# API: unitarias
cd apps/api
go test ./...

# API: integración (requiere PostgreSQL)
export INTEGRATION_DATABASE_URL='postgresql://flowstate:flowstate@localhost:5432/flowstate?sslmode=disable'
go test -tags=integration ./integration/... -count=1 -v

# Web: unitarias
cd apps/web
npm run test
npx tsc --noEmit

# Web: E2E
npx playwright install chromium
npx playwright test --project=chromium
```

Conteos actuales: **15 unitarias Go**, **40 unitarias web**, **20 de
integración** y **17 E2E**. Consulta `TESTING.md` para el detalle completo y los
comandos de smoke, Cypress y k6.

## CI/CD

El pipeline `.github/workflows/pipeline.yml`:

- `push` a `dev` → unitarias + integración + E2E + lint de Terraform/Ansible.
- `push` a `main` → pruebas + build/push a Docker Hub + Terraform + Ansible +
  Cloudflare + smoke test.
- `workflow_dispatch` → `deploy`, `destroy` o `tests-only`.

El estado de Terraform se conserva cifrado en el artefacto `tfstate-encrypted`, y `destroy` elimina
la VM, la red, la IP pública y el registro DNS.

Requisitos de configuración (secretos y variables) y el detalle de cada job
están en **`docs/INFRASTRUCTURE.md`**.

## Dominio y TLS

Si `DOMAIN_NAME` está vacío, el pipeline inicia un Cloudflare Quick Tunnel
en la VM y muestra la URL HTTPS en el resumen de GitHub Actions. Esta URL
de demostración cambia cuando se reinicia el túnel.

Terraform crea el registro `A` en Cloudflare apuntando a la IP pública de la
instancia en Oracle Cloud. Como el origen usa un certificado autofirmado
generado por Ansible, configura Cloudflare en **SSL/TLS → Full** (no *Full
strict*). Si desactivas el proxy (`cloudflare_proxied=false`), el dominio
apuntará directamente a la IP.

## documentación

- **`docs/INFRASTRUCTURE.md`** — arquitectura, pipeline, Terraform, Ansible,
  Cloudflare, destrucción y solución de problemas.
- **`TESTING.md`** — estrategia y comandos de pruebas.
- **`DEPLOYMENT.md`** — despliegue en Render/Vercel e InsForge.
- **`apps/web/README.md`** — detalles del frontend.

## Notas

- No commitees `.env`, `terraform.tfvars`, `*.tfstate` ni claves privadas.
- El proyecto usa PostgreSQL; en producción las migraciones se aplican al
  arrancar el contenedor `migrate`.

### Resumen semanal de equipos con Hadoop

En **Progresión**, elegí el equipo al crear la meta. Al crear una tarea, seleccioná esa meta y, si corresponde, una fecha de vencimiento. El buzón muestra el resumen a los miembros que pertenecían al equipo al cierre y siguen siendo miembros cuando se envía.

Para activar el servicio junto al proyecto local con PostgreSQL y la API real:

```sh
docker compose -f docker-compose.yml -f docker-compose.weekly.yml up -d --build weekly-report
```

En producción, GitHub Actions publica la imagen del resumen junto a la API y la web. El Compose de producción activa el trabajador automáticamente. También se puede ejecutar `bash services/weekly-report/run.sh --once` en un host con Hadoop Streaming, Java, Python 3 y el cliente PostgreSQL configurado mediante las variables habituales de libpq.

La semana cierra el lunes a las 00:00 de Bolivia. El trabajador revisa los cierres pendientes cada 15 minutos. Hadoop MapReduce cuenta cada tarea completada una sola vez por equipo y semana. Una tarea vencida es la que seguía abierta al cierre y cuya fecha límite ya había pasado. Las tareas personales quedan excluidas. El primer resumen registra las finalizaciones observadas desde la activación. El servicio conserva el estado inicial de las tareas para contar también las vencidas que ya existían.
