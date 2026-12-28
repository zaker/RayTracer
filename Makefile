SCENE ?= scene.json

.PHONY: run test
run:
	go run . -f "data/$(SCENE)"

test:
	go test ./...
