# Имя проекта
BINARY_NAME=socks2http
VERSION?=1.0.0
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Директории
BUILD_DIR=build
DIST_DIR=dist

# Go параметры
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt

# Флаги сборки
LDFLAGS=-ldflags "-s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

# Платформы для кросс-компиляции
PLATFORMS=linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: all build clean test run install help fmt vet tidy cross-compile

# По умолчанию - сборка
all: build

# Сборка проекта
build:
	@echo "Сборка $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "✓ Сборка завершена: $(BUILD_DIR)/$(BINARY_NAME)"

# Быстрая сборка без оптимизаций (для разработки)
build-dev:
	@echo "Быстрая сборка для разработки..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "✓ Сборка завершена: $(BUILD_DIR)/$(BINARY_NAME)"

# Сборка с отладочной информацией
build-debug:
	@echo "Сборка с отладочной информацией..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -gcflags="all=-N -l" -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "✓ Сборка завершена: $(BUILD_DIR)/$(BINARY_NAME)"

# Очистка собранных файлов
clean:
	@echo "Очистка..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -rf $(DIST_DIR)
	@rm -f $(BINARY_NAME)
	@echo "✓ Очистка завершена"

# Запуск тестов
test:
	@echo "Запуск тестов..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo "✓ Тесты завершены"

# Покрытие тестами
coverage: test
	@echo "Открытие отчета о покрытии..."
	$(GOCMD) tool cover -html=coverage.out

# Запуск с примером параметров (требуется настроить под ваши нужды)
run:
	@echo "Запуск $(BINARY_NAME)..."
	@$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "Примечание: укажите --proxy-url для запуска"
	@echo "Пример: make run ARGS='-u socks5://proxy.example.com:1080'"

# Запуск с пользовательскими аргументами
run-with-args:
	@$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@$(BUILD_DIR)/$(BINARY_NAME) $(ARGS)

# Установка в систему
install: build
	@echo "Установка $(BINARY_NAME) в /usr/local/bin/..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "✓ Установка завершена"

# Удаление из системы
uninstall:
	@echo "Удаление $(BINARY_NAME) из /usr/local/bin/..."
	@sudo rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "✓ Удаление завершено"

# Форматирование кода
fmt:
	@echo "Форматирование кода..."
	$(GOFMT) ./...
	@echo "✓ Форматирование завершено"

# Проверка кода
vet:
	@echo "Проверка кода..."
	$(GOCMD) vet ./...
	@echo "✓ Проверка завершена"

# Обновление зависимостей
tidy:
	@echo "Обновление go.mod и go.sum..."
	$(GOMOD) tidy
	@echo "✓ Обновление завершено"

# Загрузка зависимостей
deps:
	@echo "Загрузка зависимостей..."
	$(GOMOD) download
	@echo "✓ Зависимости загружены"

# Кросс-компиляция для разных платформ
cross-compile:
	@echo "Кросс-компиляция для разных платформ..."
	@mkdir -p $(DIST_DIR)
	@for platform in $(PLATFORMS); do \
		GOOS=$${platform%/*} GOARCH=$${platform#*/} \
		$(GOBUILD) $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-$${platform%/*}-$${platform#*/} main.go; \
		echo "✓ Собрано для $$platform"; \
	done
	@echo "✓ Кросс-компиляция завершена"

# Создание релиза
release: clean cross-compile
	@echo "Создание релиза версии $(VERSION)..."
	@cd $(DIST_DIR) && \
	for binary in *; do \
		tar -czf $$binary-$(VERSION).tar.gz $$binary && \
		echo "✓ Создан архив: $$binary-$(VERSION).tar.gz"; \
	done
	@echo "✓ Релиз готов в $(DIST_DIR)/"

# Проверка качества кода
lint:
	@echo "Запуск линтера..."
	@which golangci-lint > /dev/null || (echo "golangci-lint не установлен. Установите: https://golangci-lint.run/usage/install/" && exit 1)
	@golangci-lint run
	@echo "✓ Проверка линтером завершена"

# Полная проверка (форматирование, vet, тесты)
check: fmt vet test
	@echo "✓ Все проверки пройдены"

# Справка
help:
	@echo "Доступные команды:"
	@echo "  make build          - Сборка проекта (оптимизированная)"
	@echo "  make build-dev      - Быстрая сборка для разработки"
	@echo "  make build-debug    - Сборка с отладочной информацией"
	@echo "  make clean          - Очистка собранных файлов"
	@echo "  make test           - Запуск тестов"
	@echo "  make coverage       - Отчет о покрытии тестами"
	@echo "  make run            - Пример запуска (требует ARGS)"
	@echo "  make run-with-args  - Запуск с аргументами (ARGS='...')"
	@echo "  make install        - Установка в /usr/local/bin"
	@echo "  make uninstall      - Удаление из /usr/local/bin"
	@echo "  make fmt            - Форматирование кода"
	@echo "  make vet            - Проверка кода"
	@echo "  make lint           - Запуск линтера (требует golangci-lint)"
	@echo "  make tidy           - Обновление зависимостей"
	@echo "  make deps           - Загрузка зависимостей"
	@echo "  make check          - Полная проверка (fmt + vet + test)"
	@echo "  make cross-compile  - Сборка для всех платформ"
	@echo "  make release        - Создание релиза"
	@echo "  make help           - Показать эту справку"
	@echo ""
	@echo "Примеры:"
	@echo "  make build"
	@echo "  make run-with-args ARGS='-u socks5://proxy.com:1080'"
	@echo "  make cross-compile"
	@echo "  make release VERSION=1.0.0"
