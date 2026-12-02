# API e-Bayar (ringkas)

Cukup untuk mencoba stack. Data contoh: `scripts/seed.sql`.

| Method | Path | Keterangan |
| --- | --- | --- |
| `GET` | `/healthz` | status proses |
| `GET` | `/tagihan/{kode_bayar}` | rincian tagihan: `pokok`, `denda`, `total`, `status` |
| `POST` | `/insentif/validasi` | `{"kode_bayar": "...", "kode_insentif": "..."}` → rincian potongan |
| `POST` | `/tagihan/{kode_bayar}/bayar` | header `Idempotency-Key`; body `{"jumlah_bayar": <total>}` → `201` + `ntpd` |

Denda dihitung dari tanggal hari ini dalam WIB, jadi `total` berubah mengikuti tanggal.
Contoh:

```bash
curl -s localhost:8080/tagihan/3171000000000001
curl -s -X POST localhost:8080/tagihan/3171000000000001/bayar \
  -H 'Idempotency-Key: coba-1' -d '{"jumlah_bayar": <total dari perintah sebelumnya>}'
```

Error selalu berbentuk `{"error": {"code": "...", "message": "..."}}`.
