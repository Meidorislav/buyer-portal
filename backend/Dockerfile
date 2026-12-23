FROM golang:1.27.5-alpine AS build

WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/buyer-portal ./cmd/buyer-portal

FROM scratch

COPY --from=build /out/buyer-portal /buyer-portal
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/buyer-portal"]
