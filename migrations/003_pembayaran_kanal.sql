-- 003_pembayaran_kanal.sql — release 1.1: record the payment channel.
-- Existing rows were all made through the web checkout, hence the default.

ALTER TABLE pembayaran
    ADD COLUMN kanal TEXT NOT NULL DEFAULT 'WEB' CHECK (kanal IN ('WEB', 'BANK'));
