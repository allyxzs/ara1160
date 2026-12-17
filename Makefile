.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1160-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1160 demo
grafico:
	./bin/ara1160 grafico assets/grafico.svg
serve:
	./bin/ara1160 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1160 grafico /tmp/ara1160-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1160-grafico-check.svg
	./bin/ara1160 demo > /dev/null
	./bin/ara1160 routine exemplo/rotina.json > /dev/null
clean:
	rm -f bin/.ara1160-bin
