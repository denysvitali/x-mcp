# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X github.com/denysvitali/x-mcp/cmd.version=${VERSION}" -o /x-mcp .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /x-mcp /x-mcp
ENTRYPOINT ["/x-mcp"]
