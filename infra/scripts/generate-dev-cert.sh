#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
CERT_DIR="$ROOT_DIR/infra/secrets"
CA_KEY="$CERT_DIR/dev-ca.key"
CA_CERT="$CERT_DIR/dev-ca.crt"
SERVER_KEY="$CERT_DIR/server.key"
SERVER_CERT="$CERT_DIR/server.crt"
SERVER_CSR="$CERT_DIR/server.csr"
EXT_FILE="$CERT_DIR/server.ext"
TRUST_CERT=false

if [[ "${1:-}" == "--trust" ]]; then
    TRUST_CERT=true
elif [[ -n "${1:-}" ]]; then
    echo "Usage: $0 [--trust]" >&2
    exit 1
fi

command -v openssl >/dev/null || { echo "openssl is required" >&2; exit 1; }
mkdir -p "$CERT_DIR"

if [[ ! -f "$CA_KEY" || ! -f "$CA_CERT" ]]; then
    echo "Creating Musak local development CA..."
    openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out "$CA_KEY"
    openssl req -x509 -new -sha256 \
        -key "$CA_KEY" \
        -out "$CA_CERT" \
        -days 3650 \
        -subj "/CN=Musak Local Development CA" \
        -addext "basicConstraints=critical,CA:TRUE" \
        -addext "keyUsage=critical,keyCertSign,cRLSign"
fi

cat >"$EXT_FILE" <<'EOF'
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature,keyEncipherment
extendedKeyUsage=serverAuth
subjectAltName=DNS:localhost,IP:127.0.0.1,IP:::1
EOF

echo "Creating localhost server certificate..."
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out "$SERVER_KEY"
openssl req -new -sha256 \
    -key "$SERVER_KEY" \
    -out "$SERVER_CSR" \
    -subj "/CN=localhost"
openssl x509 -req -sha256 \
    -in "$SERVER_CSR" \
    -CA "$CA_CERT" \
    -CAkey "$CA_KEY" \
    -CAcreateserial \
    -out "$SERVER_CERT" \
    -days 825 \
    -extfile "$EXT_FILE"

rm -f "$SERVER_CSR" "$EXT_FILE"
chmod 600 "$CA_KEY" "$SERVER_KEY"
chmod 644 "$CA_CERT" "$SERVER_CERT"

if [[ "$TRUST_CERT" == true ]]; then
    command -v certutil >/dev/null || {
        echo "certutil is required for --trust (usually provided by nss-tools)" >&2
        exit 1
    }

    NSS_DB="$HOME/.pki/nssdb"
    mkdir -p "$NSS_DB"
    if [[ ! -f "$NSS_DB/cert9.db" ]]; then
        certutil -N --empty-password -d "sql:$NSS_DB"
    fi
    certutil -D -d "sql:$NSS_DB" -n "Musak Local Development CA" 2>/dev/null || true
    certutil -A -d "sql:$NSS_DB" -n "Musak Local Development CA" -t "C,," -i "$CA_CERT"
    echo "Trusted the CA in the current user's Chromium/Chrome NSS database."
fi

echo "Certificate: $SERVER_CERT"
echo "CA certificate: $CA_CERT"
echo "Restart ChatServer so the processes load the new certificate."
if [[ "$TRUST_CERT" == false ]]; then
    echo "Run '$0 --trust' to trust it in Chromium/Chrome, then restart the browser."
fi
