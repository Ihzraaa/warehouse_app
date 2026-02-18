-- ====================================
-- SEED DATA FOR WAREHOUSE SYSTEM
-- ====================================
-- Password for all users: admin123
-- ====================================

-- Clear existing data (optional - comment out if you want to keep existing data)
-- TRUNCATE TABLE history_stok, jual_detail, jual_header, beli_detail, beli_header, mstok, master_barang, users RESTART IDENTITY CASCADE;

-- Insert Users
INSERT INTO users (username, password, email, full_name, role) VALUES
('admin', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'admin@warehouse.com', 'Administrator System', 'admin')
ON CONFLICT (username) DO NOTHING;

INSERT INTO users (username, password, email, full_name, role) VALUES
('staff1', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'staff1@warehouse.com', 'Staff Gudang A', 'staff')
ON CONFLICT (username) DO NOTHING;

INSERT INTO users (username, password, email, full_name, role) VALUES
('staff2', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'staff2@warehouse.com', 'Staff Gudang B', 'staff')
ON CONFLICT (username) DO NOTHING;

-- Insert Master Barang
INSERT INTO master_barang (kode_barang, nama_barang, deskripsi, satuan, harga_beli, harga_jual) VALUES
('BRG001', 'Laptop Dell XPS 13', 'Laptop Business Grade', 'unit', 15000000, 17500000),
('BRG002', 'Mouse Wireless Logitech', 'Mouse Wireless 2.4GHz', 'pcs', 250000, 350000),
('BRG003', 'Keyboard Mechanical', 'Keyboard Mechanical RGB', 'pcs', 800000, 1200000),
('BRG004', 'Monitor 24 inch', 'Monitor LED 24 inch Full HD', 'unit', 2000000, 2800000),
('BRG005', 'Webcam HD 1080p', 'Webcam High Definition', 'pcs', 450000, 650000),
('BRG006', 'Headset Gaming', 'Headset Gaming RGB 7.1 Surround', 'pcs', 600000, 900000),
('BRG007', 'SSD 512GB', 'SSD NVMe 512GB', 'pcs', 800000, 1100000),
('BRG008', 'RAM DDR4 16GB', 'RAM DDR4 3200MHz 16GB', 'pcs', 900000, 1300000),
('BRG009', 'Router WiFi 6', 'Router WiFi 6 Dual Band', 'unit', 1200000, 1700000),
('BRG010', 'Printer Laser', 'Printer Laser Mono A4', 'unit', 2500000, 3500000)
ON CONFLICT (kode_barang) DO NOTHING;

-- Insert Initial Stock (stok kosong dulu, akan diisi dari transaksi pembelian)
INSERT INTO mstok (barang_id, stok_akhir) VALUES
(1, 0), (2, 0), (3, 0), (4, 0), (5, 0),
(6, 0), (7, 0), (8, 0), (9, 0), (10, 0)
ON CONFLICT (barang_id) DO NOTHING;

-- Insert Pembelian Data
INSERT INTO beli_header (no_faktur, supplier, total, user_id, status, created_at) VALUES
('BLI/2026/001', 'PT Supplier Elektronik', 32500000, 2, 'selesai', '2026-02-01 08:30:00'),
('BLI/2026/002', 'CV Komputer Jaya', 13800000, 3, 'selesai', '2026-02-05 10:15:00'),
('BLI/2026/003', 'PT Tech Distributor', 18900000, 2, 'selesai', '2026-02-10 14:20:00')
ON CONFLICT (no_faktur) DO NOTHING;

INSERT INTO beli_detail (beli_header_id, barang_id, qty, harga, subtotal) VALUES
-- Pembelian BLI/2026/001
(1, 1, 2, 15000000, 30000000),  -- 2 Laptop
(1, 2, 10, 250000, 2500000),    -- 10 Mouse
-- Pembelian BLI/2026/002
(2, 3, 5, 800000, 4000000),     -- 5 Keyboard
(2, 4, 3, 2000000, 6000000),    -- 3 Monitor
(2, 5, 5, 450000, 2250000),     -- 5 Webcam
(2, 6, 3, 600000, 1800000),     -- 3 Headset
-- Pembelian BLI/2026/003
(3, 7, 10, 800000, 8000000),    -- 10 SSD
(3, 8, 8, 900000, 7200000),     -- 8 RAM
(3, 9, 3, 1200000, 3600000);    -- 3 Router

-- Update stok after pembelian
UPDATE mstok SET stok_akhir = 2 WHERE barang_id = 1;   -- Laptop: 0 + 2
UPDATE mstok SET stok_akhir = 10 WHERE barang_id = 2;  -- Mouse: 0 + 10
UPDATE mstok SET stok_akhir = 5 WHERE barang_id = 3;   -- Keyboard: 0 + 5
UPDATE mstok SET stok_akhir = 3 WHERE barang_id = 4;   -- Monitor: 0 + 3
UPDATE mstok SET stok_akhir = 5 WHERE barang_id = 5;   -- Webcam: 0 + 5
UPDATE mstok SET stok_akhir = 3 WHERE barang_id = 6;   -- Headset: 0 + 3
UPDATE mstok SET stok_akhir = 10 WHERE barang_id = 7;  -- SSD: 0 + 10
UPDATE mstok SET stok_akhir = 8 WHERE barang_id = 8;   -- RAM: 0 + 8
UPDATE mstok SET stok_akhir = 3 WHERE barang_id = 9;   -- Router: 0 + 3

-- Insert History Stok for Pembelian
INSERT INTO history_stok (barang_id, user_id, jenis_transaksi, jumlah, stok_sebelum, stok_sesudah, keterangan, created_at) VALUES
-- BLI/2026/001
(1, 2, 'masuk', 2, 0, 2, 'Pembelian BLI/2026/001', '2026-02-01 08:30:00'),
(2, 2, 'masuk', 10, 0, 10, 'Pembelian BLI/2026/001', '2026-02-01 08:30:00'),
-- BLI/2026/002
(3, 3, 'masuk', 5, 0, 5, 'Pembelian BLI/2026/002', '2026-02-05 10:15:00'),
(4, 3, 'masuk', 3, 0, 3, 'Pembelian BLI/2026/002', '2026-02-05 10:15:00'),
(5, 3, 'masuk', 5, 0, 5, 'Pembelian BLI/2026/002', '2026-02-05 10:15:00'),
(6, 3, 'masuk', 3, 0, 3, 'Pembelian BLI/2026/002', '2026-02-05 10:15:00'),
-- BLI/2026/003
(7, 2, 'masuk', 10, 0, 10, 'Pembelian BLI/2026/003', '2026-02-10 14:20:00'),
(8, 2, 'masuk', 8, 0, 8, 'Pembelian BLI/2026/003', '2026-02-10 14:20:00'),
(9, 2, 'masuk', 3, 0, 3, 'Pembelian BLI/2026/003', '2026-02-10 14:20:00');

-- Insert Penjualan Data
INSERT INTO jual_header (no_faktur, customer, total, user_id, status, created_at) VALUES
('JUAL/2026/001', 'PT Customer Indonesia', 20950000, 2, 'selesai', '2026-02-12 09:45:00'),
('JUAL/2026/002', 'CV Tech Solution', 4850000, 3, 'selesai', '2026-02-14 11:30:00'),
('JUAL/2026/003', 'Toko Komputer Sejahtera', 9200000, 2, 'selesai', '2026-02-16 15:00:00')
ON CONFLICT (no_faktur) DO NOTHING;

INSERT INTO jual_detail (jual_header_id, barang_id, qty, harga, subtotal) VALUES
-- Penjualan JUAL/2026/001
(1, 1, 1, 17500000, 17500000),  -- 1 Laptop
(1, 2, 3, 350000, 1050000),     -- 3 Mouse
(1, 3, 2, 1200000, 2400000),    -- 2 Keyboard
-- Penjualan JUAL/2026/002
(2, 2, 4, 350000, 1400000),     -- 4 Mouse
(2, 4, 1, 2800000, 2800000),    -- 1 Monitor
(2, 5, 1, 650000, 650000),      -- 1 Webcam
-- Penjualan JUAL/2026/003
(3, 7, 5, 1100000, 5500000),    -- 5 SSD
(3, 8, 3, 1300000, 3900000);    -- 3 RAM

-- Update stok after penjualan
UPDATE mstok SET stok_akhir = 1 WHERE barang_id = 1;   -- Laptop: 2 - 1
UPDATE mstok SET stok_akhir = 3 WHERE barang_id = 2;   -- Mouse: 10 - 3 - 4
UPDATE mstok SET stok_akhir = 3 WHERE barang_id = 3;   -- Keyboard: 5 - 2
UPDATE mstok SET stok_akhir = 2 WHERE barang_id = 4;   -- Monitor: 3 - 1
UPDATE mstok SET stok_akhir = 4 WHERE barang_id = 5;   -- Webcam: 5 - 1
UPDATE mstok SET stok_akhir = 5 WHERE barang_id = 7;   -- SSD: 10 - 5
UPDATE mstok SET stok_akhir = 5 WHERE barang_id = 8;   -- RAM: 8 - 3

-- Insert History Stok for Penjualan
INSERT INTO history_stok (barang_id, user_id, jenis_transaksi, jumlah, stok_sebelum, stok_sesudah, keterangan, created_at) VALUES
-- JUAL/2026/001
(1, 2, 'keluar', 1, 2, 1, 'Penjualan JUAL/2026/001', '2026-02-12 09:45:00'),
(2, 2, 'keluar', 3, 10, 7, 'Penjualan JUAL/2026/001', '2026-02-12 09:45:00'),
(3, 2, 'keluar', 2, 5, 3, 'Penjualan JUAL/2026/001', '2026-02-12 09:45:00'),
-- JUAL/2026/002
(2, 3, 'keluar', 4, 7, 3, 'Penjualan JUAL/2026/002', '2026-02-14 11:30:00'),
(4, 3, 'keluar', 1, 3, 2, 'Penjualan JUAL/2026/002', '2026-02-14 11:30:00'),
(5, 3, 'keluar', 1, 5, 4, 'Penjualan JUAL/2026/002', '2026-02-14 11:30:00'),
-- JUAL/2026/003
(7, 2, 'keluar', 5, 10, 5, 'Penjualan JUAL/2026/003', '2026-02-16 15:00:00'),
(8, 2, 'keluar', 3, 8, 5, 'Penjualan JUAL/2026/003', '2026-02-16 15:00:00');

-- Summary Report
SELECT 'Data Seeding Completed!' as status;
SELECT 'Total Users: ' || COUNT(*) as info FROM users;
SELECT 'Total Barang: ' || COUNT(*) as info FROM master_barang;
SELECT 'Total Pembelian: ' || COUNT(*) as info FROM beli_header;
SELECT 'Total Penjualan: ' || COUNT(*) as info FROM jual_header;
SELECT 'Total History Stok: ' || COUNT(*) as info FROM history_stok;

-- Show current stock levels
SELECT 
    mb.kode_barang,
    mb.nama_barang,
    ms.stok_akhir,
    mb.harga_jual
FROM master_barang mb
LEFT JOIN mstok ms ON mb.id = ms.barang_id
ORDER BY mb.kode_barang;
