FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY backend ./backend
COPY frontend ./frontend
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -mod=mod -o /finly ./backend/cmd/finly
RUN mkdir /data

FROM alpine:3.21
WORKDIR /app
COPY --from=build /finly /app/finly
COPY --from=build --chown=1000:1000 /data /data
COPY --from=build /app/frontend/templates /app/frontend/templates
COPY --from=build /app/frontend/static /app/frontend/static
ENV DATABASE_PATH=/data/finly.db
USER 1000:1000
EXPOSE 8080
CMD ["/app/finly"]
