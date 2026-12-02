# Image API e-Bayar. Dipakai di server produksi sejak rilis 1.0.
FROM golang:1.23

WORKDIR /app
COPY . .
RUN go build -o /app/bin/api ./cmd/api

ENV PORT=8080
ENV DATABASE_URL=postgres://ebayar:ebayar-dev@db:5432/ebayar?sslmode=disable
RUN mkdir -p /var/log/ebayar
EXPOSE 8080

# Simpan log juga ke file supaya bisa dibuka saat troubleshooting.
CMD /app/bin/api 2>&1 | tee -a /var/log/ebayar/api.log
