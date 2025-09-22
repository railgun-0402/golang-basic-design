.PHONY: build-ChatFn
build-ChatFn:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o bootstrap .
	mkdir -p $(ARTIFACTS_DIR)
	cp bootstrap $(ARTIFACTS_DIR)/bootstrap
	chmod +x $(ARTIFACTS_DIR)/bootstrap
