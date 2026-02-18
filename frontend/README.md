# Frontend Setup

## Prerequisites
- Node.js 18+
- npm or yarn

## Installation

1. Install dependencies:
```bash
npm install
```

2. Create environment file:
```bash
cp .env.local.example .env.local
```

3. Edit `.env.local` if needed:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

4. Run development server:
```bash
npm run dev
```

Frontend will start at `http://localhost:3000`

## Build for Production

```bash
npm run build
npm start
```

## Features

- **Login**: JWT-based authentication
- **Dashboard**: Overview statistics
- **Master Barang**: CRUD operations for items
- **Stock Management**: View current stock and history
- **Purchase**: Create purchase transactions
- **Sales**: Create sales transactions with stock validation

## Pages

- `/login` - Login page
- `/dashboard` - Dashboard with statistics
- `/barang` - Item management
- `/stok` - Stock management
- `/pembelian` - Purchase transactions
- `/penjualan` - Sales transactions

## Default Login

- Username: `admin`
- Password: `admin123`
