FROM golang:1.24 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/email-service-controller-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/email-service-controller-controller ./cmd/controller

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/email-service-controller-api /email-service-controller-api
COPY --from=build /out/email-service-controller-controller /email-service-controller-controller
COPY --from=build /src/charts/postal-runtime /charts/postal-runtime
USER nonroot:nonroot
ENTRYPOINT ["/email-service-controller-api"]
