FROM golang:1.23.12 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN CGO_ENABLED=0 go build -mod=vendor -o /out/runwaylights ./cmd/server

FROM golang:1.23.12
ENV GOPROXY=off GOSUMDB=off
WORKDIR /app
COPY --from=build /out/runwaylights ./runwaylights
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
EXPOSE 8090
CMD ["./runwaylights", "-addr", "0.0.0.0:8090", "-dir", "/app/data"]
