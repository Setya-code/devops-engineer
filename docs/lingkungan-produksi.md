# Lingkungan Produksi — Catatan dari Pusdatin

Disusun dari email dan notulen rapat dengan Pusdatin (Oktober–November 2026). Data fiktif.

## 1. Server

- Nama: `app-ebayar-01`. Ubuntu Server 24.04 LTS, 4 vCPU, 8 GB RAM, satu disk 40 GB
  (sistem operasi, `/var/lib/docker`, dan data PostgreSQL ada di disk yang sama).
- Docker Engine 27 dengan Compose v2. Konfigurasi daemon Docker masih bawaan
  (`/etc/docker/daemon.json` tidak ada) dan tidak akan diubah Pusdatin.
- Jam sistem server dalam UTC (bawaan image VM Pusdatin). Semua jadwal operasional di
  bawah ini dalam WIB.
- Patch OS rutin setiap Minggu kedua pukul 02.00 WIB, diakhiri reboot VM. Tidak ada
  petugas yang menyalakan ulang aplikasi secara manual setelah reboot.

## 2. Jaringan

- Server berada di segmen DMZ-OPD bersama ±30 server aplikasi OPD lain.
- Firewall host (UFW) aktif dan hanya membuka port 22 (dari bastion) dan 443.
- Nginx di host (dikelola Pusdatin) menerima HTTPS untuk `ebayar.bpkd.example` dan
  meneruskan ke `http://127.0.0.1:<API_PORT>`. Tidak ada akses lain ke API dari luar host.
- Jika upstream membalas 502/503, Nginx menampilkan halaman "Layanan sedang dalam
  pemeliharaan".

## 3. Rilis 1.0 yang sedang berjalan

- Dideploy 12 Agustus 2026 dengan `deploy/compose.yml` dan `Dockerfile` yang ada di repo
  ini: repo di-clone ke `/opt/ebayar`, lalu dari folder itu operator menjalankan
  `docker compose -f deploy/compose.yml up -d` (image di-build di server, `build: ..`).
- Database dibuat saat deploy itu dan sejak itu berisi data pembayaran asli.
  Belum pernah ada backup.
- Temuan audit keamanan Pusdatin (Oktober 2026): password database tertulis di
  repository. Pusdatin sudah membuat password baru dan akan memasangnya saat rilis 1.1.

## 4. Mulai rilis 1.1

- Server **tidak lagi** mem-build dari source. Di server hanya ada folder
  `/opt/ebayar/deploy/` (isi folder `deploy/` dari tag rilis) dan file
  `/opt/ebayar/deploy/.env` (pemilik root, mode 600) yang ditulis Pusdatin.
- Image diambil dari registry Pusdatin `registry.bpkd.example`. Aturan registry:
  - ukuran image aplikasi (seperti yang tampil di `docker image ls`) maksimal 50 MB;
  - tag yang sudah ada tidak bisa ditimpa, kecuali tag `latest`;
  - akun push untuk CI: secret GitHub `REGISTRY_USER` dan `REGISTRY_PASSWORD`.
- Password dari generator Pusdatin panjangnya 24 karakter dan bisa mengandung simbol
  `@ : / ? # % + &`. Nilai di `.env` selalu ditulis dalam tanda kutip tunggal.

## 5. Operasional

- **Jendela deploy:** Kamis 21.00–22.00 WIB. Downtime maksimal 5 menit. Bank tetap
  mengirim pembayaran pada jam itu; gateway bank mengulang request yang gagal dengan
  `Idempotency-Key` yang sama.
- **Rollback:** jika rilis bermasalah, operator harus bisa kembali ke versi sebelumnya
  dalam 10 menit tanpa kehilangan pembayaran yang masuk di antaranya.
- **Log:** agen log Pusdatin membaca log Docker (driver `json-file`) dari semua container
  dan meneruskannya ke SIEM. File log lain di dalam container tidak dikumpulkan.
  Setelah insiden disk penuh karena log container di server OPD lain (Mei 2026), log setiap
  container wajib dibatasi maksimal 30 MB.
- **Monitoring:** monitor Pusdatin memanggil `https://ebayar.bpkd.example/readyz` setiap
  30 detik; tiga kali berturut-turut bukan 200 → petugas jaga dipanggil.
- **Backup:** Pusdatin menyediakan NFS di `/mnt/backup` pada host. Yang diminta: backup
  harian pukul 01.00 WIB, disimpan 14 hari, ditambah backup sesaat sebelum setiap upgrade.
  Prosedur restore harus pernah dicoba, bukan hanya ditulis.
