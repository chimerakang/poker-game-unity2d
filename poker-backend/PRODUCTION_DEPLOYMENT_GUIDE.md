# 🎮 Poker Game - Production Deployment Guide

## 📋 Overview

This comprehensive guide covers the complete production deployment of the Poker Game microservices architecture. The system is designed to handle thousands of concurrent players with high availability, security, and performance.

## 🏗️ Architecture Overview

### System Components
- **5 Microservices**: API Gateway, Auth, User, Game, Table services
- **Databases**: PostgreSQL (primary), Redis (cache/sessions)
- **Load Balancer**: Nginx with SSL termination
- **Monitoring**: Prometheus + Grafana + ELK Stack
- **Container Orchestration**: Docker Compose / Docker Swarm / Kubernetes

### Infrastructure Requirements

#### Minimum Production Requirements
- **CPU**: 8 cores (16 vCPUs recommended)
- **RAM**: 16GB (32GB recommended)
- **Storage**: 100GB SSD (500GB recommended)
- **Network**: 1Gbps bandwidth
- **OS**: Ubuntu 20.04 LTS / CentOS 8 / RHEL 8

#### Recommended Production Setup
- **Load Balancer Nodes**: 2x (2 CPU, 4GB RAM)
- **Application Nodes**: 3x (4 CPU, 8GB RAM)
- **Database Nodes**: 2x (4 CPU, 16GB RAM, 200GB SSD)
- **Monitoring Nodes**: 1x (2 CPU, 4GB RAM, 100GB SSD)

## 🚀 Quick Start Deployment

### 1. Prerequisites Installation

```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sh get-docker.sh
sudo usermod -aG docker $USER

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Install additional tools
sudo apt install -y git curl wget htop nginx-utils
```

### 2. Clone and Setup

```bash
# Clone repository
git clone https://github.com/your-org/poker-game-unity2d.git
cd poker-game-unity2d/poker-backend

# Setup production secrets
./scripts/setup-production-secrets.sh

# Setup SSL certificates
./scripts/setup-ssl-certificates.sh yourdomain.com self-signed
```

### 3. Configure Environment

```bash
# Copy and customize production environment
cp .env.prod .env

# Edit configuration
nano .env

# Key settings to customize:
# - DOMAIN_NAME=yourdomain.com
# - DATABASE_SETTINGS
# - JWT_SECRET (already generated)
# - CORS_ORIGINS
```

### 4. Deploy Services

```bash
# Build all services
docker-compose -f docker/docker-compose.prod.yml build

# Deploy full stack
docker-compose -f docker/docker-compose.prod.yml up -d

# Verify deployment
docker-compose -f docker/docker-compose.prod.yml ps
```

## 🔧 Detailed Configuration

### SSL/TLS Configuration

#### Option 1: Let's Encrypt (Recommended for Production)
```bash
# Install Certbot
sudo apt install -y certbot

# Generate certificates
./scripts/setup-ssl-certificates.sh yourdomain.com letsencrypt

# Setup auto-renewal
sudo crontab -e
# Add: 0 12 * * * certbot renew --quiet --deploy-hook "docker-compose -f /path/to/docker-compose.prod.yml restart nginx"
```

#### Option 2: Self-Signed (Development/Testing)
```bash
./scripts/setup-ssl-certificates.sh yourdomain.com self-signed
```

### Database Configuration

#### PostgreSQL Optimization
- **Connection Pooling**: Configured for 100 max connections
- **Memory Settings**: Optimized for 16GB RAM systems
- **Logging**: Comprehensive query and performance logging
- **Backup Strategy**: Automated daily backups with 30-day retention

#### Redis Cache Strategy
- **Memory Policy**: LRU eviction for optimal performance
- **Persistence**: AOF + RDB for data durability
- **Connection Pooling**: 50 connections per service
- **Monitoring**: Slow query logging enabled

### Security Configuration

#### Network Security
- **Firewall Rules**:
  - Allow: 22 (SSH), 80/443 (HTTP/HTTPS), 7777 (Game TCP)
  - Deny: All other inbound traffic
  - Internal: Docker networks isolated

#### Application Security
- **JWT Tokens**: RS256 encryption with 1-hour expiry
- **Rate Limiting**: API endpoints protected with burst limits
- **CORS**: Configured for production domains only
- **Input Validation**: All endpoints validate and sanitize input

#### Container Security
- **Non-root Users**: All containers run as non-privileged users
- **Secrets Management**: Docker secrets for sensitive data
- **Image Scanning**: Base images scanned for vulnerabilities
- **Resource Limits**: CPU/Memory limits prevent resource exhaustion

## 📊 Monitoring & Observability

### Metrics Collection
- **Application Metrics**: Custom business metrics (active games, players, etc.)
- **Infrastructure Metrics**: CPU, memory, disk, network usage
- **Database Metrics**: Connection pools, query performance, locks
- **HTTP Metrics**: Request rates, response times, error rates

### Alerting Rules

#### Critical Alerts (Immediate Response)
- Service downtime > 2 minutes
- Database connection failures
- Memory usage > 90%
- Disk space < 10%

#### Warning Alerts (Monitor Closely)
- High response times (> 2 seconds)
- Error rate > 5%
- Connection pool exhaustion
- SSL certificate expiry (< 30 days)

### Dashboard Access
- **Grafana**: https://yourdomain.com:3000 (admin/[generated-password])
- **Prometheus**: https://yourdomain.com:9090 (metrics only)
- **Kibana**: https://yourdomain.com:5601 (logs)

## 🔄 Scaling Strategies

### Horizontal Scaling

#### Docker Swarm (Recommended for < 10 nodes)
```bash
# Initialize swarm
docker swarm init

# Add worker nodes
docker swarm join --token [token] [manager-ip]:2377

# Deploy stack
docker stack deploy -c docker/docker-swarm-stack.yml poker-game

# Scale services
docker service scale poker-game_game-service=5
```

#### Kubernetes (Recommended for > 10 nodes)
```bash
# Create namespace
kubectl apply -f k8s/namespace.yaml

# Deploy services
kubectl apply -f k8s/

# Scale deployment
kubectl scale deployment game-service --replicas=10 -n poker-game
```

### Vertical Scaling
- **Database**: Increase PostgreSQL memory and CPU
- **Redis**: Add more memory for larger cache
- **Game Service**: Increase CPU for computation-intensive poker logic

### Auto-Scaling Configuration
```yaml
# Kubernetes HPA example
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: game-service-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: game-service
  minReplicas: 3
  maxReplicas: 20
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
```

## 🛠️ Operations & Maintenance

### Daily Operations

#### Health Checks
```bash
# Check all services status
docker-compose -f docker/docker-compose.prod.yml ps

# Check service logs
docker-compose -f docker/docker-compose.prod.yml logs [service-name]

# Check resource usage
docker stats

# Database health check
docker exec poker-postgres pg_isready -U poker
```

#### Performance Monitoring
```bash
# Check active connections
docker exec poker-postgres psql -U poker -c "SELECT count(*) FROM pg_stat_activity;"

# Redis memory usage
docker exec poker-redis redis-cli info memory

# Nginx access logs analysis
tail -f /var/log/nginx/access.log | grep -E "5[0-9][0-9]|4[0-9][0-9]"
```

### Weekly Maintenance

#### Database Maintenance
```bash
# Analyze database performance
docker exec poker-postgres psql -U poker -c "SELECT * FROM pg_stat_user_tables;"

# Vacuum analyze
docker exec poker-postgres psql -U poker -c "VACUUM ANALYZE;"

# Check index usage
docker exec poker-postgres psql -U poker -c "SELECT * FROM pg_stat_user_indexes;"
```

#### Security Updates
```bash
# Update base images
docker-compose -f docker/docker-compose.prod.yml pull

# Rebuild and redeploy with zero downtime
./scripts/rolling-update.sh
```

### Monthly Maintenance

#### Certificate Renewal
```bash
# Check certificate expiry
openssl x509 -in docker/nginx/ssl/server.crt -text -noout | grep "Not After"

# Renew Let's Encrypt certificates
certbot renew --dry-run
```

#### Backup Verification
```bash
# Test database backup restoration
./scripts/test-backup-restore.sh

# Verify backup integrity
./scripts/verify-backup-integrity.sh
```

## 🔒 Backup & Recovery

### Automated Backups

#### Database Backups
```bash
# Daily PostgreSQL backup
docker exec poker-postgres pg_dump -U poker poker_game | gzip > backup_$(date +%Y%m%d).sql.gz

# Redis backup
docker exec poker-redis redis-cli BGSAVE
docker cp poker-redis:/data/dump.rdb redis_backup_$(date +%Y%m%d).rdb
```

#### Configuration Backups
```bash
# Backup all configuration files
tar -czf config_backup_$(date +%Y%m%d).tar.gz docker/ k8s/ .env*
```

### Recovery Procedures

#### Service Recovery
```bash
# Restart individual service
docker-compose -f docker/docker-compose.prod.yml restart [service-name]

# Full stack recovery
docker-compose -f docker/docker-compose.prod.yml down
docker-compose -f docker/docker-compose.prod.yml up -d
```

#### Database Recovery
```bash
# Restore PostgreSQL from backup
gunzip -c backup_20240101.sql.gz | docker exec -i poker-postgres psql -U poker poker_game

# Restore Redis from backup
docker cp redis_backup_20240101.rdb poker-redis:/data/dump.rdb
docker-compose -f docker/docker-compose.prod.yml restart redis
```

## 🚨 Troubleshooting

### Common Issues

#### High Memory Usage
```bash
# Identify memory-hungry processes
docker stats --no-stream

# Optimize PostgreSQL memory
# Edit docker/postgres/postgresql.conf
# Restart PostgreSQL service
```

#### Slow Database Queries
```bash
# Enable slow query logging
docker exec poker-postgres psql -U poker -c "ALTER SYSTEM SET log_min_duration_statement = 1000;"

# Analyze slow queries
docker exec poker-postgres psql -U poker -c "SELECT * FROM pg_stat_statements ORDER BY mean_time DESC LIMIT 10;"
```

#### SSL Certificate Issues
```bash
# Check certificate validity
openssl x509 -in docker/nginx/ssl/server.crt -text -noout

# Test SSL configuration
openssl s_client -connect yourdomain.com:443 -servername yourdomain.com
```

#### Service Communication Issues
```bash
# Check Docker network
docker network inspect poker-backend_poker-network

# Test service connectivity
docker exec poker-api-gateway curl -f http://auth-service:8001/health
```

### Emergency Procedures

#### Complete System Recovery
```bash
# 1. Stop all services
docker-compose -f docker/docker-compose.prod.yml down

# 2. Restore from backup
./scripts/full-system-restore.sh

# 3. Restart services
docker-compose -f docker/docker-compose.prod.yml up -d

# 4. Verify system health
./scripts/health-check-all.sh
```

## 📈 Performance Optimization

### Database Optimization
- **Query Optimization**: Regular EXPLAIN ANALYZE on slow queries
- **Index Management**: Monitor and create indexes for frequently queried columns
- **Connection Pooling**: Optimize pool sizes based on load patterns
- **Vacuum Strategy**: Automated vacuum scheduling

### Application Optimization
- **JVM Tuning**: Optimize garbage collection and heap sizes
- **Connection Pools**: Size pools appropriately for expected load
- **Caching Strategy**: Implement multi-layer caching (Redis + application-level)
- **Database Queries**: Use prepared statements and batch operations

### Infrastructure Optimization
- **Load Balancing**: Configure Nginx for optimal distribution
- **CDN Integration**: Serve static assets via CDN
- **Resource Allocation**: Right-size containers based on monitoring data
- **Network Optimization**: Use overlay networks efficiently

## 📞 Support & Maintenance Contacts

### Escalation Matrix
- **Level 1**: System Administrator (0-4 hours)
- **Level 2**: Senior DevOps Engineer (4-8 hours)
- **Level 3**: Architecture Team (8+ hours)

### Contact Information
- **24/7 On-Call**: +1-XXX-XXX-XXXX
- **Email**: ops@yourdomain.com
- **Slack**: #poker-game-ops
- **Monitoring**: alerts@yourdomain.com

---

## 📚 Additional Resources

- [Unity Client Configuration Guide](./unity-client-config.md)
- [API Documentation](./api-docs.md)
- [Security Best Practices](./security-guide.md)
- [Performance Tuning Guide](./performance-guide.md)
- [Monitoring Runbook](./monitoring-runbook.md)

---

*Last Updated: 2024-01-01*
*Version: 1.0.0*
*Environment: Production*