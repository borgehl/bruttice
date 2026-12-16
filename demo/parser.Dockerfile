FROM golang:1.25 AS build
WORKDIR /src
COPY packages/go-pkg ./
RUN go build -o /demo-parser ./examples/parser

FROM debian:stable-slim
COPY --from=build /demo-parser /demo-parser
CMD ["/demo-parser"]
