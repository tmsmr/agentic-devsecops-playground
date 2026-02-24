FROM golang:1.26-alpine AS builder

COPY . /src
WORKDIR /src

RUN CGO_ENABLED=0 go build -o the-answer-mcp-server

FROM scratch
COPY --from=builder /src/the-answer-mcp-server /the-answer-mcp-server

CMD ["/the-answer-mcp-server"]
