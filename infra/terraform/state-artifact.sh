#!/usr/bin/env bash
set -euo pipefail

: "${TERRAFORM_STATE_PASSPHRASE:?Falta secrets.TERRAFORM_STATE_PASSPHRASE}"
: "${RUNNER_TEMP:?Falta RUNNER_TEMP}"
umask 077
state=infra/terraform/terraform.tfstate
gpg_options=(--batch --yes --pinentry-mode loopback --passphrase-fd 0 --no-symkey-cache)

case "${1:-}" in
  save)
    printf '%s\n' "$TERRAFORM_STATE_PASSPHRASE" |
      gpg "${gpg_options[@]}" --symmetric --cipher-algo AES256 \
        --output "$RUNNER_TEMP/terraform.tfstate.gpg" "$state"
    ;;
  restore)
    printf '%s\n' "$TERRAFORM_STATE_PASSPHRASE" |
      gpg "${gpg_options[@]}" --decrypt \
        --output "$state" "$RUNNER_TEMP/tfstate/terraform.tfstate.gpg"
    ;;
  *)
    printf 'Uso: %s save|restore\n' "$0" >&2
    exit 2
    ;;
esac
