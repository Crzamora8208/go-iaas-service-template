FROM golang:1.25 AS builder
LABEL authors="eric@dynamicops.co"

ARG GITHUB_TOKEN
RUN git config --global url."https://${GITHUB_TOKEN}@github.com/".insteadOf "https://github.com/"

# Set destination for COPY
WORKDIR /app

# Before any go mod download or go build commands
ENV GOPRIVATE=github.com/dynamicops-ltd/*

# Download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code. Note the slash at the end, as explained in
# https://docs.docker.com/engine/reference/builder/#copy
COPY . ./

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o lms-messaging ./cmd/messaging

FROM alpine

WORKDIR /app

# Create a non-root user to run the application
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /app/lms-messaging /app/lms-messaging
COPY docs/ /app/docs/

RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 50263

CMD ["/app/lms-messaging"]
