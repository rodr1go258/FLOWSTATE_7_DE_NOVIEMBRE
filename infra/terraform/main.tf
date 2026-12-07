# ─────────────────────────────────────────────────────────────────────────────
# Oracle Cloud Infrastructure (OCI)
# VCN + subredes públicas + security list + VM Ubuntu 24.04 + IP pública
# ─────────────────────────────────────────────────────────────────────────────

data "oci_identity_availability_domains" "ads" {
  compartment_id = var.tenancy_ocid
}

# Imagen oficial de Canonical Ubuntu 24.04 LTS para el shape elegido.
# Las imágenes de plataforma se listan siempre desde el compartimento raíz
# (tenancy), aunque la instancia se cree en un compartimento hijo.
data "oci_core_images" "ubuntu" {
  compartment_id           = var.tenancy_ocid
  operating_system         = "Canonical Ubuntu"
  operating_system_version = "24.04"
  shape                    = var.instance_shape
  sort_by                  = "TIMECREATED"
  sort_order               = "DESC"
}

# Si no se aporta una clave pública, Terraform crea un par RSA y publica la
# privada como output sensible para que Ansible pueda conectarse.
resource "tls_private_key" "generated" {
  count     = var.ssh_public_key == "" ? 1 : 0
  algorithm = "RSA"
  rsa_bits  = 4096
}

locals {
  compartment_id = var.compartment_ocid != "" ? var.compartment_ocid : var.tenancy_ocid

  public_key = var.ssh_public_key != "" ? var.ssh_public_key : tls_private_key.generated[0].public_key_openssh

  availability_domain = var.availability_domain != "" ? var.availability_domain : data.oci_identity_availability_domains.ads.availability_domains[0].name

  image_id = data.oci_core_images.ubuntu.images[0].id

  # Etiqueta DNS válida para OCI: alfanumérica, empieza por letra y máx. 15.
  # Se añade un sufijo derivado de la tenencia para que sea única en ella.
  dns_label = substr("${replace(var.project_name, "-", "")}${substr(sha1(var.tenancy_ocid), 0, 4)}", 0, 15)

  # "app.midominio.com" -> "app"; dominio apex -> "@".
  record_label = var.cloudflare_record_name != "" ? var.cloudflare_record_name : (
    length(split(".", var.domain_name)) > 2 ? split(".", var.domain_name)[0] : "@"
  )
  manage_dns = var.domain_name != "" && var.cloudflare_zone_id != "" && var.cloudflare_api_token != ""

  common_tags = merge(
    {
      Project     = var.project_name
      Environment = "production"
      ManagedBy   = "terraform"
    },
    var.tags,
  )

  user_data = <<-EOF
    #!/bin/bash
    set -euxo pipefail
    export DEBIAN_FRONTEND=noninteractive
    apt-get update -y
    apt-get install -y python3 python3-apt
  EOF
}

# ─────────────────────────────────────────────────────────────────────────────
# Red: VCN, gateway, tabla de rutas y security list
# ─────────────────────────────────────────────────────────────────────────────

resource "oci_core_vcn" "main" {
  compartment_id = local.compartment_id
  cidr_blocks    = [var.vcn_cidr]
  display_name   = "${var.project_name}-vcn"
  dns_label      = local.dns_label
  freeform_tags  = local.common_tags
}

resource "oci_core_internet_gateway" "main" {
  compartment_id = local.compartment_id
  vcn_id         = oci_core_vcn.main.id
  display_name   = "${var.project_name}-igw"
  enabled        = true
  freeform_tags  = local.common_tags
}

resource "oci_core_route_table" "public" {
  compartment_id = local.compartment_id
  vcn_id         = oci_core_vcn.main.id
  display_name   = "${var.project_name}-public-rt"
  freeform_tags  = local.common_tags

  route_rules {
    destination       = "0.0.0.0/0"
    destination_type  = "CIDR_BLOCK"
    network_entity_id = oci_core_internet_gateway.main.id
    description       = "Salida a Internet"
  }
}

resource "oci_core_security_list" "public" {
  compartment_id = local.compartment_id
  vcn_id         = oci_core_vcn.main.id
  display_name   = "${var.project_name}-security-list"
  freeform_tags  = local.common_tags

  egress_security_rules {
    protocol    = "all"
    destination = "0.0.0.0/0"
    description = "Salida total"
  }

  ingress_security_rules {
    protocol    = "6" # TCP
    source      = var.ssh_allowed_cidr
    description = "SSH"

    tcp_options {
      min = 22
      max = 22
    }
  }

  ingress_security_rules {
    protocol    = "6" # TCP
    source      = "0.0.0.0/0"
    description = "HTTP"

    tcp_options {
      min = 80
      max = 80
    }
  }

  ingress_security_rules {
    protocol    = "6" # TCP
    source      = "0.0.0.0/0"
    description = "HTTPS"

    tcp_options {
      min = 443
      max = 443
    }
  }

  ingress_security_rules {
    protocol    = "6" # TCP
    source      = var.vnc_allowed_cidr
    description = "noVNC"

    tcp_options {
      min = 6080
      max = 6080
    }
  }

  ingress_security_rules {
    protocol    = "6" # TCP
    source      = var.vnc_allowed_cidr
    description = "VNC"

    tcp_options {
      min = 5900
      max = 5900
    }
  }

  ingress_security_rules {
    protocol    = "1" # ICMP
    source      = "0.0.0.0/0"
    description = "Path MTU Discovery"

    icmp_options {
      type = 3
      code = 4
    }
  }
}

resource "oci_core_subnet" "public" {
  count = length(var.public_subnet_cidrs)

  compartment_id = local.compartment_id
  vcn_id         = oci_core_vcn.main.id
  cidr_block     = var.public_subnet_cidrs[count.index]
  display_name   = "${var.project_name}-public-subnet-${count.index + 1}"
  dns_label      = "public${count.index + 1}"

  route_table_id             = oci_core_route_table.public.id
  security_list_ids          = [oci_core_security_list.public.id]
  prohibit_public_ip_on_vnic = false

  freeform_tags = local.common_tags
}

# ─────────────────────────────────────────────────────────────────────────────
# Cómputo: VM Ubuntu 24.04 con IP pública efímera
# ─────────────────────────────────────────────────────────────────────────────

resource "oci_core_instance" "vm" {
  availability_domain = local.availability_domain
  compartment_id      = local.compartment_id
  display_name        = "${var.project_name}-vm"
  shape               = var.instance_shape

  # shape_config solo aplica a shapes flexibles (p. ej. VM.Standard.A1.Flex).
  dynamic "shape_config" {
    for_each = can(regex("Flex", var.instance_shape)) ? [1] : []

    content {
      ocpus         = var.instance_ocpus
      memory_in_gbs = var.instance_memory_gbs
    }
  }

  create_vnic_details {
    subnet_id        = oci_core_subnet.public[0].id
    display_name     = "${var.project_name}-vnic"
    hostname_label   = local.dns_label
    assign_public_ip = true
  }

  source_details {
    source_type             = "image"
    source_id               = local.image_id
    boot_volume_size_in_gbs = var.boot_volume_size_gbs
  }

  metadata = {
    ssh_authorized_keys = local.public_key
    user_data           = base64encode(local.user_data)
  }

  freeform_tags = local.common_tags

  # Evita recrear la VM cuando se publica una imagen nueva.
  lifecycle {
    ignore_changes = [source_details[0].source_id]
  }
}

# ─────────────────────────────────────────────────────────────────────────────
# DNS: registro A en Cloudflare apuntando a la IP pública de la VM
# ─────────────────────────────────────────────────────────────────────────────
# Cloudflare debe usar SSL/TLS "Full" (el origen usa un certificado
# autofirmado generado por Ansible) o desactivar el proxy con
# cloudflare_proxied = false.
resource "cloudflare_record" "app" {
  count = local.manage_dns ? 1 : 0

  zone_id = var.cloudflare_zone_id
  name    = local.record_label
  type    = "A"
  value   = oci_core_instance.vm.public_ip
  proxied = var.cloudflare_proxied
  ttl     = var.cloudflare_proxied ? 1 : var.dns_ttl
  comment = "FlowState (${var.project_name}) gestionado por Terraform"
}
