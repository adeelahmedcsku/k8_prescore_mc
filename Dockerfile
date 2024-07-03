FROM golang:1.22.2 
#RUN apt-get update -y -q && apt-get upgrade -y -q 

WORKDIR /custom-prescore-plugin
# Copy the Go module files
COPY go.mod .
COPY go.sum .
COPY . .
#RUN  ./download-deps.sh v1.21.1
RUN go mod download
RUN go mod tidy
RUN ls /custom-prescore-plugin
RUN go build  -o bin/custom-prescore-plugin main.go

#RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags '-X k8s.io/component-base/version.gitVersion=$(VERSION) -w' -o bin/custom-prescore-plugin cmd/scheduler/main.go
#RUN CGO_ENABLED=0 GOOS=linux go build -a -tags netgo -ldflags '-w' ./cmd/scheduler/main.go
RUN ls /
RUN cp bin/custom-prescore-plugin /usr/local/bin

ENV PORT 80
EXPOSE 80
RUN chmod +x /usr/local/bin/custom-prescore-plugin
ENTRYPOINT ["/usr/local/bin/custom-prescore-plugin"]