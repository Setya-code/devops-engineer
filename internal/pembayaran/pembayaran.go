// Package pembayaran validates incentive codes against a bill and records
// payments. It combines tagihan (pokok, denda) and insentif (potongan).
package pembayaran

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"time"

	"ebayar/internal/platform/apperr"
)

// Rincian is the amount breakdown for one bill, with or without incentive.
type Rincian struct {
	KodeBayar    string
	NPWPD        string
	KodeInsentif *string
	Pokok        int64
	Potongan     int64
	Denda        int64
	TotalBayar   int64
}

// Pembayaran is one recorded payment.
type Pembayaran struct {
	NTPD        string
	Rincian     Rincian
	DibayarPada time.Time
}

// BayarInput is a payment request from the bank gateway.
type BayarInput struct {
	KodeBayar      string
	KodeInsentif   *string
	JumlahBayar    int64
	IdempotencyKey string
}

// Business errors of this package.
var (
	ErrValidasi           = apperr.New(apperr.Invalid, "VALIDASI_GAGAL", "Data request tidak lengkap atau tidak valid")
	ErrIdempotencyWajib   = apperr.New(apperr.Invalid, "IDEMPOTENCY_KEY_WAJIB", "Header Idempotency-Key wajib diisi (1-64 karakter huruf, angka, - atau _)")
	ErrIdempotencyDipakai = apperr.New(apperr.Unprocessable, "IDEMPOTENCY_KEY_DIPAKAI", "Idempotency-Key sudah dipakai untuk request lain")
	ErrSudahLunas         = apperr.New(apperr.Conflict, "TAGIHAN_SUDAH_LUNAS", "Tagihan sudah dibayar")
	ErrInsentifDipakai    = apperr.New(apperr.Conflict, "INSENTIF_SUDAH_DIPAKAI", "Wajib pajak sudah pernah memakai program insentif ini")
	ErrKuotaHabis         = apperr.New(apperr.Conflict, "KUOTA_HABIS", "Kuota program insentif sudah habis")
	ErrPokokDiBawahMin    = apperr.New(apperr.Unprocessable, "POKOK_DI_BAWAH_MINIMUM", "Pokok tagihan belum memenuhi minimum program insentif")
	ErrJumlahTidakSesuai  = apperr.New(apperr.Unprocessable, "JUMLAH_TIDAK_SESUAI", "Jumlah bayar tidak sama dengan total tagihan")
)

var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ValidIdempotencyKey reports whether key has the allowed format.
func ValidIdempotencyKey(key string) bool {
	return idempotencyKeyPattern.MatchString(key)
}

// requestHash fingerprints the parts of a request that must match when an
// idempotency key is reused.
func (in BayarInput) requestHash() string {
	kode := ""
	if in.KodeInsentif != nil {
		kode = *in.KodeInsentif
	}
	sum := sha256.Sum256([]byte(in.KodeBayar + "|" + kode + "|" + strconv.FormatInt(in.JumlahBayar, 10)))
	return hex.EncodeToString(sum[:])
}
