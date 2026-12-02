# AGENTS.md

Panduan untuk AI coding assistant dan manusia yang bekerja di repo ini.

## Perintah

```bash
make db-up   # PostgreSQL lokal untuk test
make test    # go test -race ./... (butuh database)
make lint    # gofmt + go vet
make image   # docker build
```

Semua test harus hijau dan `make lint` bersih sebelum commit.

## Konvensi

- Kode, identifier, dan komentar dalam bahasa Inggris; istilah domain tetap Bahasa
  Indonesia (`tagihan`, `pembayaran`, `denda`). Dokumen untuk operator (`RUNBOOK.md`)
  dalam Bahasa Indonesia.
- Waktu hanya lewat `clock.Clock`; tanggal bisnis memakai `clock.TanggalWIB`.
- Konfigurasi dari environment variable, dibaca di `cmd/`.
- Jangan mengubah migrasi yang sudah ada (`001`–`003`); perubahan skema = file baru.
- Integration test memakai `testutil.NewDB(t)`.
- File shell script diawali `set -euo pipefail`.

## Larangan

- Jangan mengubah, menghapus, atau men-skip test yang sudah ada agar lulus. Jika
  menurutmu sebuah test salah, jelaskan di `DECISIONS.md`.
- Jangan mengubah kode bisnis di `internal/tagihan`, `internal/pembayaran`,
  `internal/insentif`.
- Jangan menambah dependency Go atau tool tanpa alasan yang ditulis di `DECISIONS.md`.
- Jangan mengubah kontrak di `docs/requirements.md` §3.
- Jangan commit `.env`, `deploy/.env`, atau kredensial apa pun.
