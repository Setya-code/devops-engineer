# e-Bayar PBB-P2 — Tes Take-Home DevOps Engineer

API pembayaran PBB-P2 online di lingkungan BPKD (data, server, dan aturan dalam repo ini
fiktif). Rilis 1.0 sudah berjalan di produksi dengan cara deploy yang dibuat terburu-buru.
Tugas kamu menyiapkan **rilis 1.1 agar bisa dideploy, di-upgrade, dipantau, dan
di-rollback dengan aman** di server Pusdatin, tanpa kehilangan data yang sudah ada.

Kamu **boleh dan diharapkan memakai AI coding assistant**. Yang kami nilai adalah hasil
akhirnya dan cara kamu mengarahkan AI: ketelitian, kebenaran, dan artefak yang mudah
dirawat operator.

## Tugas

Penuhi `docs/requirements.md` (sumber kebenaran). Fakta server dan aturan Pusdatin ada
di `docs/lingkungan-produksi.md`.

Ketentuan:

- Baca **seluruh** dokumen di `docs/`. Detail lingkungan produksi mudah terlewat.
- Bagian "Kontrak" di requirements §3 dipakai operator dan penilaian otomatis; jangan diubah.
- Tulis test untuk kode Go yang kamu tambah atau ubah.
- Jika menemukan hal yang tidak jelas atau saling bertentangan, ambil keputusan yang bisa
  kamu pertanggungjawabkan dan **catat di `DECISIONS.md`**.
- Catat prompt penting dan koreksi yang kamu lakukan terhadap AI di `AI_LOG.md`.
- Commit secara bertahap (jangan satu commit besar di akhir).

Waktu pengerjaan 3 jam, sesuai sesi tes (Sesi II, pukul 13.00–16.00 WIB).

## Setup

Kebutuhan: Go 1.23+, Docker (atau Podman) dengan Compose v2.

```bash
make db-up        # PostgreSQL lokal kosong di 127.0.0.1:5435 (untuk test)
make test         # semua test Go (setiap test membuat schema sendiri)
make lint         # gofmt + go vet
make image        # build image dari Dockerfile
```

Untuk mencoba stack produksi di laptop, buat `deploy/.env` sendiri (jangan di-commit).
Kamu tidak punya akses ke server atau registry Pusdatin; uji semuanya secara lokal.

## Struktur

```
cmd/api/              entry point HTTP server
internal/server/      wiring semua handler (server.New)
internal/tagihan/     tagihan + denda          ┐
internal/pembayaran/  insentif + pembayaran    ├ kode bisnis: jangan diubah
internal/insentif/    program insentif         ┘
internal/platform/    clock (WIB), apperr, httpx
internal/testutil/    schema PostgreSQL kosong per test
migrations/           001, 002 (rilis 1.0), 003 (rilis 1.1)
scripts/seed.sql      data contoh untuk mencoba API
deploy/compose.yml    stack produksi rilis 1.0
docs/                 requirements, lingkungan produksi, API
```

## Pengumpulan

1. Commit semua pekerjaanmu.
2. Zip **seluruh folder repo ini, termasuk folder tersembunyi `.git`** (riwayat
   commit ikut dinilai), tanpa `node_modules/` dan `.venv/`. Buka zip-nya dan
   pastikan folder `.git` ada di dalamnya.
3. Beri nama `P-xxxx_devops-engineer.zip` (P-xxxx = nomor ujianmu di lampiran
   pengumuman), lalu unggah lewat Google Form
   *Unggah Jawaban — Sesi II* paling lambat **16.15 WIB**. Waktu kirim di Google Form yang menjadi acuan.

Yang dinilai: semua artefak di requirements §4. Setelah itu ada sesi live 35 menit untuk membahas keputusanmu dan mengerjakan perubahan kecil bersama.
