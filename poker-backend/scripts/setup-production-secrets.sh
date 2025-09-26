#!/bin/bash

# Production Secrets Setup Script
# This script generates secure secrets for production deployment

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" &> /dev/null && pwd)"
SECRETS_DIR="$SCRIPT_DIR/../docker/secrets"

echo "🔐 Setting up production secrets..."

# Create secrets directory if it doesn't exist
mkdir -p "$SECRETS_DIR"

# Generate JWT Secret
echo "Generating JWT secret..."
openssl rand -base64 32 > "$SECRETS_DIR/jwt_secret.txt"
echo "✅ JWT secret generated"

# Generate Database Password
echo "Generating database password..."
openssl rand -base64 32 | tr -d "=+/" | cut -c1-25 > "$SECRETS_DIR/db_password.txt"
echo "✅ Database password generated"

# Generate Redis Password
echo "Generating Redis password..."
openssl rand -base64 32 | tr -d "=+/" | cut -c1-25 > "$SECRETS_DIR/redis_password.txt"
echo "✅ Redis password generated"

# Generate Grafana Admin Password
echo "Generating Grafana admin password..."
openssl rand -base64 32 | tr -d "=+/" | cut -c1-25 > "$SECRETS_DIR/grafana_password.txt"
echo "✅ Grafana admin password generated"

# Set proper permissions
chmod 600 "$SECRETS_DIR"/*.txt
echo "✅ Permissions set to 600 for all secret files"

echo ""
echo "🎉 Production secrets setup complete!"
echo ""
echo "⚠️  IMPORTANT SECURITY NOTES:"
echo "   - Secret files have been created in: $SECRETS_DIR"
echo "   - These files contain sensitive information"
echo "   - Never commit these files to version control"
echo "   - Backup these secrets securely"
echo "   - Consider using external secret management in production"
echo ""
echo "📋 Next steps:"
echo "   1. Review and test the generated secrets"
echo "   2. Update your deployment configuration"
echo "   3. Set up SSL/TLS certificates"
echo "   4. Configure your production environment"
echo ""
echo "🔍 Generated secrets:"
ls -la "$SECRETS_DIR"/*.txt