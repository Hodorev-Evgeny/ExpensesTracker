# syntax=docker/dockerfile:1

FROM golang:1.26.2-bookworm AS builder

WORKDIR /app

ENV GOPRIVATE=github.com/diekinari/budget

RUN apt-get update && \
    apt-get install -y --no-install-recommends git openssh-client && \
    rm -rf /var/lib/apt/lists/*

RUN mkdir -p -m 0700 /root/.ssh && \
    ssh-keyscan github.com >> /root/.ssh/known_hosts

RUN git config --global \
    url."git@github.com:".insteadOf "https://github.com/"

COPY go.mod go.sum ./

RUN --mount=type=ssh,required=true go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /app/cmd/trackerapp/exe /app/cmd/trackerapp

FROM alpine:3.23 AS runner
WORKDIR app/
COPY --from=builder /app/cmd/trackerapp/exe /app
COPY --from=builder /app/public /app/public
ENV PROJECT_ROOT=/app
ENV LOGGER_FOLDER=/app
ENV POSTGRES_HOST=data-base

CMD ["/app/exe"]
