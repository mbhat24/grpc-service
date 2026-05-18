#!/bin/bash
set -e

CERTS_DIR="certs"
mkdir -p "$CERTS_DIR"

# CA private key and certificate
openssl genrsa -out "$CERTS_DIR/ca.key" 4096
openssl req -new -x509 -days 365 -key "$CERTS_DIR/ca.key" -out "$CERTS_DIR/ca.crt" \
    -subj "/C=US/O=MyOrg/CN=Root CA"

# Server private key and CSR
openssl genrsa -out "$CERTS_DIR/server.key" 4096
openssl req -new -key "$CERTS_DIR/server.key" -out "$CERTS_DIR/server.csr" \
    -subj "/C=US/O=MyOrg/CN=localhost"

# Server certificate signed by CA
openssl x509 -req -days 365 -in "$CERTS_DIR/server.csr" -CA "$CERTS_DIR/ca.crt" -CAkey "$CERTS_DIR/ca.key" \
    -CAcreateserial -out "$CERTS_DIR/server.crt" -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Client private key and CSR
openssl genrsa -out "$CERTS_DIR/client.key" 4096
openssl req -new -key "$CERTS_DIR/client.key" -out "$CERTS_DIR/client.csr" \
    -subj "/C=US/O=MyOrg/CN=grpc-client"

# Client certificate signed by CA
openssl x509 -req -days 365 -in "$CERTS_DIR/client.csr" -CA "$CERTS_DIR/ca.crt" -CAkey "$CERTS_DIR/ca.key" \
    -CAcreateserial -out "$CERTS_DIR/client.crt"

# Cleanup
rm -f "$CERTS_DIR"/*.csr "$CERTS_DIR"/*.srl "$CERTS_DIR/ca.key"

echo "Certificates generated in $CERTS_DIR/"
