FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/gateway ./cmd/gateway && go build -o /out/outcomeloop ./cmd/outcomeloop
FROM alpine:3.20
COPY --from=build /out/ /usr/local/bin/
COPY datasets /datasets
EXPOSE 8080
CMD ["gateway"]
