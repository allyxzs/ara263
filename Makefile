.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara263-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara263 demo

grafico:
	./bin/ara263 grafico assets/grafico.svg

serve:
	./bin/ara263 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara263 grafico /tmp/grafico-263.svg
	diff assets/grafico.svg /tmp/grafico-263.svg
	./bin/ara263 demo > /dev/null
	./bin/ara263 organizar exemplo/coletivo-exemplo.json > /dev/null

clean:
	rm -f bin/.ara263-bin
