.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1332-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1332 demo
grafico:
	./bin/ara1332 grafico assets/grafico.svg
serve:
	./bin/ara1332 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1332 grafico /tmp/ara1332-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1332-grafico-check.svg
	./bin/ara1332 demo > /dev/null
	./bin/ara1332 catalog exemplo/registros.json > /dev/null
clean:
	rm -f bin/.ara1332-bin
