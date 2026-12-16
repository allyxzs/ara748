.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara748-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara748 demo

grafico:
	./bin/ara748 grafico assets/grafico.svg

serve:
	./bin/ara748 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara748 grafico /tmp/ara748-grafico-check.svg
	diff assets/grafico.svg /tmp/ara748-grafico-check.svg
	./bin/ara748 demo > /dev/null
	./bin/ara748 simular exemplo/pipeline.json > /dev/null

clean:
	rm -f bin/.ara748-bin
