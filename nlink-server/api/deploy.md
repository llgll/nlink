# NLink Server Deployment Guide

This document provides instructions for deploying the NLink server.

## Prerequisites

- Docker 20.10+ and Docker Compose 2.0+
- Go 1.21+ (for local development)
- MySQL 8.0 (if running without Docker)

## Docker Deployment

### Quick Start

1. Clone the repository:
   ```bash
   git clone https://github.com/nlink/nlink-server.git
   cd nlink-server
   ```

2. Create environment file:
   ```bash
   cd docker
   cp .env.example .env
   # Edit .env file with your database credentials
   ```

3. Deploy with Docker Compose:
   ```bash
   docker-compose up -d
   ```

4. Verify deployment:
   ```bash
   docker-compose ps
   docker-compose logs -f
   ```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | MySQL host | `mysql` |
| `DB_PORT` | MySQL port | `3306` |
| `DB_NAME` | Database name | `nlink_db` |
| `DB_USER` | Database user | `nlink` |
| `DB_PASSWORD` | Database password | - |
| `MYSQL_ROOT_PASSWORD` | MySQL root password | - |

## Volumes

- `configs`: Server configuration files
- `certs`: SSL/TLS certificates
- `logs`: Application logs
- `mysql-data`: Persistent database storage

## Ports

- `8080/udp`: QUIC server port
- `3306/tcp`: MySQL port

## Health Checks

Run health check script:
```bash
./scripts/health_check.sh
```

## Backup and Recovery

### Database Backup
```bash
docker exec nlink-mysql mysqldump -u root -p nlink_db > backup.sql
```

### Database Restore
```bash
docker exec -i nlink-mysql mysql -u root -p nlink_db < backup.sql
```

## Troubleshooting

### Check logs
```bash
docker-compose logs nlink-server
docker-compose logs mysql
```

### Restart services
```bash
docker-compose restart
```

### Rebuild and redeploy
```bash
docker-compose down
docker-compose up -d --build
```

## Production Considerations

1. **Security**: Change default passwords and use secrets management
2. **Monitoring**: Set up monitoring and alerting
3. **Backups**: Schedule regular database backups
4. **SSL/TLS**: Configure proper certificates for production
5. **Scaling**: Consider load balancing for multiple instances

## Support

For deployment support, contact: devops@nlink.io