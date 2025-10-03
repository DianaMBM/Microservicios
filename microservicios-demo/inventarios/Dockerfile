# Etapa 1: Compilación
FROM golang:1.20 AS builder

WORKDIR /app
COPY . .

RUN go mod tidy

# ❗ Compilamos binario estático (sin glibc)
ENV CGO_ENABLED=0
RUN go build -o inventarios

# Etapa 2: Imagen final ultra ligera
FROM scratch

# ❗ Copiamos el binario con el nombre correcto
COPY --from=builder /app/inventarios /inventarios

EXPOSE 3003

ENTRYPOINT ["/inventarios"]
