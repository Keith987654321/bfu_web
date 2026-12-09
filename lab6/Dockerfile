FROM golang:1.26.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/ ./cmd/...

FROM scratch
COPY --from=build /out/server /server
COPY --from=build /out/userctl /userctl
USER 65532:65532
EXPOSE 8080
CMD ["/server"]
