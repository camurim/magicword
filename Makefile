GO := $(shell command -v go 2>/dev/null || echo /usr/local/go/bin/go)
MINGW_CC := x86_64-w64-mingw32-gcc
MINGW_WINDRES := x86_64-w64-mingw32-windres
DIST_DIR := dist
APP_NAME := magicword

.PHONY: help run vet build build-linux build-windows build-all slice clean

help: ## Mostra os comandos disponíveis
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  make %-15s %s\n", $$1, $$2}'

run: ## Executa a aplicação diretamente (go run .)
	$(GO) run .

vet: ## Executa análise estática (go vet)
	$(GO) vet .

build: build-linux ## Alias para build-linux

build-linux: ## Compila binário único para Linux (dist/magicword-linux-amd64)
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=1 $(GO) build -ldflags="-s -w" -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 .
	@ls -lh $(DIST_DIR)/$(APP_NAME)-linux-amd64

build-windows: ## Cross-compila .exe único para Windows sem console e com ícone embutido (requer MinGW-w64)
	@command -v $(MINGW_CC) >/dev/null 2>&1 || { \
		echo "Erro: $(MINGW_CC) não encontrado."; \
		echo "Instale com: sudo apt install gcc-mingw-w64-x86-64"; \
		exit 1; \
	}
	@mkdir -p $(DIST_DIR)
	@if command -v $(MINGW_WINDRES) >/dev/null 2>&1 && [ -f assets/icon.ico ]; then \
		$(MINGW_WINDRES) scripts/windows_icon.rc -O coff -o rsrc_windows_amd64.syso; \
	fi
	GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=$(MINGW_CC) $(GO) build -ldflags="-s -w -H=windowsgui" -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe .
	@rm -f rsrc_windows_amd64.syso
	@ls -lh $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe

build-all: build-linux build-windows ## Compila binários para Linux e Windows

slice: ## Recorta spritesheet.jpg e mantém os 3 frames superiores (frame_01..03.png)
	$(GO) run scripts/slice_spritesheet.go
	@rm -f assets/frame_04.png assets/frame_05.png
	@ls -lh assets/frame_*.png

clean: ## Remove a pasta dist/
	rm -rf $(DIST_DIR)
