# Warehouse Management System - Docker Guide

## Docker Setup Complete! 🐳

All docker configuration files have been created and configured.

## Files Created

- **backend/Dockerfile** - Multi-stage build for Go backend
- **frontend/Dockerfile** - Multi-stage build for Next.js frontend
- **docker-compose.yml** - Orchestrates all services
- **.dockerignore** files - Optimizes build context

## Quick Start

### 1. Start All Services

```bash
# From project root
docker-compose up -d
```

This will start:
- **PostgreSQL Database** - Port 5432
- **Backend API** - Port 8080
- **Frontend App** - Port 3000

### 2. Check Status

```bash
docker-compose ps
```

### 3. View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f backend
docker-compose logs -f frontend
docker-compose logs -f database
```

### 4. Stop Services

```bash
docker-compose down

# With volume cleanup
docker-compose down -v
```

## Configuration

### Environment Variables

Backend service uses these environment variables (configured in docker-compose.yml):

```yaml
DB_HOST=database
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=warehouse_db
JWT_SECRET=your-secret-key-change-in-production
PORT=8080
```

Frontend service:
```yaml
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

### Database Initialization

Database is automatically initialized with migrations from:
```
backend/migrations/schema.sql
backend/migrations/seed_data.sql
```

## Development Workflow

### Rebuild After Code Changes

```bash
# Rebuild specific service
docker-compose up -d --build backend

# Rebuild all services
docker-compose up -d --build
```

### Execute Commands in Containers

```bash
# Backend shell
docker-compose exec backend sh

# Database psql
docker-compose exec database psql -U postgres warehouse_db

# Frontend shell
docker-compose exec frontend sh
```

## Accessing Services

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080/api
- **Swagger Docs**: http://localhost:8080/swagger/index.html
- **Database**: localhost:5432

## Production Considerations

### Security
1. Change JWT_SECRET to a strong random value
2. Change database credentials
3. Use environment-specific .env files
4. Enable HTTPS/TLS

### Optimization
1. Use production-ready database (managed PostgreSQL)
2. Add health checks
3. Configure restart policies
4. Set up logging aggregation
5. Use secrets management

### Example Production docker-compose.yml

```yaml
version: '3.8'

services:
  backend:
    build:
      context: ./backend
      dockerfile: Dockerfile
    environment:
      - DB_HOST=${DB_HOST}
      - DB_PORT=${DB_PORT}
      - DB_USER=${DB_USER}
      - DB_PASSWORD=${DB_PASSWORD}
      - JWT_SECRET=${JWT_SECRET}
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8080/api/health"]
      interval: 30s
      timeout: 10s
      retries: 3
```

## Troubleshooting

### Issue: Database connection refused
**Solution**: Wait for database to be healthy
```bash
docker-compose logs database
# Wait until you see: "database system is ready to accept connections"
```

### Issue: Frontend can't reach backend
**Solution**: Check NEXT_PUBLIC_API_URL in docker-compose.yml

### Issue: Port already in use
**Solution**: Stop conflicting services or change ports in docker-compose.yml

### Issue: Build fails
**Solution**: Clean docker cache
```bash
docker-compose down -v
docker system prune -a
docker-compose up -d --build
```

## Network Architecture

```
┌─────────────────────────────────────┐
│  Docker Network: warehouse-network  │
├─────────────────────────────────────┤
│                                     │
│  ┌──────────┐   ┌──────────┐      │
│  │ Frontend │   │ Backend  │      │
│  │  :3000   │◄──┤  :8080   │      │
│  └──────────┘   └────┬─────┘      │
│                      │             │
│                 ┌────▼─────┐       │
│                 │ Database │       │
│                 │  :5432   │       │
│                 └──────────┘       │
│                                     │
└─────────────────────────────────────┘
```

## Volume Management

PostgreSQL data is persisted in a named volume:
```bash
# List volumes
docker volume ls

# Inspect volume
docker volume inspect warehouse-app_postgres_data

# Backup database
docker-compose exec database pg_dump -U postgres warehouse_db > backup.sql

# Restore database
cat backup.sql | docker-compose exec -T database psql -U postgres warehouse_db
```

## Next Steps

1. **Run the application**:
   ```bash
   docker-compose up -d
   ```

2. **Check logs to ensure everything is running**:
   ```bash
   docker-compose logs -f
   ```

3. **Access the application**:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080/swagger/index.html

4. **Login with default credentials**:
   - Username: `admin`
   - Password: `admin123`

## Additional Commands

```bash
# Scale services (if needed)
docker-compose up -d --scale backend=3

# Show resource usage
docker stats

# Export images
docker save warehouse-app_backend:latest | gzip > backend.tar.gz
docker save warehouse-app_frontend:latest | gzip > frontend.tar.gz

# Import images
gunzip -c backend.tar.gz | docker load
gunzip -c frontend.tar.gz | docker load
```
