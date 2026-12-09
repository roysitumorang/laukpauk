-- a small legacy (MySQL) database with the tables laukpauk-migration reads
CREATE TABLE admin (id INT PRIMARY KEY, nama VARCHAR(100), telepon VARCHAR(20), username VARCHAR(50), createdBy INT NULL, createdAt DATETIME, updatedBy INT NULL, updatedAt DATETIME);
INSERT INTO admin VALUES (1, 'Benni', '081234500001', 'bigben', NULL, '2021-01-01 08:00:00', NULL, '2021-01-01 08:00:00'),
  (2, 'Staf Toko', '081234500002', 'staf1', 1, '2021-02-01 08:00:00', 1, '2021-02-01 08:00:00');
CREATE TABLE user (id INT PRIMARY KEY, kodeReferal VARCHAR(20), foto VARCHAR(100), nama VARCHAR(100), nomorHP VARCHAR(20), username VARCHAR(50), referencedBy INT NULL, verifyCode VARCHAR(10), isVerified TINYINT, createdAt DATETIME, updatedAt DATETIME);
INSERT INTO user VALUES (1, 'ANI001', 'user-default.png', 'ani lestari', '081234500011', 'ani', NULL, '', 1, '2022-01-01 08:00:00', '2022-01-02 08:00:00'),
  (2, '', 'user-default.png', 'budi', '081234500012', '', 1, '123456', 0, '2022-02-01 08:00:00', '2022-02-01 08:00:00'),
  (3, 'ani001', 'user-default.png', 'citra', '081234500013', 'citra', 0, NULL, 0, '2022-03-01 08:00:00', '2022-03-01 08:00:00');
CREATE TABLE penjual (id INT PRIMARY KEY, namaToko VARCHAR(100));
INSERT INTO penjual VALUES (1, 'Laukpauk Inpres'), (2, 'Toko Lain');
CREATE TABLE kategori_produk (id INT PRIMARY KEY, nama VARCHAR(100), keterangan TEXT, gambar VARCHAR(100), createdAt DATETIME, updatedAt DATETIME);
INSERT INTO kategori_produk VALUES (1, 'Sayur', 'Sayur segar', 'kategori-produk-default.png', '2021-01-01 08:00:00', '2021-01-01 08:00:00'),
  (2, 'Daging', '', 'kategori-produk-default.png', '2021-01-01 08:00:00', '2021-01-01 08:00:00'),
  (3, 'Paket', 'Paket belanja', 'kategori-produk-default.png', '2021-01-01 08:00:00', '2021-01-01 08:00:00');
CREATE TABLE produk (id INT PRIMARY KEY, foto VARCHAR(100), nama VARCHAR(100), idKategoriProduk INT, stokAvailable TINYINT, superior TINYINT, idPenjual INT, createdAt DATETIME, updatedAt DATETIME);
INSERT INTO produk VALUES (1, 'produk-default.png', 'Bayam', 1, 1, 1, 1, '2021-03-01 08:00:00', '2021-03-01 08:00:00'),
  (2, 'produk-default.png', 'Daging Sapi', 2, 1, 0, 1, '2021-03-01 08:00:00', '2021-03-01 08:00:00'),
  (3, 'produk-default.png', 'Bawang Merah', 1, 1, 0, 1, '2021-03-01 08:00:00', '2021-03-01 08:00:00'),
  (4, 'produk-default.png', 'Dari Toko Lain', 1, 1, 0, 2, '2021-03-01 08:00:00', '2021-03-01 08:00:00');
CREATE TABLE produk_harga (id INT PRIMARY KEY, idProduk INT, nama VARCHAR(50), harga INT, diskon INT, keterangan TEXT);
INSERT INTO produk_harga VALUES (1, 1, 'ikat', 5000, 500, ''), (2, 2, '1/2 Kg', 70000, 0, ''), (3, 2, 'Kg', 135000, 140000, ''),
  (4, 3, '1 Ons', 4000, 0, ''), (5, 4, 'pcs', 1000, 0, '');
CREATE TABLE produk_paket (id INT PRIMARY KEY, foto VARCHAR(100), nama VARCHAR(100), harga INT, diskon INT, stockAvailable TINYINT, superior TINYINT, keterangan TEXT, createdAt DATETIME, updatedAt DATETIME);
INSERT INTO produk_paket VALUES (1, 'paket-default.png', 'Paket Sop', 25000, 2000, 1, 0, 'Sayur sop lengkap', '2021-04-01 08:00:00', '2021-04-01 08:00:00');
CREATE TABLE banner (id INT PRIMARY KEY, nama VARCHAR(100), keterangan TEXT, gambar VARCHAR(100), shown TINYINT, createdAt DATETIME, updatedAt DATETIME);
INSERT INTO banner VALUES (1, 'Panen', 'Sayur segar', 'panen.png', 1, '2021-05-01 08:00:00', '2021-05-01 08:00:00');
CREATE TABLE resep (id INT PRIMARY KEY, foto VARCHAR(100), nama VARCHAR(100), keterangan TEXT, igLink VARCHAR(200), fbLink VARCHAR(200), createdAt DATETIME, updatedAt DATETIME);
INSERT INTO resep VALUES (1, 'resep-default.png', 'Sop Daging', 'Sop hangat', '', '', '2021-06-01 08:00:00', '2021-06-01 08:00:00');
CREATE TABLE resep_cara_buat (id INT PRIMARY KEY, idResep INT, langkah TEXT);
INSERT INTO resep_cara_buat VALUES (1, 1, 'Rebus daging'), (2, 1, 'Masukkan sayur');
CREATE TABLE resep_item (id INT PRIMARY KEY, idResep INT, idProduk INT, takaran VARCHAR(50), catatan TEXT);
INSERT INTO resep_item VALUES (1, 1, 2, '1/2 kg', 'potong dadu'), (2, 1, 1, '2 ikat', ''), (3, 1, 3, 'secukupnya', 'iris tipis');
