ARG image
FROM ${image} as builder
ENV GO_FLAGS="-mod=vendor"
WORKDIR /code
COPY go.mod go.mod
COPY go.sum go.sum
RUN go mod download
COPY . .
RUN make install

FROM registry.hub.docker.com/library/alpine:latest

WORKDIR /root/

COPY --from=builder /go/bin/ergo .

RUN apk add --no-cache bash
RUN apk add gcompat

#RUN adduser -D user

USER root 
RUN chmod +x .

#USER user

CMD ["/root/ergo"]
