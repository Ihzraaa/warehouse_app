-- Reset Database (hapus semua data)
TRUNCATE TABLE history_stok, jual_detail, jual_header, 
               beli_detail, beli_header, mstok, 
               master_barang, users 
RESTART IDENTITY CASCADE;

-- Seeding Users (3 users)
INSERT INTO users (username, password, nama_lengkap, role, created_at, updated_at) VALUES
('admin', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'Administrator System', 'admin', NOW(), NOW()),
('staff1', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'Staff Gudang A', 'staff', NOW(), NOW()),
('staff2', '$2a$10$gzkSOqNv0u/5HKeoP3vJ2OV278krMSwBssUcqIeVUjcVI.8OdFb1.', 'Staff Gudang B', 'staff', NOW(), NOW());

-- Seeding Master Barang (10 products)
INSERT INTO master_barang (kode_barang, nama_barang, satuan, harga_beli, harga_jual, created_at, updated_at) VALUES
('BRG001', 'Laptop Dell XPS 13', 'Unit', 15000000, 17500000, NOW(), NOW()),
('BRG002', 'Mouse Wireless Logitech', 'Unit', 250000, 350000, NOW(), NOW()),
('BRG003', 'Keyboard Mechanical', 'Unit', 800000, 1200000, NOW(), NOW()),
('BRG004', 'Monitor 24 inch', 'Unit', 2000000, 2800000, NOW(), NOW()),
('BRG005', 'Webcam HD 1080p', 'Unit', 450000, 650000, NOW(), NOW()),
('BRG006', 'Headset Gaming', 'Unit', 600000, 900000, NOW(), NOW()),
('BRG007', 'SSD 512GB', 'Unit', 800000, 1100000, NOW(), NOW()),
('BRG008', 'RAM DDR4 16GB', 'Unit', 900000, 1300000, NOW(), NOW()),
('BRG009', 'Router WiFi 6', 'Unit', 1200000, 1700000, NOW(), NOW()),
('BRG010', 'Printer Laser', 'Unit', 2500000, 3500000, NOW(), NOW());

-- Initialize stock records
INSERT INTO mstok (barang_id, stok_akhir, updated_at)
SELECT id, 0, NOW() FROM master_barang;

-- Pembelian 1: BLI/2026/001
INSERT INTO beli_header (no_pembelian, tanggal, supplier, total, created_at, updated_at)
VALUES ('BLI/2026/001', '2026-02-02', 'PT Supplier Elektronik', 32500000, NOW(), NOW());

INSERT INTO beli_detail (beli_header_id, barang_id, qty, harga, subtotal)
VALUES 
(1, 1, 2, 15000000, 30000000),
(1, 2, 10, 250000, 2500000);

UPDATE mstok SET stok_akhir = stok_akhir + 2 WHERE barang_id = 1;
UPDATE mstok SET stok_akhir = stok_akhir + 10 WHERE barang_id = 2;

INSERT INTO history_stok (barang_id, jenis_transaksi, no_transaksi, qty, tanggal, keterangan)
VALUES 
(1, 'beli', 'BLI/2026/001', 2, '2026-02-02', 'Pembelian dari PT Supplier Elektronik'),
(2, 'beli', 'BLI/2026/001', 10, '2026-02-02', 'Pembelian dari PT Supplier Elektronik');

-- Pembelian 2: BLI/2026/002
INSERT INTO beli_header (no_pembelian, tanggal, supplier, total, created_at, updated_at)
VALUES ('BLI/2026/002', '2026-02-05', 'CV Komputer Jaya', 13800000, NOW(), NOW());

INSERT INTO beli_detail (beli_header_id, barang_id, qty, harga, subtotal)
VALUES 
(2, 3, 5, 800000, 4000000),
(2, 4, 3, 2000000, 6000000),
(2, 5, 5, 450000, 2250000),
(2, 6, 3, 600000, 1800000);

UPDATE mstok SET stok_akhir = stok_akhir + 5 WHERE barang_id = 3;
UPDATE mstok SET stok_akhir = stok_akhir + 3 WHERE barang_id = 4;
UPDATE mstok SET stok_akhir = stok_akhir + 5 WHERE barang_id = 5;
UPDATE mstok SET stok_akhir = stok_akhir + 3 WHERE barang_id = 6;

INSERT INTO history_stok (barang_id, jenis_transaksi, no_transaksi, qty, tanggal, keterangan)
VALUES 
(3, 'beli', 'BLI/2026/002', 5, '2026-02-05', 'Pembelian dari CV Komputer Jaya'),
(4, 'beli', 'BLI/2026/002', 3, '2026-02-05', 'Pembelian dari CV Komputer Jaya'),
(5, 'beli', 'BLI/2026/002', 5, '2026-02-05', 'Pembelian dari CV Komputer Jaya'),
(6, 'beli', 'BLI/2026/002', 3, '2026-02-05', 'Pembelian dari CV Komputer Jaya');

-- Pembelian 3: BLI/2026/003
INSERT INTO beli_header (no_pembelian, tanggal, supplier, total, created_at, updated_at)
VALUES ('BLI/2026/003', '2026-02-10', 'PT Tech Distributor', 18900000, NOW(), NOW());

INSERT INTO beli_detail (beli_header_id, barang_id, qty, harga, subtotal)
VALUES 
(3, 7, 10, 800000, 8000000),
(3, 8, 8, 900000, 7200000),
(3, 9, 3, 1200000, 3600000);

UPDATE mstok SET stok_akhir = stok_akhir + 10 WHERE barang_id = 7;
UPDATE mstok SET stok_akhir = stok_akhir + 8 WHERE barang_id = 8;
UPDATE mstok SET stok_akhir = stok_akhir + 3 WHERE barang_id = 9;

INSERT INTO history_stok (barang_id, jenis_transaksi, no_transaksi, qty, tanggal, keterangan)
VALUES 
(7, 'beli', 'BLI/2026/003', 10, '2026-02-10', 'Pembelian dari PT Tech Distributor'),
(8, 'beli', 'BLI/2026/003', 8, '2026-02-10', 'Pembelian dari PT Tech Distributor'),
(9, 'beli', 'BLI/2026/003', 3, '2026-02-10', 'Pembelian dari PT Tech Distributor');

-- Penjualan 1: JUAL/2026/001
INSERT INTO jual_header (no_penjualan, tanggal, customer, total, created_at, updated_at)
VALUES ('JUAL/2026/001', '2026-02-12', 'PT Customer Indonesia', 20950000, NOW(), NOW());

INSERT INTO jual_detail (jual_header_id, barang_id, qty, harga, subtotal)
VALUES 
(1, 1, 1, 17500000, 17500000),
(1, 2, 3, 350000, 1050000),
(1, 3, 2, 1200000, 2400000);

UPDATE mstok SET stok_akhir = stok_akhir - 1 WHERE barang_id = 1;
UPDATE mstok SET stok_akhir = stok_akhir - 3 WHERE barang_id = 2;
UPDATE mstok SET stok_akhir = stok_akhir - 2 WHERE barang_id = 3;

INSERT INTO history_stok (barang_id, jenis_transaksi, no_transaksi, qty, tanggal, keterangan)
VALUES 
(1, 'jual', 'JUAL/2026/001', -1, '2026-02-12', 'Penjualan ke PT Customer Indonesia'),
(2, 'jual', 'JUAL/2026/001', -3, '2026-02-12', 'Penjualan ke PT Customer Indonesia'),
(3, 'jual', 'JUAL/2026/001', -2, '2026-02-12', 'Penjualan ke PT Customer Indonesia');

-- Penjualan 2: JUAL/2026/002
INSERT INTO jual_header (no_penjualan, tanggal, customer, total, created_at, updated_at)
VALUES ('JUAL/2026/002', '2026-02-14', 'CV Tech Solution', 4850000, NOW(), NOW());

INSERT INTO jual_detail (jual_header_id, barang_id, qty, harga, subtotal)
VALUES 
(2, 2, 4, 350000, 1400000),
(2, 4, 1, 2800000, 2800000),
(2, 5, 1, 650000, 650000);

UPDATE mstok SET stok_akhir = stok_akhir - 4 WHERE barang_id = 2;
UPDATE mstok SET stok_akhir = stok_akhir - 1 WHERE barang_id = 4;
UPDATE mstok SET stok_akhir = stok_akhir - 1 WHERE barang_id = 5;

INSERT INTO history_stok (barang_id, jenis_transaksi, no_transaksi, qty, tanggal, keterangan)
VALUES 
(2, 'jual', 'JUAL/2026/002', -4, '2026-02-14', 'Penjualan ke CV Tech Solution'),
(4, 'jual', 'JUAL/2026/002', -1, '2026-02-14', 'Penjualan ke CV Tech Solution'),
(5, 'jual', 'JUAL/2026/002', -1, '2026-02-14', 'Penjualan ke CV Tech Solution');

-- Penjualan 3: JUAL/2026/003
INSERT INTO jual_header (no_penjualan, tanggal, customer, total, created_at, updated_at)
VALUES ('JUAL/2026/003', '2026-02-16', 'Toko Komputer Sejahtera', 9200000, NOW(), NOW());

INSERT INTO jual_detail (jual_header_id, barang_id, qty, harga, subtotal)
VALUES 
(3, 7, 5, 1100000, 5500000),
(3, 8, 3, 1300000, 3900000);

UPDATE mstok SET stok_akhir = stok_akhir - 5 WHERE barang_id = 7;
UPDATE mstok SET stok_akhir = stok_akhir - 3 WHERE barang_id = 8;

INSERT INTO history_stok (barang_id, jenis_transaksi, no_transaksi, qty, tanggal, keterangan)
VALUES 
(7, 'jual', 'JUAL/2026/003', -5, '2026-02-16', 'Penjualan ke Toko Komputer Sejahtera'),
(8, 'jual', 'JUAL/2026/003', -3, '2026-02-16', 'Penjualan ke Toko Komputer Sejahtera');

-- Summary Report
SELECT '=== DATA SEEDING COMPLETED ===' as status;
SELECT 'Total Users: ' || COUNT(*) as info FROM users;
SELECT 'Total Barang: ' || COUNT(*) as info FROM master_barang;
SELECT 'Total Pembelian: ' || COUNT(*) as info FROM beli_header;
SELECT 'Total Penjualan: ' || COUNT(*) as info FROM jual_header;
SELECT 'Total History Stok: ' || COUNT(*) as info FROM history_stok;

SELECT 
    mb.kode_barang,
    mb.nama_barang,
    ms.stok_akhir,
    mb.harga_jual
FROM master_barang mb
LEFT JOIN mstok ms ON mb.id = ms.barang_id
ORDER BY mb.kode_barang;
