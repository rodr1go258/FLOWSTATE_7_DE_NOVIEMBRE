output "public_ip" {
  description = "IP pública de la VM en Oracle Cloud."
  value       = oci_core_instance.vm.public_ip
}

output "instance_id" {
  description = "OCID de la instancia de cómputo."
  value       = oci_core_instance.vm.id
}

output "public_subnet_ids" {
  description = "OCIDs de las subredes públicas creadas."
  value       = oci_core_subnet.public[*].id
}

output "vcn_id" {
  description = "OCID de la VCN."
  value       = oci_core_vcn.main.id
}

output "ssh_user" {
  description = "Usuario SSH de la imagen Ubuntu."
  value       = "ubuntu"
}

output "ssh_private_key" {
  description = "Clave privada generada por Terraform (vacía si se aportó ssh_public_key)."
  value       = try(tls_private_key.generated[0].private_key_openssh, "")
  sensitive   = true
}

output "domain_url" {
  description = "URL pública de la aplicación."
  value       = var.domain_name != "" ? "https://${var.domain_name}" : "http://${oci_core_instance.vm.public_ip}"
}

output "vnc_url" {
  description = "URL de noVNC expuesta por la VM."
  value       = "http://${oci_core_instance.vm.public_ip}:6080/vnc.html"
}

output "cloudflare_record_name" {
  description = "Nombre del registro DNS creado (vacío si no se gestiona DNS)."
  value       = length(cloudflare_record.app) > 0 ? cloudflare_record.app[0].name : ""
}
