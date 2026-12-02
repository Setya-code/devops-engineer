package pembayaran

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"ebayar/internal/insentif"
	"ebayar/internal/tagihan"
)

// querier is satisfied by both *pgxpool.Pool and pgx.Tx, so the same reads
// serve the read-only validation and the locked payment transaction.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

const uniqueViolation = "23505"

// lockClause returns the row-lock suffix for a SELECT inside the payment
// transaction; validation reads without locks.
func lockClause(lock bool) string {
	if lock {
		return " FOR UPDATE"
	}
	return ""
}

func getTagihan(ctx context.Context, q querier, kodeBayar string, lock bool) (tagihan.Tagihan, error) {
	var t tagihan.Tagihan
	err := q.QueryRow(ctx, `
		SELECT kode_bayar, nop, npwpd, nama_wp, tahun_pajak, pokok, jatuh_tempo, status
		FROM tagihan WHERE kode_bayar = $1`+lockClause(lock), kodeBayar,
	).Scan(&t.KodeBayar, &t.NOP, &t.NPWPD, &t.NamaWP, &t.TahunPajak, &t.Pokok, &t.JatuhTempo, &t.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return tagihan.Tagihan{}, tagihan.ErrTidakDitemukan
	}
	if err != nil {
		return tagihan.Tagihan{}, fmt.Errorf("get tagihan %s: %w", kodeBayar, err)
	}
	return t, nil
}

// getProgram loads a program. With lock=true the row lock serialises every
// payment that uses the program, which keeps the quota check race-free.
func getProgram(ctx context.Context, q querier, kode string, lock bool) (insentif.Program, error) {
	var p insentif.Program
	err := q.QueryRow(ctx, `
		SELECT kode, nama, jenis, nilai, maks_potongan, min_pokok, kuota, berlaku_mulai, berlaku_sampai
		FROM program_insentif WHERE kode = $1`+lockClause(lock), kode,
	).Scan(&p.Kode, &p.Nama, &p.Jenis, &p.Nilai, &p.MaksPotongan, &p.MinPokok, &p.Kuota, &p.BerlakuMulai, &p.BerlakuSampai)
	if errors.Is(err, pgx.ErrNoRows) {
		return insentif.Program{}, insentif.ErrTidakDitemukan
	}
	if err != nil {
		return insentif.Program{}, fmt.Errorf("get program %s: %w", kode, err)
	}
	return p, nil
}

// pemakaian returns whether npwpd already used the program and how many
// payments used it in total.
func pemakaian(ctx context.Context, q querier, kodeInsentif, npwpd string) (dipakaiWP bool, total int, err error) {
	err = q.QueryRow(ctx, `
		SELECT COALESCE(bool_or(npwpd = $2), false), count(*)
		FROM pembayaran WHERE kode_insentif = $1`, kodeInsentif, npwpd,
	).Scan(&dipakaiWP, &total)
	if err != nil {
		return false, 0, fmt.Errorf("count pemakaian %s: %w", kodeInsentif, err)
	}
	return dipakaiWP, total, nil
}

// findByIdempotencyKey returns the stored payment and its request hash.
func findByIdempotencyKey(ctx context.Context, q querier, key string) (Pembayaran, string, bool, error) {
	var (
		p    Pembayaran
		hash string
	)
	err := q.QueryRow(ctx, `
		SELECT ntpd, kode_bayar, npwpd, kode_insentif, pokok, potongan, denda, total_bayar, dibayar_pada, request_hash
		FROM pembayaran WHERE idempotency_key = $1`, key,
	).Scan(&p.NTPD, &p.Rincian.KodeBayar, &p.Rincian.NPWPD, &p.Rincian.KodeInsentif, &p.Rincian.Pokok,
		&p.Rincian.Potongan, &p.Rincian.Denda, &p.Rincian.TotalBayar, &p.DibayarPada, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return Pembayaran{}, "", false, nil
	}
	if err != nil {
		return Pembayaran{}, "", false, fmt.Errorf("find pembayaran by idempotency key: %w", err)
	}
	return p, hash, true, nil
}

func nextNTPD(ctx context.Context, q querier, dibayarPada time.Time) (string, error) {
	var seq int64
	if err := q.QueryRow(ctx, `SELECT nextval('ntpd_seq')`).Scan(&seq); err != nil {
		return "", fmt.Errorf("next ntpd: %w", err)
	}
	return fmt.Sprintf("NTPD%s%07d", dibayarPada.Format("060102"), seq), nil
}

func insertPembayaran(ctx context.Context, q querier, p Pembayaran, key, hash string) error {
	r := p.Rincian
	_, err := q.Exec(ctx, `
		INSERT INTO pembayaran (ntpd, kode_bayar, npwpd, kode_insentif, pokok, potongan, denda, total_bayar,
		                        dibayar_pada, idempotency_key, request_hash, kanal)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'WEB')`,
		p.NTPD, r.KodeBayar, r.NPWPD, r.KodeInsentif, r.Pokok, r.Potongan, r.Denda, r.TotalBayar,
		p.DibayarPada, key, hash)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == "pembayaran_idempotency_key_key" {
		return ErrIdempotencyDipakai
	}
	if err != nil {
		return fmt.Errorf("insert pembayaran %s: %w", r.KodeBayar, err)
	}
	return nil
}

func tandaiLunas(ctx context.Context, q querier, kodeBayar string) error {
	if _, err := q.Exec(ctx, `UPDATE tagihan SET status = 'LUNAS' WHERE kode_bayar = $1`, kodeBayar); err != nil {
		return fmt.Errorf("update status tagihan %s: %w", kodeBayar, err)
	}
	return nil
}
