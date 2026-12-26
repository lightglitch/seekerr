FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25 AS build

ARG TARGETOS TARGETARCH TARGETVARIANT
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -trimpath -ldflags "-s -w -X github.com/lightglitch/seekerr/v2/internal/cli.version=$VERSION" -o /seekerr .

FROM alpine:3.25.1

# tzdata makes the TZ variable work for the schedule.
RUN apk add --no-cache ca-certificates tzdata
ENV SEEKERR_CONFIG_PATH=/config/ \
    SEEKERR_LOGGER_FILE=/config/log/seekerr.%Y%m%d.log
COPY --from=build /seekerr /usr/bin/seekerr
COPY LICENSE /usr/share/licenses/seekerr/LICENSE
COPY guessit/LICENSE guessit/COPYING guessit/README.md /usr/share/licenses/seekerr/guessit/
COPY config/seekerr.sample.yaml /config/seekerr.sample.yaml
VOLUME /config
ENTRYPOINT ["seekerr"]
CMD ["cron"]
