# ---- build ----
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /mihenk .

# ---- run (distroless, ~2MB base; index.html is embedded in the binary) ----
FROM gcr.io/distroless/static-debian12
COPY --from=build /mihenk /mihenk
EXPOSE 8080
# The app honors $PORT (Cloud Run / Render / Railway set it); defaults to 8080.
ENTRYPOINT ["/mihenk"]
