#!/bin/bash

# SSL Certificate Setup Script for Production
# Supports both self-signed certificates for testing and Let's Encrypt for production

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" &> /dev/null && pwd)"
SSL_DIR="$SCRIPT_DIR/../docker/nginx/ssl"
DOMAIN="${1:-localhost}"
MODE="${2:-self-signed}"

echo "🔒 Setting up SSL certificates for domain: $DOMAIN"
echo "Mode: $MODE"

# Create SSL directory if it doesn't exist
mkdir -p "$SSL_DIR"

case $MODE in
    "self-signed")
        echo "📜 Generating self-signed certificate..."

        # Generate private key
        openssl genrsa -out "$SSL_DIR/server.key" 2048

        # Generate certificate signing request
        openssl req -new -key "$SSL_DIR/server.key" -out "$SSL_DIR/server.csr" -subj "/C=US/ST=CA/L=San Francisco/O=Poker Game/OU=IT Department/CN=$DOMAIN"

        # Generate self-signed certificate
        openssl x509 -req -days 365 -in "$SSL_DIR/server.csr" -signkey "$SSL_DIR/server.key" -out "$SSL_DIR/server.crt" \
            -extensions v3_req -extfile <(cat <<EOF
[v3_req]
keyUsage = keyEncipherment, dataEncipherment
extendedKeyUsage = serverAuth
subjectAltName = @alt_names

[alt_names]
DNS.1 = $DOMAIN
DNS.2 = localhost
DNS.3 = *.${DOMAIN}
IP.1 = 127.0.0.1
IP.2 = ::1
EOF
)

        # Remove CSR file
        rm "$SSL_DIR/server.csr"

        echo "✅ Self-signed certificate generated successfully"
        ;;

    "letsencrypt")
        echo "🌐 Setting up Let's Encrypt certificate..."

        # Check if certbot is installed
        if ! command -v certbot &> /dev/null; then
            echo "❌ Certbot is not installed. Please install certbot first."
            echo "   Ubuntu/Debian: sudo apt-get install certbot"
            echo "   CentOS/RHEL: sudo yum install certbot"
            echo "   macOS: brew install certbot"
            exit 1
        fi

        # Generate certificate using certbot
        sudo certbot certonly --standalone \
            --preferred-challenges http \
            --email admin@${DOMAIN} \
            --agree-tos \
            --no-eff-email \
            -d $DOMAIN

        # Copy certificates to SSL directory
        sudo cp /etc/letsencrypt/live/$DOMAIN/fullchain.pem "$SSL_DIR/server.crt"
        sudo cp /etc/letsencrypt/live/$DOMAIN/privkey.pem "$SSL_DIR/server.key"

        # Set proper permissions
        sudo chown $USER:$USER "$SSL_DIR/server.crt" "$SSL_DIR/server.key"

        echo "✅ Let's Encrypt certificate generated successfully"
        ;;

    "custom")
        echo "📋 Custom certificate setup..."
        echo "Please manually place your certificates in:"
        echo "  Certificate: $SSL_DIR/server.crt"
        echo "  Private Key: $SSL_DIR/server.key"
        echo ""
        echo "Make sure the certificates are valid and properly formatted."
        exit 0
        ;;

    *)
        echo "❌ Invalid mode: $MODE"
        echo "Supported modes: self-signed, letsencrypt, custom"
        exit 1
        ;;
esac

# Set secure permissions
chmod 600 "$SSL_DIR/server.key"
chmod 644 "$SSL_DIR/server.crt"

echo ""
echo "🔒 Certificate Information:"
openssl x509 -in "$SSL_DIR/server.crt" -text -noout | grep -E "(Subject:|Issuer:|Not Before:|Not After:|DNS:|IP Address:)"

echo ""
echo "✅ SSL certificate setup complete!"
echo ""
echo "📁 Certificate files location:"
echo "   Certificate: $SSL_DIR/server.crt"
echo "   Private Key: $SSL_DIR/server.key"
echo ""
echo "⚠️  Security Notes:"
echo "   - Private key has been secured with 600 permissions"
echo "   - Never share the private key file"
echo "   - For production, consider using Let's Encrypt or proper CA certificates"
echo ""

if [ "$MODE" = "self-signed" ]; then
    echo "🚨 Self-signed Certificate Warning:"
    echo "   - Browsers will show security warnings"
    echo "   - Not suitable for production use"
    echo "   - For testing and development only"
    echo ""
fi