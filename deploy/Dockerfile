FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/lineage-api ./cmd/lineage-api
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/lineage-api /lineage-api
COPY --from=build /src/configs /configs
EXPOSE 8213
ENTRYPOINT ["/lineage-api", "-config", "/configs/config.yaml"]
