# Infraestructura y CI/CD — FlowState

Este documento describe la arquitectura de despliegue, el pipeline de GitHub
Actions, la infraestructura como código (Terraform), la configuración del
servidor (Ansible) y la publicación del dominio mediante Cloudflare.

El objetivo del flujo es el siguiente:

- Cada `push` a `dev` ejecuta **pruebas unitarias, de integración y E2E**.
- Cada `push` a `main` ejecuta las pruebas, **construye y publica** las imágenes
  Docker, **crea la VM** con Terraform, **la configura el servidor** con Ansible
  y **publica la aplicación** en un dominio de Cloudflare.
- Desde `workflow_dispatch` se puede lanzar manualmente `deploy`, `destroy` o
  `tests-only`.

```
┌────────────────────────────────────────────────────────────────────────────┐
│                              GitHub Actions                                │
│                                                                            │
│  push dev ─────► unit-tests ──┐                                            │
│  pull_request ─► integration ─┼──► (solo main) build-push ──► deploy       │
│                  e2e-tests ───┤        │                        │          │
│                  infra-lint ──┘        ▼                        ▼          │
│                                   Docker Hub          Terraform + Ansible  │
│                                  (api + web)          + Cloudflare DNS     │
└────────────────────────────────────────────────────────────────────────────┘
                                                                  │
                                                                  ▼
                                            ┌──────────────────────────────────┐
                                            │  VM Ubuntu 24.04 (OCI Compute)  │
                                            │  ┌────────┐  ┌─────┐  ┌───────┐  │
                                            │  │ Nginx  │─►│ API │─►│ Postgres│ │
                                            │  │ :80/443│  │ Go  │  │  16    │ │
                                            │  └───┬────┘  └─────┘  └───────┘  │
                                            │      └──────► Next.js :3000      │
                                            │  Xvfb + XFCE + x11vnc + noVNC    │
                                            └──────────────────────────────────┘
                                                      ▲
                                                      │ Cloudflare (proxy + TLS)
                                                      │
                                              https://tu-dominio.com
```

---

## 1. Componentes

| Componente | Tecnología | Dónde vive |
|---|---|---|
| Frontend | Next.js 16 (React 19) | Contenedor `web` |
| Backend | Go 1.26 + Gin | Contenedor `api` |
| Base de datos | PostgreSQL 16 | Contenedor `db` + volumen `pgdata` |
| Proxy / TLS | Nginx 1.27 | Contenedor `nginx` (puertos 80/443) |
| Escritorio remoto | Xvfb + XFCE + x11vnc + noVNC | Servicios systemd en la VM |
| Infraestructura | Terraform (Oracle Cloud + Cloudflare + TLS) | `infra/terraform/` |
| Configuración | Ansible | `infra/ansible/` |
| Orquestación | Docker Compose | `docker-compose.prod.yml` |
| CI/CD | GitHub Actions | `.github/workflows/pipeline.yml` |

La aplicación se sirve a través de Nginx:

- `/api/v1/`, `/healthz`, `/openapi.json` y `/swagger/` → API Go (`:8080`).
- `/` → Next.js (`:3000`).

El certificado de origen es **autofirmado** (lo genera Ansible). Por ese motivo
Cloudflare debe configurarse con SSL/TLS en modo **Full** (no "Full (strict)").

---

## 2. Pipeline de GitHub Actions

Archivo: `.github/workflows/pipeline.yml`.

### 2.1 Disparadores

| Evento | Rama / entrada | Jobs que se ejecutan |
|---|---|---|
| `push` | `dev` | `unit-tests`, `integration-tests`, `e2e-tests`, `infra-lint` |
| `push` | `main` | todos los anteriores + `build-push` + `deploy` |
| `pull_request` | `dev`, `main` | pruebas |
| `workflow_dispatch` | `tests-only` | pruebas |
| `workflow_dispatch` | `deploy` | pruebas + `build-push` + `deploy` |
| `workflow_dispatch` | `destroy` | `destroy` |

### 2.2 Jobs

| Job | Qué hace |
|---|---|
| `unit-tests` | `go build`, `go vet`, `go test`; `npm ci`, `tsc --noEmit`, Vitest y build de Next.js |
| `integration-tests` | Levanta un servicio PostgreSQL 16 y ejecuta `go test -tags=integration ./integration/...` |
| `e2e-tests` | Instala Chromium y ejecuta Playwright contra el backend mock; sube el reporte como artefacto |
| `infra-lint` | `terraform fmt`/`init`/`validate` y `ansible-playbook --syntax-check` + `ansible-lint` |
| `build-push` | Publica `flowstate-api` y `flowstate-web` en Docker Hub (tags `latest` y `${{ github.sha }}`) |
| `deploy` | `terraform apply` (Oracle Cloud + Cloudflare), Ansible, smoke test y subida del estado Terraform |
| `destroy` | Descarga el estado y ejecuta `terraform destroy` |

El workflow cifra el estado de Terraform con GPG antes de guardarlo como
artefacto `tfstate-encrypted` (retención de 90 días). Cada `deploy` o `destroy`
recupera el último artefacto disponible y lo abre con
`TERRAFORM_STATE_PASSPHRASE`. Conserva la frase de cifrado mientras haya
infraestructura administrada con ese estado.

### 2.3 Concurrencia

En `main`, los despliegues y la destrucción comparten el mismo grupo de
concurrencia y esperan a que termine la ejecución activa. En las demás ramas,
un nuevo push puede cancelar una ejecución anterior.

---

## 3. Secretos y variables de GitHub

Configura en **Settings → Secrets and variables → Actions**.

### 3.1 Secretos obligatorios

| Secreto | Uso |
|---|---|
| `DOCKERHUB_USERNAME` | Usuario de Docker Hub |
| `DOCKERHUB_TOKEN` | Token/contraseña de Docker Hub |
| `OCI_TENANCY_OCID` | OCID de la tenencia de Oracle Cloud |
| `OCI_USER_OCID` | OCID del usuario que ejecuta Terraform |
| `OCI_FINGERPRINT` | Fingerprint de la API key del usuario |
| `OCI_PRIVATE_KEY` | Contenido PEM de la API key (multilínea) |
| `OCI_COMPARTMENT_OCID` | Compartment donde crear los recursos |
| `CLOUDFLARE_ZONE_ID` | Zone ID cuando se usa un dominio propio |
| `CLOUDFLARE_API_TOKEN` | Token con permiso `DNS:Edit` cuando se usa un dominio propio |
| `JWT_SECRET` | Firma de tokens de la API (mín. 32 caracteres) |
| `POSTGRES_PASSWORD` | Contraseña de PostgreSQL en producción |
| `TERRAFORM_STATE_PASSPHRASE` | Frase de cifrado del estado de Terraform, generada aleatoriamente |
| `VNC_PASSWORD` | Contraseña de VNC y noVNC (VNC usa los primeros 8 caracteres) |

### 3.2 Secretos opcionales

| Secreto | Uso |
|---|---|
| `GMAIL_USER` | Cuenta SMTP de Gmail |
| `GMAIL_APP_PASSWORD` | Contraseña de aplicación de Gmail |
| `AUTH_EMAIL_FROM` | Remitente de los códigos de verificación |
| `AUTH_EMAIL_SECRET` | Secreto compartido API ↔ Next.js para el envío de códigos |
| `GOOGLE_CLIENT_ID` | Login con Google |
| `OPENROUTER_API_KEY` | Funciones de IA |

### 3.3 Variables (no secretas)

| Variable | Obligatoria | Por defecto | Uso |
|---|---|---|---|
| `DOMAIN_NAME` | Sí | — | Dominio completo, p. ej. `app.midominio.com` |
| `OCI_REGION` | No | `sa-saopaulo-1` | Región de Oracle Cloud (debe ser la región home de la tenancy) |
| `OCI_INSTANCE_SHAPE` | No | `VM.Standard.A1.Flex` | Shape de la VM (ARM free tier) |
| `OCI_INSTANCE_OCPUS` | No | `2` | OCPUs para shapes flexibles |
| `OCI_INSTANCE_MEMORY_GBS` | No | `12` | Memoria en GiB para shapes flexibles |
| `SSH_ALLOWED_CIDR` | No | `0.0.0.0/0` | Origen permitido para SSH (22) |
| `VNC_ALLOWED_CIDR` | No | `0.0.0.0/0` | Origen permitido para noVNC/VNC (6080/5900) |

> **Recomendación:** restringe `SSH_ALLOWED_CIDR` y `VNC_ALLOWED_CIDR` a tu IP
> para reducir la superficie de exposición.

### 3.4 Entorno `production`

El job `deploy` y `destroy` usan `environment: production`. Puedes añadir
reglas de protección (revisores obligatorios) en **Settings → Environments**.

---

## 4. Terraform (Oracle Cloud + Cloudflare)

Directorio: `infra/terraform/`.

### 4.1 Autenticación en Oracle Cloud

Terraform usa el provider `oracle/oci` con autenticación por **API Key**:

1. En la consola de OCI: **Profile → My profile → API keys → Add API key**.
2. Genera el par de claves y descarga la **private key** (por ejemplo a
   `~/.oci/oci_api_key.pem`).
3. Copia el **fingerprint** que muestra la consola.
4. Anota el **tenancy OCID**, tu **user OCID**, la **región** y el
   **compartment OCID**.

En local, `versions.tf` lee la clave desde `private_key_path`. En GitHub Actions
se pasa el PEM completo mediante la variable `TF_VAR_private_key`.

### 4.2 Archivos

| Archivo | Contenido |
|---|---|
| `versions.tf` | Providers OCI (`~> 6.0`), Cloudflare (`~> 4.40`) y TLS (`~> 4.0`) |
| `variables.tf` | Autenticación OCI, cómputo, red, SSH, dominio y Cloudflare |
| `main.tf` | VCN, subredes, Internet Gateway, ruta, security list, instancia y DNS |
| `outputs.tf` | `public_ip`, `public_subnet_ids`, `vcn_id`, `domain_url`, `ssh_private_key`, `vnc_url` |
| `terraform.tfvars.example` | Ejemplo de valores locales |

### 4.3 Recursos creados

- **VCN** `10.20.0.0/16` con DNS interno habilitado.
- **2 subredes públicas** `10.20.10.0/24` y `10.20.11.0/24` en la misma VCN. La
  VM se crea en la primera.
- **Internet Gateway** y **route table** con ruta `0.0.0.0/0`.
- **Security List** con ingress 22, 80, 443, 6080 y 5900; egress total; ICMP
  tipo 3/código 4 para path MTU.
- **Clave SSH**: si `ssh_public_key` está vacío, Terraform genera un par RSA
  4096 y expone la privada mediante el output sensible `ssh_private_key`.
- **Instancia Ubuntu 24.04 LTS** con shape `VM.Standard.A1.Flex` (ARM free tier)
  por defecto, 2 OCPUs y 12 GiB de RAM. `shape_config` solo se aplica a shapes
  flexibles.
- **IP pública** asignada a la VNIC primaria (`assign_public_ip = true`).
- **Registro A de Cloudflare** (opcional): solo se crea si `domain_name`,
  `cloudflare_zone_id` y `cloudflare_api_token` están informados.

La instancia usa `ignore_changes = [source_details[0].source_id]` para no
recrearse cuando se publica una imagen nueva de Ubuntu.

> Las imágenes Docker deben ser multi-arquitectura (`linux/amd64,linux/arm64`)
> porque el shape por defecto es ARM. El pipeline lo hace con QEMU + Buildx.

### 4.4 Uso local

```bash
cd infra/terraform
cp terraform.tfvars.example terraform.tfvars   # ajusta valores y OCIDs
terraform init
terraform validate
terraform fmt -check -recursive
terraform plan
terraform apply -auto-approve
```

Salidas útiles:

```bash
terraform output public_ip
terraform output public_subnet_ids
terraform output domain_url
terraform output vnc_url
terraform output -raw ssh_private_key > key.pem   # solo si Terraform generó la clave
```

Para destruir todo:

```bash
terraform destroy -auto-approve
```

> `terraform.tfvars`, `*.tfstate`, `.terraform/` y las claves PEM están
> ignorados por Git. Nunca subas claves privadas al repositorio.

### 4.5 Variables principales

| Variable | Por defecto | Descripción |
|---|---|---|
| `tenancy_ocid` | — | OCID de la tenencia (obligatorio) |
| `user_ocid` | — | OCID del usuario (obligatorio) |
| `fingerprint` | — | Fingerprint de la API key (obligatorio) |
| `private_key_path` | `~/.oci/oci_api_key.pem` | Ruta local al PEM |
| `private_key` | `""` | PEM en línea para CI (sustituye a la ruta) |
| `region` | `sa-saopaulo-1` | Región de OCI (home de la tenancy) |
| `compartment_ocid` | `""` | Compartment; vacío = tenancy |
| `project_name` | `flowstate` | Prefijo de recursos |
| `instance_shape` | `VM.Standard.A1.Flex` | Shape de la VM |
| `instance_ocpus` | `2` | OCPUs (shapes flexibles) |
| `instance_memory_gbs` | `12` | Memoria en GiB (shapes flexibles) |
| `boot_volume_size_gbs` | `50` | Volumen de arranque (GiB) |
| `vcn_cidr` | `10.20.0.0/16` | CIDR de la VCN |
| `public_subnet_cidrs` | `["10.20.10.0/24", "10.20.11.0/24"]` | CIDRs de las subredes públicas |
| `ssh_allowed_cidr` | `0.0.0.0/0` | Origen SSH |
| `vnc_allowed_cidr` | `0.0.0.0/0` | Origen VNC/noVNC |
| `domain_name` | `""` | Dominio a publicar |
| `cloudflare_zone_id` | `""` | Zone ID de Cloudflare |
| `cloudflare_api_token` | `""` | Token DNS de Cloudflare |
| `cloudflare_proxied` | `true` | Proxy naranja de Cloudflare |

---

## 5. Ansible (configuración de la VM)

Directorio: `infra/ansible/`.

### 5.1 Estructura

```
infra/ansible/
├── ansible.cfg
├── inventory.example.ini
├── playbook.yml
├── group_vars/all.yml
└── roles/
    ├── common/     # paquetes base, git, curl, jq, directorio del proyecto
    ├── docker/     # Docker Engine + Compose + daemon.json
    ├── firewall/   # iptables-persistent, puertos 22/80/443/6080/5900
    ├── vnc/        # Xvfb + XFCE + x11vnc + noVNC (systemd)
    └── app/        # clonado, certificado, .env, compose up, healthcheck
```

### 5.2 Orden de roles

1. `common`
2. `docker`
3. `firewall`
4. `vnc`
5. `app`

### 5.3 Variables y secretos

Los secretos se leen de variables de entorno con `lookup('env', ...)`, de modo
que no se escriben en el repositorio ni en la línea de comandos. El pipeline
las inyecta con prefijo `FLOWSTATE_`:

| Variable de entorno | Equivale a |
|---|---|
| `FLOWSTATE_REPO_URL` | URL del repositorio (con token de GitHub) |
| `FLOWSTATE_REPO_VERSION` | Rama/commit a desplegar |
| `FLOWSTATE_SOURCE_MODE` | `git` (clona el repo) o `local` (código ya copiado + build en la VM) |
| `FLOWSTATE_DOMAIN` | Dominio público |
| `FLOWSTATE_DOCKERHUB_USERNAME` | Usuario de Docker Hub |
| `FLOWSTATE_DOCKERHUB_TOKEN` | Token de Docker Hub |
| `FLOWSTATE_IMAGE_TAG` | Tag de las imágenes (SHA del commit) |
| `FLOWSTATE_JWT_SECRET` | Secreto JWT |
| `FLOWSTATE_POSTGRES_PASSWORD` | Contraseña de PostgreSQL |
| `FLOWSTATE_GMAIL_USER` | Cuenta SMTP |
| `FLOWSTATE_GMAIL_APP_PASSWORD` | Contraseña de aplicación |
| `FLOWSTATE_AUTH_EMAIL_FROM` | Remitente de correos |
| `FLOWSTATE_AUTH_EMAIL_SECRET` | Secreto API ↔ web |
| `FLOWSTATE_GOOGLE_CLIENT_ID` | Cliente de Google |
| `FLOWSTATE_OPENROUTER_API_KEY` | Clave de OpenRouter |
| `FLOWSTATE_VNC_PASSWORD` | Contraseña de noVNC |

### 5.4 Uso local

```bash
cd infra/ansible
cp inventory.example.ini inventory.ini   # ajusta IP y clave SSH

pip install "ansible-core>=2.17,<2.19"

export FLOWSTATE_REPO_URL="https://github.com/usuario/flowstate.git"
export FLOWSTATE_JWT_SECRET="..."
export FLOWSTATE_POSTGRES_PASSWORD="..."

ansible-playbook -i inventory.ini playbook.yml
```

El rol `app` genera un certificado autofirmado en
`/opt/flowstate/deploy/nginx/certs/`, escribe `/opt/flowstate/.env` con modo
`0600`, descarga las imágenes y levanta el stack con `docker compose`.

#### Modo local (sin GitHub ni Docker Hub)

Si no hay repositorio remoto ni registro de imágenes, puedes copiar el código
por `rsync` y construir las imágenes ARM en la propia VM. En este modo el rol
`app` no clona ni descarga imágenes: ejecuta
`docker compose -f docker-compose.prod.yml -f docker-compose.build.yml build`.

```bash
# 1. Copiar el proyecto (excluye .git, node_modules, .next, secretos, etc.)
rsync -az --delete \
  --exclude '.git/' --exclude 'node_modules/' --exclude '.next/' \
  --exclude 'infra/terraform/.terraform/' --exclude 'infra/terraform/.oci/' \
  --exclude 'infra/ansible/generated/' --exclude '.env' \
  ./ ubuntu@<IP>:/opt/flowstate/

# 2. Configurar con Ansible en modo local
export FLOWSTATE_SOURCE_MODE=local
export FLOWSTATE_JWT_SECRET="..."
export FLOWSTATE_POSTGRES_PASSWORD="..."
export FLOWSTATE_VNC_PASSWORD="..."
ansible-playbook -i inventory.ini playbook.yml
```

`docker-compose.build.yml` define los `build:` de `api` (`./apps/api`) y `web`
(`./apps/web`, con `NEXT_PUBLIC_USE_REAL_API=true` y
`NEXT_PUBLIC_API_URL=/api/v1`). La imagen resultante conserva el nombre
`${DOCKERHUB_USERNAME}/flowstate-*:${IMAGE_TAG}`, por lo que el resto del stack
no cambia.

> **Contraseña de VNC:** el protocolo RFB solo admite **8 caracteres**. El rol
> usa `FLOWSTATE_VNC_PASSWORD[:8]` y avisa si la variable es más larga. El
> archivo `/etc/flowstate/vnc.pass` se guarda como `ubuntu:ubuntu 0600`, porque
> `x11vnc` se ejecuta con el usuario `ubuntu`; si queda como `root:root`, el
> servidor no puede leerlo y rechaza todas las conexiones
> (`Couldn't read password file`).

### 5.5 Verificación

```bash
# En la VM
docker compose -f /opt/flowstate/docker-compose.prod.yml ps
curl -k https://localhost/healthz
```

El propio playbook espera hasta 30 × 5 s a que `https://127.0.0.1/healthz`
responda `200`.

Escritorio remoto (noVNC):

```bash
curl -s -o /dev/null -w '%{http_code}\n' http://<IP>:6080/vnc.html   # 200
```

- URL: `http://<IP>:6080/vnc.html`
- Contraseña: `FLOWSTATE_VNC_PASSWORD` (solo los 8 primeros caracteres).
- Servicios implicados: `flowstate-xvfb`, `flowstate-desktop`,
  `flowstate-x11vnc` y `flowstate-novnc`.

---

## 6. Cloudflare (dominio y TLS)

> **Si no tienes dominio:** Cloudflare solo gestiona dominios que ya posees y
> hayas añadido a una cuenta. Sin dominio propio puedes:
>
> 1. Seguir usando la IP pública con el certificado autofirmado (actual).
> 2. Registrar un dominio gratuito (p. ej. DuckDNS) y emitir un certificado
>    Let's Encrypt en la VM; no requiere Cloudflare.
> 3. Comprar un dominio y añadirlo a Cloudflare (necesita cuenta y pago del
>    dominio).

### 6.1 Crear el token

1. Entra en **Cloudflare → My Profile → API Tokens → Create Token**.
2. Usa la plantilla **Edit zone DNS**.
3. Permisos: `Zone → DNS → Edit`; recursos: la zona del dominio.
4. Copia el token como secreto `CLOUDFLARE_API_TOKEN`.

El **Zone ID** está en la página de resumen de la zona (`CLOUDFLARE_ZONE_ID`):
**Cloudflare → Websites → elige tu dominio → Overview → API → Zone ID**.

### 6.2 Registro DNS

Terraform crea un registro `A`:

- `domain_name = "app.midominio.com"` → nombre `app`.
- `domain_name = "midominio.com"` → nombre `@` (apex).
- `cloudflare_proxied = true` → TTL automático (`1`).
- `cloudflare_proxied = false` → TTL `dns_ttl` (120 s por defecto) y se usa la
  IP pública de la instancia OCI directamente.

### 6.3 Modo SSL/TLS

El origen usa un certificado **autofirmado**. Configura en
**SSL/TLS → Overview** el modo **Full**:

- **Flexible** rompería el bucle de redirección HTTP→HTTPS.
- **Full (strict)** rechazaría el certificado autofirmado.

Si prefieres `Full (strict)`, sustituye el certificado autofirmado por uno de
Let's Encrypt o un **Cloudflare Origin Certificate**.

### 6.4 Comprobación

```bash
curl -I https://app.midominio.com/
curl https://app.midominio.com/healthz
```

---

## 7. Destruir la infraestructura

Desde GitHub:

1. **Actions → FlowState CI/CD → Run workflow**.
2. Selecciona la rama `main`.
3. Acción: `destroy`.
4. Ejecuta el workflow.

El job `destroy` descarga y descifra el artefacto `tfstate-encrypted` más reciente y ejecuta
`terraform destroy -auto-approve`, eliminando la instancia, IP pública, VCN,
subredes, security list y registro DNS.

Desde local:

```bash
cd infra/terraform
terraform destroy -auto-approve
```

> Si el artefacto `tfstate-encrypted` ya no existe, el job `destroy` fallará. En ese caso
> destruye manualmente desde la consola de Oracle Cloud o vuelve a aplicar con
> el estado local disponible.

---

## 8. Ejecución local del stack de producción

Requisitos: Docker Engine/Desktop con Compose v2.

```bash
cp .env.prod.example .env
# edita .env con valores reales

docker compose -f docker-compose.prod.yml --env-file .env up -d --build
docker compose -f docker-compose.prod.yml ps
```

Servicios:

| Servicio | Imagen | Notas |
|---|---|---|
| `db` | `postgres:16-alpine` | Volumen `pgdata` |
| `migrate` | `postgres:16-alpine` | Aplica el esquema una sola vez |
| `api` | `<usuario>/flowstate-api:<tag>` | Healthcheck `/healthz` |
| `web` | `<usuario>/flowstate-web:<tag>` | Healthcheck `/welcome` |
| `nginx` | `nginx:1.27-alpine` | Expone 80/443 |

Comprobaciones:

```bash
curl -k https://localhost/healthz
curl -k -I https://localhost/welcome
```

> Las imágenes deben existir en Docker Hub. Para construir localmente sin
> publicarlas, usa `docker build -t <usuario>/flowstate-api:latest apps/api` y
> `docker build -t <usuario>/flowstate-web:latest apps/web`.

---

## 9. Solución de problemas

| Síntoma | Causa probable | Solución |
|---|---|---|
| `deploy` falla en "Validar secretos" | Falta una variable/secreto | Revisa `DOMAIN_NAME`, `OCI_*`, `CLOUDFLARE_*`, `JWT_SECRET`, `POSTGRES_PASSWORD` |
| `terraform apply` falla por credenciales | API key, fingerprint u OCID incorrectos | Revisa `OCI_TENANCY_OCID`, `OCI_USER_OCID`, `OCI_FINGERPRINT` y `OCI_PRIVATE_KEY` |
| `terraform apply` falla por capacidad | El shape ARM no tiene capacidad en la región | Prueba otro availability domain o usa `VM.Standard.E4.Flex` / `VM.Standard.E2.1.Micro` |
| Imágenes Docker fallan en la VM | Imagen solo `amd64` en un shape ARM | Publica `linux/amd64,linux/arm64` con QEMU + Buildx |
| Cloudflare devuelve 525/526 | Modo SSL incorrecto | Usa **Full** (no *Full strict*) |
| Bucle de redirección | Modo **Flexible** | Cambia a **Full** |
| Ansible no conecta por SSH | CIDR restringido o clave incorrecta | Ajusta `SSH_ALLOWED_CIDR` y revisa la clave generada |
| `healthz` no responde | Contenedores aún arrancando | Espera; el playbook reintenta 30 veces |
| noVNC rechaza la contraseña | Se enviaron más de 8 caracteres o el archivo no es legible | Usa exactamente 8; verifica `ls -l /etc/flowstate/vnc.pass` (`ubuntu:ubuntu 0600`) |
| noVNC conecta pero se ve negro | El escritorio XFCE aún no arrancó | `systemctl status flowstate-desktop`; reinicia `flowstate-x11vnc` |
| `destroy` no encuentra estado | Artefacto `tfstate-encrypted` caducado | Recupera una copia del estado o elimina los recursos en Oracle Cloud y Cloudflare |
| Playwright falla en CI | Navegador no instalado | El job usa `npx playwright install --with-deps chromium` |

---

## 10. Referencias

- Pipeline: `.github/workflows/pipeline.yml`
- Terraform: `infra/terraform/`
- Ansible: `infra/ansible/`
- Compose de producción: `docker-compose.prod.yml`
- Nginx: `deploy/nginx/flowstate.conf`
- Variables de producción: `.env.prod.example`
- Pruebas: `TESTING.md`
