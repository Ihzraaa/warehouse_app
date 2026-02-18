# Warehouse Management System

Fullstack warehouse inventory management system built with Golang (Backend) and Next.js 14 (Frontend).

## Features

- **Master Barang**: CRUD operations for items/products
- **Stock Management**: Real-time stock tracking with history
- **Pembelian (Purchase)**: Create purchase transactions with automatic stock updates
- **Penjualan (Sales)**: Create sales transactions with stock validation
- **Transaction History**: Complete audit trail for all stock movements
- **Authentication**: JWT-based authentication system

## Tech Stack

### Backend
- Golang
- PostgreSQL
- Chi Router
- JWT Authentication
- Repository Pattern
- Database Transactions

### Frontend
- Next.js 14 (App Router)
- TypeScript
- Tailwind CSS
- Axios
- React Hook Form

## Project Structure

```
warehouse-app/
├── backend/
│   ├── main.go
│   ├── go.mod
│   ├── config/
│   │   └── database.go
│   ├── models/
│   │   ├── user.go
│   │   ├── barang.go
│   │   ├── stok.go
│   │   ├── pembelian.go
│   │   ├── penjualan.go
│   │   └── response.go
│   ├── repositories/
│   │   ├── user_repository.go
│   │   ├── barang_repository.go
│   │   ├── stok_repository.go
│   │   ├── pembelian_repository.go
│   │   └── penjualan_repository.go
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   ├── barang_handler.go
│   │   ├── stok_handler.go
│   │   ├── pembelian_handler.go
│   │   └── penjualan_handler.go
│   ├── middleware/
│   │   └── auth.go
│   ├── utils/
│   │   └── response.go
│   └── migrations/
│       └── schema.sql
│
└── frontend/
    ├── app/
    │   ├── login/
    │   ├── dashboard/
    │   ├── barang/
    │   ├── stok/
    │   ├── pembelian/
    │   └── penjualan/
    ├── components/
    │   ├── Navbar.tsx
    │   ├── Table.tsx
    │   ├── Pagination.tsx
    │   ├── Input.tsx
    │   ├── Button.tsx
    │   └── Card.tsx
    ├── services/
    │   ├── api.ts
    │   ├── auth.service.ts
    │   ├── barang.service.ts
    │   ├── stok.service.ts
    │   ├── pembelian.service.ts
    │   └── penjualan.service.ts
    └── types/
        └── index.ts
```

## Setup Instructions

### Prerequisites
- Golang 1.21+
- PostgreSQL 15+
- Node.js 18+
- npm or yarn

### Backend Setup

1. Navigate to backend directory:
```bash
cd backend
```

2. Copy environment variables:
```bash
cp .env.example .env
```

3. Edit `.env` file with your database credentials:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=warehouse_db1
JWT_SECRET=supersecretkey
SERVER_PORT=8080
```

4. Create PostgreSQL database:
```bash
psql -U postgres -c "CREATE DATABASE warehouse;"
```

5. Run database migrations:
```bash
psql -U postgres -d warehouse -f migrations/schema.sql
```

6. Install dependencies:
```bash
go mod tidy
```

7. Run the backend server:
```bash
go run main.go
```

Backend will be running at `http://localhost:8080`

### Frontend Setup

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Create `.env.local` file:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

4. Run the development server:
```bash
npm run dev
```

Frontend will be running at `http://localhost:3000`

## Default Credentials

- **Username**: `admin`
- **Password**: `admin123`

## API Endpoints

### 📚 Interactive API Documentation (Swagger UI)

Access comprehensive API documentation with **interactive testing** at:

```
http://localhost:8080/swagger/index.html
```

**Features:**
- 🔍 **Search & Pagination**: All list endpoints support filtering and pagination
- 🧪 **Try It Out**: Test API endpoints directly from browser
- 📋 **Complete Schema**: View request/response models
- 🔐 **JWT Testing**: Authenticate and test protected endpoints

**Example - Search & Pagination:**
```bash
GET /api/barang?search=laptop&page=1&limit=10
```

---

### Authentication
- `POST /api/login` - Login

### Master Barang
- `GET /api/barang` - Get all items (**with pagination & search**)
  - **Query Parameters:**
    - `search` (string, optional): Search by kode_barang or nama_barang
    - `page` (int, default: 1): Page number
    - `limit` (int, default: 10): Items per page
  - **Example:** `/api/barang?search=laptop&page=1&limit=10`
- `GET /api/barang/:id` - Get item by ID
- `POST /api/barang` - Create new item
- `PUT /api/barang/:id` - Update item
- `DELETE /api/barang/:id` - Delete item
- `GET /api/barang/stok` - Get items with stock

### Stock Management
- `GET /api/stok` - Get all stock
- `GET /api/stok/:barang_id` - Get stock by item ID
- `GET /api/history-stok` - Get stock history
- `GET /api/history-stok/:barang_id` - Get stock history by item ID

### Pembelian (Purchase)
- `POST /api/pembelian` - Create purchase transaction
- `GET /api/pembelian` - Get all purchases
- `GET /api/pembelian/:id` - Get purchase by ID

### Penjualan (Sales)
- `POST /api/penjualan` - Create sales transaction
- `GET /api/penjualan` - Get all sales
- `GET /api/penjualan/:id` - Get sales by ID

## Business Logic

### Purchase Transaction
1. Validate all items exist
2. Calculate subtotal and total
3. Begin database transaction
4. Insert purchase header
5. Insert purchase details
6. Update stock (+qty)
7. Insert stock history (masuk)
8. Commit transaction

### Sales Transaction
1. Validate all items exist
2. Check stock availability
3. Calculate subtotal and total
4. Begin database transaction
5. Insert sales header
6. Insert sales details
7. Update stock (-qty)
8. Insert stock history (keluar)
9. Commit transaction

## Database Schema

### Tables
- `users` - User accounts
- `master_barang` - Item master data
- `mstok` - Current stock levels
- `history_stok` - Stock movement history
- `beli_header` - Purchase transaction headers
- `beli_detail` - Purchase transaction details
- `jual_header` - Sales transaction headers
- `jual_detail` - Sales transaction details

## Development Notes

- Clean code with minimal comments
- Repository pattern for data access
- Database transactions for data consistency
- JWT authentication with middleware
- Proper error handling
- Input validation
- Stock validation for sales
- Automatic stock updates on transactions

## License

MIT
