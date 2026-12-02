package insentif

import (
	"testing"
	"time"
)

func tanggal(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestProgramAktif(t *testing.T) {
	p := Program{
		Kode:          "PBB10",
		BerlakuMulai:  tanggal(2025, 7, 1),
		BerlakuSampai: tanggal(2025, 8, 31),
	}
	cases := []struct {
		name    string
		tanggal time.Time
		want    bool
	}{
		{"before start", tanggal(2025, 6, 30), false},
		{"on start date", tanggal(2025, 7, 1), true},
		{"middle of period", tanggal(2025, 8, 15), true},
		{"after end", tanggal(2025, 9, 1), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.Aktif(tc.tanggal); got != tc.want {
				t.Fatalf("Aktif(%s) = %v, want %v", tc.tanggal.Format(time.DateOnly), got, tc.want)
			}
		})
	}
}

// Regression: the last day of the period used to be rejected (< instead of <=).
func TestProgramAktifOnLastDay(t *testing.T) {
	p := Program{BerlakuMulai: tanggal(2025, 7, 1), BerlakuSampai: tanggal(2025, 8, 31)}
	if !p.Aktif(tanggal(2025, 8, 31)) {
		t.Fatal("program must be active on berlaku_sampai")
	}
}

func TestProgramCekBerlaku(t *testing.T) {
	p := Program{BerlakuMulai: tanggal(2025, 7, 1), BerlakuSampai: tanggal(2025, 8, 31)}
	if err := p.CekBerlaku(tanggal(2025, 6, 30)); err != ErrBelumBerlaku {
		t.Fatalf("before start: got %v, want ErrBelumBerlaku", err)
	}
	if err := p.CekBerlaku(tanggal(2025, 9, 1)); err != ErrKedaluwarsa {
		t.Fatalf("after end: got %v, want ErrKedaluwarsa", err)
	}
}

func TestProgramPotongan(t *testing.T) {
	maks := func(v int64) *int64 { return &v }
	cases := []struct {
		name  string
		p     Program
		pokok int64
		want  int64
	}{
		{"percentage", Program{Jenis: JenisPersen, Nilai: 10}, 1_000_000, 100_000},
		{"percentage rounds down", Program{Jenis: JenisPersen, Nilai: 10}, 1_234_567, 123_456},
		{"regulatory cap without program cap", Program{Jenis: JenisPersen, Nilai: 10}, 12_500_000, 500_000},
		{"program cap below regulatory cap", Program{Jenis: JenisPersen, Nilai: 5, MaksPotongan: maks(250_000)}, 10_000_000, 250_000},
		{"program cap above regulatory cap", Program{Jenis: JenisPersen, Nilai: 50, MaksPotongan: maks(750_000)}, 10_000_000, 500_000},
		{"nominal", Program{Jenis: JenisNominal, Nilai: 80_000}, 1_000_000, 80_000},
		{"never more than pokok", Program{Jenis: JenisNominal, Nilai: 80_000}, 50_000, 50_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.p.Potongan(tc.pokok); got != tc.want {
				t.Fatalf("Potongan = %d, want %d", got, tc.want)
			}
		})
	}
}
