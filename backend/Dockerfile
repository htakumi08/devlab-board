FROM golang:1.27.5-alpine AS build
WORKDIR /app
ENV GOTOOLCHAIN=local CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -mod=readonly -trimpath -o /usr/local/bin/devlab-board-api .

FROM golang:1.27.5-alpine AS tools
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11 \
    && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2 \
    && go install github.com/fullstorydev/grpcurl/cmd/grpcurl@v1.9.3

# Compose keeps Go, protobuf and grpcurl available for the labs.
FROM build AS development
ENV SERVER_HOST=0.0.0.0
RUN apk add --no-cache protobuf
COPY --from=tools /go/bin/ /go/bin/
EXPOSE 8080 50051
CMD ["/usr/local/bin/devlab-board-api", "board:serve"]

# No source code, build tools or module cache in the release image.
FROM scratch AS runtime
ENV APP_ENV=production SERVER_HOST=0.0.0.0
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /usr/local/bin/devlab-board-api /devlab-board-api
USER 65532:65532
EXPOSE 8080 50051
ENTRYPOINT ["/devlab-board-api"]
CMD ["board:serve"]
