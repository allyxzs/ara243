.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara243-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara243 demo
grafico:
	./bin/ara243 grafico assets/grafico.svg
serve:
	./bin/ara243 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara243 grafico /tmp/grafico-243.svg
	diff assets/grafico.svg /tmp/grafico-243.svg
	./bin/ara243 demo > /dev/null
	./bin/ara243 analisar exemplo/chats-exemplo.json > /dev/null
clean:
	rm -f bin/.ara243-bin
