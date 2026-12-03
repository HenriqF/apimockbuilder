
# COMPILAR
FROM golang:1.26-alpine AS comp

WORKDIR /apimockbuilder
COPY go.mod ./
COPY go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o mocker .


# EXECUTAR
FROM alpine:latest

WORKDIR /apimockbuilder
COPY --from=comp /apimockbuilder/mocker .
COPY .versao .

EXPOSE 6767

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD wget -q -O /dev/null http://127.0.0.1:6767/health || exit 1

CMD ["./mocker"]


# COMPILAR O PROGRAMA EM UM AMBIENTE SEPARADO AJUDA A MANTER
# SÓ O ESSENCIAL NA IMAGEM FINAL... (no caso, executavel mocker)
#
### SE ISSO NÃO FOR UM PROBLEMA GRANDE:
#
#


# FROM golang:1.26-alpine

# WORKDIR /apimockbuilder

# COPY . .
# RUN go build -o mocker .

# CMD ["./mocker"]