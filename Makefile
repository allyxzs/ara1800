.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1800-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1800 demo
grafico:
	./bin/ara1800 grafico assets/grafico.svg
serve:
	./bin/ara1800 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1800 grafico /tmp/ara1800-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1800-grafico-check.svg
	./bin/ara1800 demo > /dev/null
	./bin/ara1800 plan exemplo/rotas.json > /dev/null
clean:
	rm -f bin/.ara1800-bin
