.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1900-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1900 demo
grafico:
	./bin/ara1900 grafico assets/grafico.svg
serve:
	./bin/ara1900 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1900 grafico /tmp/ara1900-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1900-grafico-check.svg
	./bin/ara1900 demo > /dev/null
	./bin/ara1900 match exemplo/feira.json > /dev/null
clean:
	rm -f bin/.ara1900-bin
