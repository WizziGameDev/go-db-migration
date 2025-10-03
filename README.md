# 🛠️ Database Migration dengan Golang-Migrate

Dokumentasi ini menjelaskan cara menggunakan [golang-migrate/migrate](https://github.com/golang-migrate/migrate) untuk mengelola migration database di proyek Go.

---

## 📥 Instalasi

Install migrate CLI dengan dukungan PostgreSQL, MySQL, dan MongoDB:

```bash
go install -tags 'postgres, mysql, mongodb' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

---

## 📂 Membuat File Migration

Migration memiliki **2 jenis file**:
- ⬆️ **up** → digunakan untuk membuat/menambah schema (misal: create table).
- ⬇️ **down** → digunakan untuk menghapus/mengubah schema (misal: drop table).

Contoh membuat migration untuk table `category`:

```bash
migrate create -ext sql -dir db/migration create_table_category
```

Folder `db/migration` akan berisi dua file SQL:
- `xxxxxx_create_table_category.up.sql`
- `xxxxxx_create_table_category.down.sql`

---

## ▶️ Menjalankan Migration

Jalankan perintah berikut untuk menjalankan semua migration ke database:

```bash
migrate -database "mysql://root:12345@tcp(127.0.0.1:3306)/golang_db_migration" -path db/migration up
```

Rollback (down) semua migration:

```bash
migrate -database "mysql://root:12345@tcp(127.0.0.1:3306)/golang_db_migration" -path db/migration down
```

---

## 🔀 Versi & Partial Migration

Secara default, migration hanya akan menjalankan file yang **belum pernah dieksekusi**.  
Jika ingin mengubah schema sebelumnya, buatlah file migration baru.

### Menjalankan sebagian migration

- ⬆️ **Up 1 migration saja**:
  ```bash
  migrate -database "mysql://root:12345@tcp(127.0.0.1:3306)/golang_db_migration" -path db/migration up 1
  ```

- ⬇️ **Down 1 migration saja**:
  ```bash
  migrate -database "mysql://root:12345@tcp(127.0.0.1:3306)/golang_db_migration" -path db/migration down 1
  ```

---

## ⚠️ Mengatasi Error *Dirty Migration*

Jika terjadi error **dirty** (biasanya karena query/syntax error pada migration `up`), maka:

1. 🗑️ **Hapus manual** tabel yang terlanjur dibuat.
2. 🔎 Cek versi migration saat ini:
   ```bash
   migrate -database "mysql://root:12345@tcp(127.0.0.1:3306)/golang_db_migration" -path db/migration version
   ```
3. 🛠️ Gunakan `force` untuk mengatur ulang versi agar bisa melanjutkan migration:
   ```bash
   migrate -database "mysql://root:12345@tcp(127.0.0.1:3306)/golang_db_migration" -path db/migration force <version_saat_ini>
   ```

---

## 📝 Catatan

- Migration yang sudah pernah dijalankan **tidak akan dieksekusi ulang**.
- Selalu gunakan migration file baru jika ingin mengubah schema yang sudah ada.
- Gunakan `up <N>` dan `down <N>` untuk melakukan migrasi bertahap.
- Hati-hati saat mengatasi *dirty migration*, karena kesalahan bisa merusak struktur database.

---

## 📚 Referensi

- [golang-migrate/migrate](https://github.com/golang-migrate/migrate)