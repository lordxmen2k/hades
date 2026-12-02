# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/hades ./cmd/hades \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/hades-scan ./cmd/hades-scan \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/hades-id ./cmd/hades-id

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /usr/local/bin/
USER nonroot:nonroot
EXPOSE 8443 9090
ENTRYPOINT ["/usr/local/bin/hades"]
