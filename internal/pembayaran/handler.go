package pembayaran

import (
	"net/http"
	"time"

	"ebayar/internal/platform/clock"
	"ebayar/internal/platform/httpx"
)

// Handler serves POST /insentif/validasi and POST /tagihan/{kode_bayar}/bayar.
type Handler struct {
	svc *Service
}

// NewHandler creates a Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register adds the handler's routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /insentif/validasi", h.validasi)
	mux.HandleFunc("POST /tagihan/{kode_bayar}/bayar", h.bayar)
}

type validasiRequest struct {
	KodeBayar    string `json:"kode_bayar"`
	KodeInsentif string `json:"kode_insentif"`
}

type validasiResponse struct {
	KodeBayar    string  `json:"kode_bayar"`
	KodeInsentif *string `json:"kode_insentif"`
	Pokok        int64   `json:"pokok"`
	Potongan     int64   `json:"potongan"`
	Denda        int64   `json:"denda"`
	TotalBayar   int64   `json:"total_bayar"`
}

func (h *Handler) validasi(w http.ResponseWriter, r *http.Request) {
	var req validasiRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	rincian, err := h.svc.Validasi(r.Context(), req.KodeBayar, req.KodeInsentif)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toValidasiResponse(rincian))
}

type bayarRequest struct {
	KodeInsentif *string `json:"kode_insentif"`
	JumlahBayar  *int64  `json:"jumlah_bayar"`
}

type bayarResponse struct {
	NTPD string `json:"ntpd"`
	validasiResponse
	DibayarPada string `json:"dibayar_pada"`
}

func (h *Handler) bayar(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if !ValidIdempotencyKey(key) {
		httpx.WriteError(w, ErrIdempotencyWajib)
		return
	}
	var req bayarRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if req.JumlahBayar == nil {
		httpx.WriteError(w, ErrValidasi)
		return
	}
	p, err := h.svc.Bayar(r.Context(), BayarInput{
		KodeBayar:      r.PathValue("kode_bayar"),
		KodeInsentif:   req.KodeInsentif,
		JumlahBayar:    *req.JumlahBayar,
		IdempotencyKey: key,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, bayarResponse{
		NTPD:             p.NTPD,
		validasiResponse: toValidasiResponse(p.Rincian),
		DibayarPada:      p.DibayarPada.In(clock.WIB).Format(time.RFC3339),
	})
}

func toValidasiResponse(r Rincian) validasiResponse {
	return validasiResponse{
		KodeBayar:    r.KodeBayar,
		KodeInsentif: r.KodeInsentif,
		Pokok:        r.Pokok,
		Potongan:     r.Potongan,
		Denda:        r.Denda,
		TotalBayar:   r.TotalBayar,
	}
}
