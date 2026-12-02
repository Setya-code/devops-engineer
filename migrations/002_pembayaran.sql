-- 002_pembayaran.sql — payments. One row per successful payment; the row also
-- stores the idempotency key so a retried request can be answered from it.

CREATE SEQUENCE ntpd_seq;

CREATE TABLE pembayaran (
    ntpd             TEXT PRIMARY KEY,
    kode_bayar       TEXT        NOT NULL UNIQUE REFERENCES tagihan (kode_bayar),
    npwpd            TEXT        NOT NULL,
    kode_insentif    TEXT        NULL REFERENCES program_insentif (kode),
    pokok            BIGINT      NOT NULL,
    potongan         BIGINT      NOT NULL,
    denda            BIGINT      NOT NULL,
    total_bayar      BIGINT      NOT NULL,
    dibayar_pada     TIMESTAMPTZ NOT NULL,
    idempotency_key  TEXT        NOT NULL UNIQUE,
    request_hash     TEXT        NOT NULL
);

-- Safety net for "one use per WP per program"; the service checks it first.
CREATE UNIQUE INDEX pembayaran_insentif_per_wp_idx
    ON pembayaran (kode_insentif, npwpd) WHERE kode_insentif IS NOT NULL;
