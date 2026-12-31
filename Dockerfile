# CSS and JavaScript
FROM node:22-alpine AS assets
WORKDIR /src
COPY package.json ./
RUN npm install --no-audit --no-fund
COPY tailwind.config.js ./
COPY app ./app
RUN npx tailwindcss -i app/assets/app.css -o public/assets/styles.css \
 && npx esbuild app/assets/index.js --bundle --outdir=public/assets

# Go binaries
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /src/public/assets/styles.css /src/public/assets/index.js public/assets/
# Keep this version in step with github.com/a-h/templ in go.mod
RUN go run github.com/a-h/templ/cmd/templ@v0.2.731 generate \
 && CGO_ENABLED=0 go build -o /out/bingoscape ./cmd/app \
 && CGO_ENABLED=0 go build -o /out/mgmt ./cmd/management

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D bingoscape \
 && mkdir /data && chown bingoscape /data
COPY --from=build /out/ /usr/local/bin/
USER bingoscape
EXPOSE 8080
CMD ["bingoscape"]
