# syntax=docker/dockerfile:1

# Experimental two-stage build

FROM golang:latest AS builder

ENV CGO_ENABLED=0

WORKDIR /work
COPY source ./source

# Initialize framework module
WORKDIR /work/source/microservice-framework
RUN go mod init github.com/Dartmouth-OpenAV/microservice-framework && go mod tidy

# Initialize service module
WORKDIR /work
RUN go mod init github.com/Dartmouth-OpenAV/microservice-extron-sis \
    && go mod edit -replace github.com/Dartmouth-OpenAV/microservice-framework=./source/microservice-framework \
    && go mod tidy \
    && go build -o /out/microservice ./source


FROM gcr.io/distroless/static:nonroot

COPY --from=builder /out/microservice /microservice

EXPOSE 80
USER nonroot
ENTRYPOINT ["/microservice"]