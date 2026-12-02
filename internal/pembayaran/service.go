package pembayaran

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ebayar/internal/platform/clock"
	"ebayar/internal/tagihan"
)

// Service validates incentives and records payments.
type Service struct {
	db    *pgxpool.Pool
	clock clock.Clock
}

// NewService creates a Service.
func NewService(db *pgxpool.Pool, clk clock.Clock) *Service {
	return &Service{db: db, clock: clk}
}

// Validasi computes the amounts for paying kodeBayar with kodeInsentif.
// It never writes.
func (s *Service) Validasi(ctx context.Context, kodeBayar, kodeInsentif string) (Rincian, error) {
	if !tagihan.ValidKodeBayar(kodeBayar) || kodeInsentif == "" {
		return Rincian{}, ErrValidasi
	}
	t, err := getTagihan(ctx, s.db, kodeBayar, false)
	if err != nil {
		return Rincian{}, err
	}
	return hitung(ctx, s.db, t, &kodeInsentif, clock.TanggalWIB(s.clock.Now()), false)
}

// Bayar records a payment. A retry with the same idempotency key and the same
// request returns the stored payment instead of paying twice.
func (s *Service) Bayar(ctx context.Context, in BayarInput) (Pembayaran, error) {
	if !ValidIdempotencyKey(in.IdempotencyKey) {
		return Pembayaran{}, ErrIdempotencyWajib
	}
	if !tagihan.ValidKodeBayar(in.KodeBayar) || in.JumlahBayar <= 0 || (in.KodeInsentif != nil && *in.KodeInsentif == "") {
		return Pembayaran{}, ErrValidasi
	}
	hash := in.requestHash()
	if p, found, err := replay(ctx, s.db, in.IdempotencyKey, hash); found || err != nil {
		return p, err
	}

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Pembayaran{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	// Lock order is always tagihan → program, so concurrent payments cannot deadlock.
	t, err := getTagihan(ctx, tx, in.KodeBayar, true)
	if err != nil {
		return Pembayaran{}, err
	}
	// A concurrent retry of this request may have committed while we waited for the lock.
	if p, found, err := replay(ctx, tx, in.IdempotencyKey, hash); found || err != nil {
		return p, err
	}

	now := s.clock.Now().Truncate(time.Second)
	rincian, err := hitung(ctx, tx, t, in.KodeInsentif, clock.TanggalWIB(now), true)
	if err != nil {
		return Pembayaran{}, err
	}
	if rincian.TotalBayar != in.JumlahBayar {
		return Pembayaran{}, ErrJumlahTidakSesuai
	}

	ntpd, err := nextNTPD(ctx, tx, now.In(clock.WIB))
	if err != nil {
		return Pembayaran{}, err
	}
	p := Pembayaran{NTPD: ntpd, Rincian: rincian, DibayarPada: now}
	if err := insertPembayaran(ctx, tx, p, in.IdempotencyKey, hash); err != nil {
		return Pembayaran{}, err
	}
	if err := tandaiLunas(ctx, tx, t.KodeBayar); err != nil {
		return Pembayaran{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Pembayaran{}, fmt.Errorf("commit pembayaran %s: %w", t.KodeBayar, err)
	}
	return p, nil
}

func replay(ctx context.Context, q querier, key, hash string) (Pembayaran, bool, error) {
	p, storedHash, found, err := findByIdempotencyKey(ctx, q, key)
	if err != nil || !found {
		return Pembayaran{}, false, err
	}
	if storedHash != hash {
		return Pembayaran{}, true, ErrIdempotencyDipakai
	}
	return p, true, nil
}

// hitung applies the checks in the order of docs/requirements.md §7 and
// returns the amount breakdown. lock=true takes the program row lock.
func hitung(ctx context.Context, q querier, t tagihan.Tagihan, kodeInsentif *string, hariIni time.Time, lock bool) (Rincian, error) {
	if t.Status == tagihan.StatusLunas {
		return Rincian{}, ErrSudahLunas
	}
	r := Rincian{
		KodeBayar:    t.KodeBayar,
		NPWPD:        t.NPWPD,
		KodeInsentif: kodeInsentif,
		Pokok:        t.Pokok,
		Denda:        tagihan.HitungDenda(t.Pokok, t.JatuhTempo, hariIni),
	}
	if kodeInsentif != nil {
		p, err := getProgram(ctx, q, *kodeInsentif, lock)
		if err != nil {
			return Rincian{}, err
		}
		if err := p.CekBerlaku(hariIni); err != nil {
			return Rincian{}, err
		}
		if t.Pokok < p.MinPokok {
			return Rincian{}, ErrPokokDiBawahMin
		}
		dipakaiWP, total, err := pemakaian(ctx, q, p.Kode, t.NPWPD)
		if err != nil {
			return Rincian{}, err
		}
		if dipakaiWP {
			return Rincian{}, ErrInsentifDipakai
		}
		if total >= p.Kuota {
			return Rincian{}, ErrKuotaHabis
		}
		r.Potongan = p.Potongan(t.Pokok)
	}
	r.TotalBayar = r.Pokok - r.Potongan + r.Denda
	return r, nil
}
