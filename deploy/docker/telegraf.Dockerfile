# syntax=docker/dockerfile:1
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY tracker/ tracker/
COPY telegraf/go.mod telegraf/go.sum telegraf/
RUN cd telegraf && go mod download
COPY telegraf/ telegraf/
ARG VERSION=dev
RUN cd telegraf && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /sfs-telegraf-tracker ./cmd/sfs-telegraf-tracker

FROM telegraf:1.37.3
COPY --from=build /sfs-telegraf-tracker /usr/local/bin/sfs-telegraf-tracker
