# Imagen de una app del repo (spec image-contract; design D1 de
# image-contract-docker). La construye task contract, en local y en la CI:
#
#   docker build --build-arg MAIN_PKG=./apps/app-seed/cmd/server \
#                --build-arg VERSION=<commit> -t <nombre> .
#
# Las dos imágenes van por etiqueta y digest del índice multiplataforma. La de
# Go sigue a la directiva toolchain de go.mod (TestRepoDockerGoMatchesToolchain).
# Verificadas el 28-11-2026: golang en la API de Docker Hub y distroless en el
# registro de gcr.io (tags/list).

FROM golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee AS build

# Nunca descarga otro Go ni modifica go.mod; binario estático, sin C.
ENV GOTOOLCHAIN=local GOFLAGS=-mod=readonly CGO_ENABLED=0

WORKDIR /src
# Dependencias primero: la capa se reutiliza mientras go.mod y go.sum no cambien.
COPY go.mod go.sum ./
RUN go mod download && go mod verify
# El resto del código, filtrado por la lista blanca de .dockerignore.
COPY . .

ARG MAIN_PKG
ARG VERSION=dev
RUN test -n "${MAIN_PKG}" || { echo "falta --build-arg MAIN_PKG (programa a compilar)" >&2; exit 1; } \
 && go build -trimpath \
      -ldflags "-s -w -X github.com/polbarberoart/go-root/platform/applog.version=${VERSION}" \
      -o /out/app "${MAIN_PKG}"

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

COPY --from=build /out/app /app
# Usuario nonroot de distroless, explícito aunque la etiqueta ya lo fije.
USER 65532:65532
ENTRYPOINT ["/app"]
CMD ["serve"]
