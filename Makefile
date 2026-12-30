BIN    := pasteport
PREFIX ?= $(HOME)/.local
PKG    := ./cmd/pasteport
# Bundle dist/pasteport-android.apk into the desktop app so "Install the phone
# app" works offline. `make desktop BUNDLE_APK=0` to leave it out.
BUNDLE_APK ?= 1

.PHONY: build start stop status run web dash send pair devices revoke apk install-apk windows dist serve desktop desktop-run desktop-deps desktop-windows install uninstall test vet fmt tidy clean help

build: ## Build ./pasteport
	go build -o $(BIN) $(PKG)

start: build ## Run the server in the background (survives closing the terminal)
	./$(BIN) start

stop: build ## Stop the background server
	./$(BIN) stop

status: build ## Is the server running?
	./$(BIN) status

run web: build ## Build and start the phone pairing server (QR code)
	./$(BIN) web

dash: build ## Open the laptop dashboard in your browser (server must be running)
	./$(BIN) dash

send: build ## Offer files to a phone: make send F="a.pdf b.zip" [TO=name|id|all]
	@test -n "$(F)" || { echo 'usage: make send F="file1 file2" [TO=name|all]'; exit 2; }
	./$(BIN) send $(if $(TO),--to "$(TO)") $(F)

pair: build ## Show a new QR code to pair another phone
	./$(BIN) pair

devices: build ## List paired phones
	./$(BIN) devices

revoke: build ## Unpair a phone: make revoke D=iphone
	@test -n "$(D)" || { echo 'usage: make revoke D=<id|name>'; exit 2; }
	./$(BIN) revoke "$(D)"

APK := app/build/app/outputs/flutter-apk/app-release.apk

apk: ## Build the universal Android APK (64-bit ARM, 32-bit ARM, x86_64) into dist/
	cd app && flutter build apk --release
	mkdir -p dist
	cp $(APK) dist/pasteport-android.apk

install-apk: ## Install the APK on a USB-connected phone/emulator (USB debugging on)
	test -f dist/pasteport-android.apk || $(MAKE) apk
	adb install -r dist/pasteport-android.apk

windows: ## Cross-compile the laptop program for Windows into dist/
	mkdir -p dist
	GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o dist/pasteport-windows-amd64.exe $(PKG)
	GOOS=windows GOARCH=arm64 go build -ldflags "-s -w" -o dist/pasteport-windows-arm64.exe $(PKG)

dist: build windows ## Everything for release: Linux binary + Windows .exe files in dist/
	cp $(BIN) dist/pasteport-linux-amd64

# Desktop app (Electron). Chromium is bundled so mirroring and folder drag-and-drop
# need no external browser.
desktop-deps: ## Install the desktop app's npm dependencies
	cd desktop && npm install

desktop-run: build desktop-deps ## Run the desktop app (Linux) from this checkout
	cd desktop && npm start

desktop: build desktop-deps ## Package the Linux desktop app (AppImage + deb) into desktop/dist
	rm -rf desktop/bin && mkdir -p desktop/bin
	install -m755 $(BIN) desktop/bin/pasteport
	@if [ "$(BUNDLE_APK)" = "1" ] && [ -f dist/pasteport-android.apk ]; then cp dist/pasteport-android.apk desktop/bin/; fi
	cd desktop && npm run pack:linux

desktop-windows: build desktop-deps ## Package the Windows desktop app into desktop/dist (needs wine when run on Linux)
	rm -rf desktop/bin && mkdir -p desktop/bin
	GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o desktop/bin/pasteport.exe $(PKG)
	@if [ "$(BUNDLE_APK)" = "1" ] && [ -f dist/pasteport-android.apk ]; then cp dist/pasteport-android.apk desktop/bin/; fi
	cd desktop && npm run pack:win

serve: build ## Start the raw TCP latency echo server
	./$(BIN) serve

install: build ## Install to $(PREFIX)/bin (default ~/.local/bin)
	install -Dm755 $(BIN) $(PREFIX)/bin/$(BIN)
	@echo "installed $(PREFIX)/bin/$(BIN)"

uninstall: ## Remove the installed binary
	rm -f $(PREFIX)/bin/$(BIN)

vet: ## go vet
	go vet ./...

fmt: ## gofmt all code
	gofmt -w cmd

test: ## Run tests
	go test ./...

tidy: ## go mod tidy
	go mod tidy

clean: ## Remove the built binary and dist/
	rm -rf $(BIN) dist

help: ## Show this help
	@grep -E '^[a-z -]+:.*##' $(MAKEFILE_LIST) | sed -E 's/^([a-z -]+):.*## (.*)/  make \1\t\2/'
