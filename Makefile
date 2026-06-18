BINARY_NAME ?= todo-app
DIST_DIR ?= dist
STATIC_DIR ?= internal/web/static
UI_DIR ?= ui
WINDOWS_GOARCH ?= amd64
WINDOWS_PACKAGE_NAME ?= $(BINARY_NAME)-windows-$(WINDOWS_GOARCH)
WINDOWS_BINARY_NAME ?= $(WINDOWS_PACKAGE_NAME).exe
WINDOWS_PACKAGE_DIR ?= $(DIST_DIR)/$(WINDOWS_PACKAGE_NAME)
WINDOWS_ZIP ?= $(DIST_DIR)/$(WINDOWS_PACKAGE_NAME).zip

.PHONY: dev-api dev-ui install-ui build-ui copy-ui build-api build-standalone build-windows package-windows test clean

dev-api:
	TODO_ENABLE_CORS=1 go run ./cmd/server

dev-ui:
	cd $(UI_DIR) && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run dev

install-ui:
	cd $(UI_DIR) && npm install

build-ui:
	cd $(UI_DIR) && npm run build

copy-ui:
	mkdir -p $(STATIC_DIR)
	find $(STATIC_DIR) -mindepth 1 ! -name placeholder.txt -exec rm -rf {} +
	cp -R $(UI_DIR)/out/. $(STATIC_DIR)/

build-api:
	mkdir -p $(DIST_DIR)
	go build -o $(DIST_DIR)/$(BINARY_NAME) ./cmd/server

build-standalone: build-ui copy-ui build-api

build-windows: build-ui copy-ui
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=$(WINDOWS_GOARCH) go build -o $(DIST_DIR)/$(WINDOWS_BINARY_NAME) ./cmd/server

package-windows: build-windows
	rm -rf $(WINDOWS_PACKAGE_DIR) $(WINDOWS_ZIP)
	mkdir -p $(WINDOWS_PACKAGE_DIR)/data
	cp $(DIST_DIR)/$(WINDOWS_BINARY_NAME) $(WINDOWS_PACKAGE_DIR)/
	printf '%s\r\n' '@echo off' 'cd /d "%~dp0"' '$(WINDOWS_BINARY_NAME) -addr :8080 -db "%~dp0data\todos.db"' 'pause' > $(WINDOWS_PACKAGE_DIR)/start.bat
	printf '%s\r\n' 'Todo App Windows' '' '1. Extraia esta pasta.' '2. Execute start.bat.' '3. Abra http://localhost:8080 no navegador.' '' 'O banco SQLite fica em data\todos.db.' 'Se o Windows Firewall perguntar, permita acesso local.' > $(WINDOWS_PACKAGE_DIR)/README.txt
	go run ./cmd/zipdir $(WINDOWS_PACKAGE_DIR) $(WINDOWS_ZIP)

test:
	go test ./...
	cd $(UI_DIR) && npm run lint

clean:
	rm -rf $(DIST_DIR) $(UI_DIR)/out $(UI_DIR)/.next
	find $(STATIC_DIR) -mindepth 1 ! -name placeholder.txt -exec rm -rf {} +