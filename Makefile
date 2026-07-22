templ=$(HOME)/go/bin/templ

main: main.go wasm style/ templates/ public/
	go install
	$(templ) generate
	go run main.go builders.go build_projects.go
	cd build && python -m http.server 8765

build_dev: wasm main.go style/ templates/ public/ 
	$(templ) generate
	go run main.go builders.go build_projects.go --dev

wasm: wasm/
	GOOS=js GOARCH=wasm go build \
	-o public/games/flappy/main.wasm \
	./wasm/flappy  

	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" \
	public/games/flappy/


dev: main.go style/ templates/ public/
	go install
	python devserver.py --port 8765 --build-cmd "make build_dev -B"
