FROM golang:1.27-bookworm AS build
ENV CGO_ENABLED=0
WORKDIR /src
COPY . .
RUN go build -trimpath -ldflags='-s -w' -o /out/api ./cmd/pdapi
RUN (cd shared && go build -trimpath -ldflags='-s -w' -o /out/healthcheck ./cmd/healthcheck)

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/ /app/
ENV HEALTHCHECK_ADDR=127.0.0.1:8095
EXPOSE 8095
ENTRYPOINT ["/app/api"]
HEALTHCHECK --interval=20s --timeout=5s --start-period=60s --retries=3 CMD ["/app/healthcheck"]
