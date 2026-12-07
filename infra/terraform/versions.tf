terraform {
  required_version = ">= 1.6.0"

  required_providers {
    oci = {
      source  = "oracle/oci"
      version = "~> 8.0"
    }
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "~> 4.40"
    }
    tls = {
      source  = "hashicorp/tls"
      version = "~> 4.0"
    }
  }
}

provider "oci" {
  # Modo local: si se indica un perfil de config, el provider lo usa (como la CLI,
  # con OCI_CONFIG_FILE apuntando al archivo). En CI se usan credenciales explícitas.
  tenancy_ocid        = var.config_file_profile != "" ? null : var.tenancy_ocid
  user_ocid           = var.config_file_profile != "" ? null : var.user_ocid
  fingerprint         = var.config_file_profile != "" ? null : var.fingerprint
  private_key         = var.config_file_profile != "" ? null : (var.private_key != "" ? var.private_key : null)
  private_key_path    = var.config_file_profile != "" ? null : (var.private_key == "" ? var.private_key_path : null)
  config_file_profile = var.config_file_profile != "" ? var.config_file_profile : null
  region              = var.region
}

# El token solo es necesario cuando se gestiona el registro DNS en Cloudflare.
# Con un valor de relleno evitamos que el provider falle si se despliega solo OCI.
provider "cloudflare" {
  # Token ficticio con formato válido cuando no se gestiona DNS (40 caracteres).
  api_token = var.cloudflare_api_token != "" ? var.cloudflare_api_token : "0000000000000000000000000000000000000000"
}
