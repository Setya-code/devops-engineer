// Package insentif handles PBB-P2 incentive programs (pengurangan pokok).
package insentif

import (
	"time"

	"ebayar/internal/platform/apperr"
)

// Jenis is the kind of reduction a program gives.
type Jenis string

// Program kinds, as stored in program_insentif.jenis.
const (
	JenisPersen  Jenis = "PERSEN"  // Nilai is a whole percentage, e.g. 10 = 10%
	JenisNominal Jenis = "NOMINAL" // Nilai is a fixed amount in Rupiah
)

// MaksPotonganPeraturan is the regulatory cap per bill, applied to every
// program regardless of its own maks_potongan (docs/requirements.md §4.2).
const MaksPotonganPeraturan int64 = 500_000

// Program is one incentive program. BerlakuMulai and BerlakuSampai are WIB
// calendar dates. MaksPotongan is nil when the row has no cap stored.
type Program struct {
	Kode          string
	Nama          string
	Jenis         Jenis
	Nilai         int64
	MaksPotongan  *int64
	MinPokok      int64
	Kuota         int
	BerlakuMulai  time.Time
	BerlakuSampai time.Time
}

// Business errors of this package.
var (
	ErrTidakDitemukan = apperr.New(apperr.NotFound, "INSENTIF_TIDAK_DITEMUKAN", "Kode insentif tidak ditemukan")
	ErrBelumBerlaku   = apperr.New(apperr.Unprocessable, "INSENTIF_BELUM_BERLAKU", "Program insentif belum berlaku")
	ErrKedaluwarsa    = apperr.New(apperr.Unprocessable, "INSENTIF_KEDALUWARSA", "Program insentif sudah berakhir")
)

// Aktif reports whether the program can be used on tanggal, a WIB calendar
// date (see clock.TanggalWIB). Both ends of the period are inclusive.
func (p Program) Aktif(tanggal time.Time) bool {
	return p.CekBerlaku(tanggal) == nil
}

// CekBerlaku returns ErrBelumBerlaku or ErrKedaluwarsa when tanggal is
// outside the program period, nil otherwise.
func (p Program) CekBerlaku(tanggal time.Time) error {
	if tanggal.Before(p.BerlakuMulai) {
		return ErrBelumBerlaku
	}
	if tanggal.After(p.BerlakuSampai) {
		return ErrKedaluwarsa
	}
	return nil
}

// Potongan returns the reduction for a bill with the given pokok. Percentage
// reductions are rounded down to whole Rupiah (see DECISIONS.md D2). The
// result never exceeds the program cap, the regulatory cap, or pokok.
func (p Program) Potongan(pokok int64) int64 {
	potongan := p.Nilai
	if p.Jenis == JenisPersen {
		potongan = pokok * p.Nilai / 100
	}
	batas := MaksPotonganPeraturan
	if p.MaksPotongan != nil {
		batas = min(batas, *p.MaksPotongan)
	}
	return min(potongan, batas, pokok)
}
