.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara707-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara707 demo

grafico:
	./bin/ara707 grafico assets/grafico.svg

serve:
	./bin/ara707 serve

assets:
	python3 tools/make_assets.py

	check: test
	./bin/ara707 grafico /tmp/ara707-grafico-check.svg
	diff assets/grafico.svg /tmp/ara707-grafico-check.svg
	./bin/ara707 demo > /dev/null

clean:
	rm -f bin/.ara707-bin
