.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1348-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1348 demo
grafico:
	./bin/ara1348 grafico assets/grafico.svg
serve:
	./bin/ara1348 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1348 grafico /tmp/ara1348-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1348-grafico-check.svg
	./bin/ara1348 demo > /dev/null
	./bin/ara1348 explore exemplo/elenco.json > /dev/null
clean:
	rm -f bin/.ara1348-bin
