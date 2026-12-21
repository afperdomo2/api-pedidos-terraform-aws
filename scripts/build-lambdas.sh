#!/usr/bin/env bash
# ==============================================================================
# build-lambdas.sh — compila las Lambdas Go y genera los zips de despliegue.
#
# Uso:
#   ./scripts/build-lambdas.sh                 # compila todas las Lambdas de services/cmd
#   ./scripts/build-lambdas.sh orders-api      # compila solo una Lambda
#
# Salida:
#   build/<lambda>/bootstrap   binario linux/arm64 (runtime provided.al2023)
#   build/<lambda>.zip         zip con "bootstrap" en la raíz (lo que espera Lambda)
#
# Variables opcionales:
#   BUILD_DIR        directorio de salida (default: <repo>/build)
#   LAMBDA_GOOS      default: linux
#   LAMBDA_GOARCH    default: arm64
#
# Notas:
#   - CGO_ENABLED=0 y -tags lambda.norpc producen un binario estático compatible
#     con el runtime provided.al2023 (sin RPC para Lambda runtime API local).
#   - -trimpath y -buildid= hacen el build reproducible entre rutas/máquinas.
# ==============================================================================
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SERVICES_DIR="${ROOT_DIR}/services"
BUILD_DIR="${BUILD_DIR:-${ROOT_DIR}/build}"
LAMBDA_GOOS="${LAMBDA_GOOS:-linux}"
LAMBDA_GOARCH="${LAMBDA_GOARCH:-arm64}"

log() {
	printf '[build-lambdas] %s\n' "$*"
}

die() {
	printf '[build-lambdas] ERROR: %s\n' "$*" >&2
	exit 1
}

command -v go >/dev/null 2>&1 || die "go no está instalado o no está en PATH"
command -v zip >/dev/null 2>&1 || die "zip no está instalado (apt-get install zip)"
command -v unzip >/dev/null 2>&1 || die "unzip no está instalado (apt-get install unzip)"

[ -d "${SERVICES_DIR}/cmd" ] || die "no existe ${SERVICES_DIR}/cmd"

# Lambdas a compilar: todas las carpetas de services/cmd o solo las indicadas.
if [ "$#" -gt 0 ]; then
	LAMBDAS=("$@")
else
	LAMBDAS=()
	for dir in "${SERVICES_DIR}"/cmd/*/; do
		[ -d "$dir" ] || continue
		LAMBDAS+=("$(basename "$dir")")
	done
fi

[ "${#LAMBDAS[@]}" -gt 0 ] || die "no se encontraron Lambdas en ${SERVICES_DIR}/cmd"

mkdir -p "${BUILD_DIR}"

log "Go: $(go version)"
log "target: GOOS=${LAMBDA_GOOS} GOARCH=${LAMBDA_GOARCH} CGO_ENABLED=0"
log "salida: ${BUILD_DIR}"

for lambda in "${LAMBDAS[@]}"; do
	cmd_dir="${SERVICES_DIR}/cmd/${lambda}"
	[ -d "$cmd_dir" ] || die "no existe la Lambda '${lambda}' en ${cmd_dir}"

	out_dir="${BUILD_DIR}/${lambda}"
	zip_path="${BUILD_DIR}/${lambda}.zip"
	binary_path="${out_dir}/bootstrap"

	log "compilando ${lambda}..."
	rm -rf "$out_dir"
	mkdir -p "$out_dir"

	(
		cd "$SERVICES_DIR"
		CGO_ENABLED=0 GOOS="${LAMBDA_GOOS}" GOARCH="${LAMBDA_GOARCH}" \
			go build \
			-trimpath \
			-tags lambda.norpc \
			-ldflags='-s -w -buildid=' \
			-o "$binary_path" \
			"./cmd/${lambda}"
	)

	[ -f "$binary_path" ] || die "no se generó el binario ${binary_path}"

	# bootstrap debe quedar en la raíz del zip: se comprime desde out_dir.
	rm -f "$zip_path"
	(
		cd "$out_dir"
		zip -q -X -9 "$zip_path" bootstrap
	)

	# Verificación mínima del artefacto.
	zip_listing="$(unzip -Z1 "$zip_path")"
	[ "$zip_listing" = "bootstrap" ] \
		|| die "${zip_path} debe contener solo 'bootstrap' en la raíz (contenido: ${zip_listing})"

	binary_desc="$(file -b "$binary_path")"
	case "$binary_desc" in
	*"ARM aarch64"*) ;;
	*) log "ADVERTENCIA: se esperaba un binario ARM aarch64; 'file' reporta: ${binary_desc}" ;;
	esac

	size_bytes="$(stat -c '%s' "$zip_path")"
	sha256="$(sha256sum "$zip_path" | cut -d' ' -f1)"
	printf '  %-24s %8s bytes  sha256=%s\n' \
		"${lambda}.zip" "$size_bytes" "$sha256"
done

log "listo: ${#LAMBDAS[@]} Lambda(s) compilada(s)"
