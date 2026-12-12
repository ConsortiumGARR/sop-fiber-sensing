# syntax=docker/dockerfile:1
FROM golang:1.26-bookworm AS build
WORKDIR /src/simulator
COPY simulator/go.mod simulator/go.sum ./
RUN go mod download
COPY simulator/ ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /sfs-simulator ./cmd/sfs-simulator

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /sfs-simulator /usr/local/bin/sfs-simulator
EXPOSE 57400
ENTRYPOINT ["/usr/local/bin/sfs-simulator"]
CMD ["serve", "-scenario", "/etc/sfs/scenario.yaml", "-listen", ":57400"]
