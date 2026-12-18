# Builds the same single binary as "make build" and puts it into an empty image.
FROM node:26-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web ./
COPY internal/kana/kana.json /src/internal/kana/kana.json
RUN npm run build

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X main.version=$(git describe --tags --always 2>/dev/null || echo docker)" -o /kana ./cmd/kana \
    && install -d -m 700 /data

FROM scratch
COPY --from=build /kana /kana
# A new volume takes over the owner and mode of this folder.
COPY --from=build --chown=65532:65532 /data /data
USER 65532:65532
ENV KANA_HOST=0.0.0.0 KANA_DATA_DIR=/data
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/kana"]
