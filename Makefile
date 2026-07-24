BINARY  = bootstrap
GOOS    = linux
GOARCH  = arm64
ZIP     = function.zip

.PHONY: build zip deploy clean test

build:
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -tags lambda.norpc -o $(BINARY) ./cmd/lambda

zip: build
	zip $(ZIP) $(BINARY)

test:
	go test ./...

clean:
	rm -f $(BINARY) $(ZIP)

deploy: zip
	aws lambda update-function-code \
		--function-name crypto-api \
		--zip-file fileb://$(ZIP) \
		--architectures arm64
