-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    email VARCHAR(150) UNIQUE NOT NULL,
    full_name VARCHAR(200) NOT NULL,
    role VARCHAR(50) DEFAULT 'staff',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create master_barang table
CREATE TABLE IF NOT EXISTS master_barang (
    id SERIAL PRIMARY KEY,
    kode_barang VARCHAR(50) UNIQUE NOT NULL,
    nama_barang VARCHAR(200) NOT NULL,
    deskripsi TEXT,
    satuan VARCHAR(50) NOT NULL,
    harga_beli DECIMAL(15,2) DEFAULT 0,
    harga_jual DECIMAL(15,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create mstok table
-- Create mstok table
CREATE TABLE IF NOT EXISTS mstok (
    id SERIAL PRIMARY KEY,
    barang_id INTEGER UNIQUE NOT NULL REFERENCES master_barang(id),
    stok_akhir INTEGER DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create history_stok table
CREATE TABLE IF NOT EXISTS history_stok (
    id SERIAL PRIMARY KEY,
    barang_id INTEGER REFERENCES master_barang(id),
    user_id INTEGER REFERENCES users(id),
    jenis_transaksi VARCHAR(50) NOT NULL,
    jumlah INTEGER NOT NULL,
    stok_sebelum INTEGER NOT NULL,
    stok_sesudah INTEGER NOT NULL,
    keterangan TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create beli_header table
CREATE TABLE IF NOT EXISTS beli_header (
    id SERIAL PRIMARY KEY,
    no_faktur VARCHAR(100) UNIQUE NOT NULL,
    supplier VARCHAR(200) NOT NULL,
    total DECIMAL(15,2) DEFAULT 0,
    user_id INTEGER REFERENCES users(id),
    status VARCHAR(50) DEFAULT 'selesai',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create beli_detail table
CREATE TABLE IF NOT EXISTS beli_detail (
    id SERIAL PRIMARY KEY,
    beli_header_id INTEGER REFERENCES beli_header(id),
    barang_id INTEGER REFERENCES master_barang(id),
    qty INTEGER NOT NULL,
    harga DECIMAL(15,2) NOT NULL,
    subtotal DECIMAL(15,2) NOT NULL
);

-- Create jual_header table
CREATE TABLE IF NOT EXISTS jual_header (
    id SERIAL PRIMARY KEY,
    no_faktur VARCHAR(100) UNIQUE NOT NULL,
    customer VARCHAR(200) NOT NULL,
    total DECIMAL(15,2) DEFAULT 0,
    user_id INTEGER REFERENCES users(id),
    status VARCHAR(50) DEFAULT 'selesai',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create jual_detail table
CREATE TABLE IF NOT EXISTS jual_detail (
    id SERIAL PRIMARY KEY,
    jual_header_id INTEGER REFERENCES jual_header(id),
    barang_id INTEGER REFERENCES master_barang(id),
    qty INTEGER NOT NULL,
    harga DECIMAL(15,2) NOT NULL,
    subtotal DECIMAL(15,2) NOT NULL
);

-- Insert Users (only if not exists)
-- Password for all users is: admin123
INSERT INTO users (username, password, email, full_name, role) 
SELECT 'admin', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'admin@warehouse.com', 'Administrator System', 'admin'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = 'admin');

INSERT INTO users (username, password, email, full_name, role) 
SELECT 'staff1', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'staff1@warehouse.com', 'Staff Gudang A', 'staff'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = 'staff1');

INSERT INTO users (username, password, email, full_name, role) 
SELECT 'staff2', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'staff2@warehouse.com', 'Staff Gudang B', 'staff'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = 'staff2');

-- Insert Master Barang (only if not exists)
INSERT INTO master_barang (kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual)
SELECT 'BRG001', 'Laptop Dell XPS 13', 'Laptop Business Grade', 'unit', 15000000, 17500000
WHERE NOT EXISTS (SELECT 1 FROM master_barang WHERE kode_barang = 'BRG001');

INSERT INTO master_barang (kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual)
SELECT 'BRG002', 'Mouse Wireless Logitech', 'Mouse Wireless 2.4GHz', 'pcs', 250000, 350000
WHERE NOT EXISTS (SELECT 1 FROM master_barang WHERE kode_barang = 'BRG002');

INSERT INTO master_barang (kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual)
SELECT 'BRG003', 'Keyboard Mechanical', 'Keyboard Mechanical RGB', 'pcs', 800000, 1200000
WHERE NOT EXISTS (SELECT 1 FROM master_barang WHERE kode_barang = 'BRG003');

INSERT INTO master_barang (kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual)
SELECT 'BRG004', 'Monitor 24 inch', 'Monitor LED 24 inch Full HD', 'unit', 2000000, 2800000
WHERE NOT EXISTS (SELECT 1 FROM master_barang WHERE kode_barang = 'BRG004');

INSERT INTO master_barang (kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual)
SELECT 'BRG005', 'Webcam HD 1080p', 'Webcam High Definition', 'pcs', 450000, 650000
WHERE NOT EXISTS (SELECT 1 FROM master_barang WHERE kode_barang = 'BRG005');

-- Insert Initial Stock (only if not exists)
INSERT INTO mstok (barang_id, stok_akhir)
SELECT 1, 10 WHERE NOT EXISTS (SELECT 1 FROM mstok WHERE barang_id = 1);

INSERT INTO mstok (barang_id, stok_akhir)
SELECT 2, 50 WHERE NOT EXISTS (SELECT 1 FROM mstok WHERE barang_id = 2);

INSERT INTO mstok (barang_id, stok_akhir)
SELECT 3, 30 WHERE NOT EXISTS (SELECT 1 FROM mstok WHERE barang_id = 3);

INSERT INTO mstok (barang_id, stok_akhir)
SELECT 4, 15 WHERE NOT EXISTS (SELECT 1 FROM mstok WHERE barang_id = 4);

INSERT INTO mstok (barang_id, stok_akhir)
SELECT 5, 25 WHERE NOT EXISTS (SELECT 1 FROM mstok WHERE barang_id = 5);
