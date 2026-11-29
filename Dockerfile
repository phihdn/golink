# The build stage runs on the build machine and cross-compiles for the target,
# so building an amd64 image for a VM on an Apple Silicon Mac needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /out/golink ./cmd/api

FROM alpine:3.22
COPY --from=build /out/golink /usr/local/bin/golink
EXPOSE 8080
ENTRYPOINT ["golink"]
