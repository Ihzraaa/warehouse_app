# Backend Setup

## Prerequisites
- Golang 1.21+
- PostgreSQL 15+

## Installation

1. Install dependencies:
```bash
go mod tidy
```

2. Copy environment file:
```bash
cp .env.example .env
```

3. Edit `.env` with your database credentials

4. Create database:
```bash
psql -U postgres -c "CREATE DATABASE warehouse;"
```

5. Run migrations:
```bash
psql -U postgres -d warehouse -f migrations/schema.sql
```

6. Run the server:
```bash
go run main.go
```

Server will start at `http://localhost:8080`

## API Documentation

All endpoints except `/api/login` require JWT authentication via `Authorization: Bearer <token>` header.

### Authentication
- `POST /api/login` - Login with username and password

### Barang (Items)
- `GET /api/barang?search=&page=1&limit=10` - List all items
- `GET /api/barang/:id` - Get item details
- `POST /api/barang` - Create new item
- `PUT /api/barang/:id` - Update item
- `DELETE /api/barang/:id` - Delete item
- `GET /api/barang/stok` - List items with stock

### Stock
- `GET /api/stok` - List all stock
- `GET /api/stok/:barang_id` - Get stock by item
- `GET /api/history-stok` - Stock movement history
- `GET /api/history-stok/:barang_id` - Stock history by item

### Purchase
- `POST /api/pembelian` - Create purchase
- `GET /api/pembelian` - List purchases
- `GET /api/pembelian/:id` - Get purchase details

### Sales
- `POST /api/penjualan` - Create sales
- `GET /api/penjualan` - List sales
- `GET /api/penjualan/:id` - Get sales details

## Testing

Default login credentials:
- Username: `admin`
- Password: `admin123`
