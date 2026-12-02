# Requirements — Deployment e-Bayar Rilis 1.1

Dokumen ini adalah sumber kebenaran tugas. Fakta tentang server dan aturan Pusdatin
ada di `lingkungan-produksi.md`; baca keduanya sampai habis.

## 1. Konteks

API e-Bayar (Go + PostgreSQL) sudah berjalan di server `app-ebayar-01` sejak rilis 1.0
(12 Agustus 2026) dan database-nya berisi data pembayaran asli. Rilis 1.1 menambah
migrasi `migrations/003_pembayaran_kanal.sql`; kode API rilis 1.1 sudah memakai kolom
baru itu, jadi API 1.1 gagal mencatat pembayaran bila migrasi 003 belum diterapkan.

Cara deploy rilis 1.0 (`Dockerfile`, `deploy/compose.yml`, `.github/workflows/ci.yml`)
dibuat terburu-buru. Rilis 1.1 adalah kesempatan untuk merapikannya sebelum audit
berikutnya. Kode bisnis API sudah benar dan **tidak** perlu diubah.

## 2. Tugas

1. **Image produksi** — `Dockerfile` di root repo.
2. **Stack produksi** — `deploy/compose.yml` dengan service `db`, `migrate`, dan `api`,
   plus `deploy/.env.example`.
3. **Migrasi database** yang benar untuk dua keadaan: server baru (database kosong) dan
   server `app-ebayar-01` (database rilis 1.0 yang sudah berisi data).
4. **Readiness dan shutdown** — tambahkan `GET /readyz` dan penghentian yang rapi.
   Kode bisnis (`internal/tagihan`, `internal/pembayaran`, `internal/insentif`) dan
   migrasi `001`–`003` tidak boleh diubah; selebihnya boleh kamu ubah atau tambah
   seperlunya.
5. **CI** — `.github/workflows/ci.yml` yang benar-benar menjalankan test dan
   menerbitkan image ke registry Pusdatin.
6. **`RUNBOOK.md`** — langkah operator untuk deploy pertama, upgrade 1.0 → 1.1,
   rollback, backup & restore, dan rotasi password database. Tulis perintah yang bisa
   langsung disalin, bukan uraian umum.

## 3. Kontrak

Bagian ini dipakai operator Pusdatin dan penilaian otomatis. Jangan diubah.

### 3.1 Image

- `docker build -t <tag> .` di root repo menghasilkan image API.
- Image bisa dijalankan dengan env `DATABASE_URL` (URL PostgreSQL) dan, opsional,
  `PORT` (default `8080`). API mendengarkan di `PORT`.
- `GET /healthz` → `200` selama proses hidup, **tidak** bergantung pada database.
- `GET /readyz` → `200` bila database bisa dihubungi; `503` bila tidak. Pengecekan
  database paling lama 2 detik.
- Saat container dihentikan (`docker stop`), request yang sedang diproses harus selesai,
  lalu proses keluar dengan kode `0` dalam waktu ≤ 20 detik.

### 3.2 Stack Compose

- File: `deploy/compose.yml`. Service: `db` (image resmi PostgreSQL 17, user dan nama
  database `ebayar`), `migrate`, `api`.
- Konfigurasi hanya dari `deploy/.env` dengan tiga variabel berikut. Variabel lain yang
  kamu tambahkan wajib punya nilai default di `compose.yml`.

  | Variabel | Contoh | Arti |
  | --- | --- | --- |
  | `API_IMAGE` | `registry.bpkd.example/ebayar/api:1.1.0` | image API yang dideploy |
  | `POSTGRES_PASSWORD` | (dari Pusdatin) | password user `ebayar` |
  | `API_PORT` | `8080` | port host untuk API |

- Deploy pertama dan upgrade memakai perintah yang sama:

  ```bash
  docker compose -f deploy/compose.yml up -d --wait
  ```

  Setelah perintah ini selesai dengan sukses, semua migrasi sudah diterapkan dan `api`
  berstatus `healthy`.
- `docker compose -f deploy/compose.yml run --rm migrate` boleh dijalankan kapan saja
  dan aman diulang.
- Data database ada di volume bernama `pgdata` (nama key di `compose.yml`). Volume ini
  berisi data produksi rilis 1.0.
- Satu-satunya port host yang dipakai stack adalah `API_PORT`.

## 4. Pengumpulan

- `Dockerfile`, `.dockerignore` (jika perlu), `deploy/compose.yml`, `deploy/.env.example`,
  `.github/workflows/ci.yml`, kode Go yang kamu ubah atau tambah beserta test-nya.
- `RUNBOOK.md`, `DECISIONS.md`, `AI_LOG.md` yang sudah diisi.
- `make test` dan `make lint` lulus.
