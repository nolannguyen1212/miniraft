FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /miniraft ./cmd/miniraft

FROM alpine:3

COPY --from=build /miniraft /miniraft

ENTRYPOINT ["/miniraft"]
