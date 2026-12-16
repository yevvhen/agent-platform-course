# L3.2: build the MCP server as a static binary in a scratch image, run as a non-root numeric user.
# Builder image is pinned by digest (golang:1.27.5, resolved with `crane digest golang:1.27.5` on 2026-12-09; re-resolve before use).
# Build:  docker buildx build --platform linux/amd64 -t REGISTRY/course-tools-mcp:0.1.0 --push .   (see build-push.sh)
FROM golang:1.27.5@sha256:6db9523eb7ed8157357b9730693b4f860d7b087b22b3beda68c31f222a90f3c4 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/mcp-server .

FROM scratch
COPY --from=build /out/mcp-server /mcp-server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/mcp-server"]
