.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara168-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara168 demo

grafico:
	./bin/ara168 grafico assets/grafico.svg

serve:
	./bin/ara168 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara168 grafico /tmp/ara168-grafico-check.svg
	diff assets/grafico.svg /tmp/ara168-grafico-check.svg
	./bin/ara168 demo > /dev/null
	./bin/ara168 analisar exemplo/problema.json > /dev/null

clean:
	rm -f bin/.ara168-bin
