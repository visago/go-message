BINARY := go-message

all:    lint build

build:
	go build -o ./${BINARY} ./${BINARY}.go 

lint:
	gofmt -w *.go

clean:
	rm -rf ./${BINARY}
