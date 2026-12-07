# ─────────────────────────────────────────────────────────────────────────────
# Autenticación OCI (API Key)
# ─────────────────────────────────────────────────────────────────────────────

variable "tenancy_ocid" {
  description = "OCID de la tenencia de Oracle Cloud."
  type        = string
}

variable "user_ocid" {
  description = "OCID del usuario que ejecuta Terraform."
  type        = string
}

variable "fingerprint" {
  description = "Fingerprint de la API key del usuario OCI."
  type        = string
}

variable "private_key" {
  description = "Contenido PEM de la API key (para CI). Si está vacío se lee private_key_path."
  type        = string
  default     = ""
  sensitive   = true
}

variable "private_key_path" {
  description = "Ruta local al archivo PEM de la API key de OCI."
  type        = string
  default     = "~/.oci/oci_api_key.pem"
}

variable "oci_config_file" {
  description = "Ruta a un archivo de configuración OCI (modo local). Vacío = credenciales explícitas (CI)."
  type        = string
  default     = ""
}

variable "config_file_profile" {
  description = "Perfil dentro de oci_config_file a usar."
  type        = string
  default     = ""
}

variable "region" {
  description = "Región de Oracle Cloud Infrastructure (debe ser la región home de la tenancy)."
  type        = string
  default     = "sa-saopaulo-1"
}

variable "compartment_ocid" {
  description = "OCID del compartimento. Vacío = compartimento raíz (tenancy)."
  type        = string
  default     = ""
}

# ─────────────────────────────────────────────────────────────────────────────
# Cómputo
# ─────────────────────────────────────────────────────────────────────────────

variable "availability_domain" {
  description = "Availability Domain. Vacío = la primera disponible."
  type        = string
  default     = ""
}

variable "project_name" {
  description = "Prefijo usado para nombrar todos los recursos."
  type        = string
  default     = "flowstate"

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{1,30}$", var.project_name))
    error_message = "project_name debe usar minúsculas, números y guiones (2-31 caracteres)."
  }
}

variable "instance_shape" {
  description = "Shape de la instancia. A1.Flex es ARM (free tier); E2.1.Micro es AMD (1 GB)."
  type        = string
  default     = "VM.Standard.A1.Flex"
}

variable "instance_ocpus" {
  description = "OCPUs para shapes flexibles."
  type        = number
  default     = 2

  validation {
    condition     = var.instance_ocpus > 0
    error_message = "instance_ocpus debe ser mayor que 0."
  }
}

variable "instance_memory_gbs" {
  description = "Memoria en GiB para shapes flexibles."
  type        = number
  default     = 12

  validation {
    condition     = var.instance_memory_gbs > 0
    error_message = "instance_memory_gbs debe ser mayor que 0."
  }
}

variable "boot_volume_size_gbs" {
  description = "Tamaño del volumen de arranque en GiB."
  type        = number
  default     = 50
}

# ─────────────────────────────────────────────────────────────────────────────
# Red
# ─────────────────────────────────────────────────────────────────────────────

variable "vcn_cidr" {
  description = "CIDR de la VCN."
  type        = string
  default     = "10.20.0.0/16"
}

variable "public_subnet_cidrs" {
  description = "CIDRs de las subredes públicas. Se crea una subred por CIDR."
  type        = list(string)
  default     = ["10.20.10.0/24", "10.20.11.0/24"]

  validation {
    condition     = length(var.public_subnet_cidrs) >= 1
    error_message = "Debe definirse al menos una subred pública."
  }
}

variable "ssh_public_key" {
  description = "Clave pública SSH existente. Vacío = Terraform genera un par RSA y expone la privada."
  type        = string
  default     = ""
  sensitive   = true
}

variable "ssh_allowed_cidr" {
  description = "CIDR autorizado para SSH (22/tcp)."
  type        = string
  default     = "0.0.0.0/0"
}

variable "vnc_allowed_cidr" {
  description = "CIDR autorizado para noVNC (6080/tcp) y VNC (5900/tcp)."
  type        = string
  default     = "0.0.0.0/0"
}

# ─────────────────────────────────────────────────────────────────────────────
# Cloudflare
# ─────────────────────────────────────────────────────────────────────────────

variable "domain_name" {
  description = "Dominio completo a publicar, p. ej. app.midominio.com. Vacío = no se crea registro DNS."
  type        = string
  default     = ""
}

variable "cloudflare_zone_id" {
  description = "Zone ID de Cloudflare. Necesario junto con el token para crear el registro A."
  type        = string
  default     = ""
}

variable "cloudflare_api_token" {
  description = "API token de Cloudflare con permiso DNS:Edit sobre la zona."
  type        = string
  default     = ""
  sensitive   = true
}

variable "cloudflare_record_name" {
  description = "Nombre del registro DNS (p. ej. app o @). Vacío = se deriva de domain_name."
  type        = string
  default     = ""
}

variable "cloudflare_proxied" {
  description = "Si el registro se publica detrás del proxy de Cloudflare."
  type        = bool
  default     = true
}

variable "dns_ttl" {
  description = "TTL del registro DNS cuando no está proxied."
  type        = number
  default     = 120
}

variable "tags" {
  description = "Etiquetas adicionales (freeform tags) para los recursos OCI."
  type        = map(string)
  default     = {}
}
