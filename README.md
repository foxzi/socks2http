# socks2http

[English](#english) | [Русский](#русский)

## English

A universal proxy server written in Go that accepts HTTP/HTTPS and SOCKS5 connections and forwards them through an external SOCKS or HTTP proxy.

### Description

SOCKS2HTTP proxy works as an intermediate proxy server that:
- Accepts incoming connections using various protocols (HTTP, HTTP CONNECT, SOCKS5)
- Forwards them through an external SOCKS4/SOCKS5 or HTTP proxy
- Supports authentication on upstream proxy (Basic Auth for HTTP, username/password for SOCKS5)

This is useful when you have a SOCKS proxy but the application only supports HTTP/HTTPS proxy, or vice versa. It also allows you to convert an HTTP proxy to SOCKS5.

### Features

- ✅ Support for HTTP requests (GET, POST, HEAD, PUT, DELETE, OPTIONS)
- ✅ Support for HTTP CONNECT method for HTTPS tunneling
- ✅ SOCKS5 protocol support on input
- ✅ Forwarding through SOCKS4/SOCKS5 proxy
- ✅ Forwarding through HTTP proxy (CONNECT method)
- ✅ Authentication on upstream proxy (username/password for SOCKS, Basic Auth for HTTP)
- ✅ Graceful shutdown on SIGINT/SIGTERM signals
- ✅ Connection and error logging

### Requirements

- Go 1.23.0 or higher

### Installation

#### Build using Makefile (recommended)

```bash
git clone <repository-url>
cd socks2http
make build
```

The binary will be created in the `build/socks2http` directory.

#### Build from source

```bash
go build -o socks2http main.go
```

#### Install to system

```bash
make install
# Will install to /usr/local/bin/socks2http
```

### Usage

#### Basic run (SOCKS5)

```bash
./socks2http --proxy-url socks5://upstream-server:1080
# or short version
./socks2http -u socks5://upstream-server:1080
```

#### Basic run (HTTP proxy)

```bash
./socks2http --proxy-url http://upstream-server:8080
# or short version
./socks2http -u http://upstream-server:8080
```

#### With authentication (SOCKS5)

```bash
./socks2http --proxy-url socks5://username:password@upstream-server:1080
# or short version
./socks2http -u socks5://username:password@upstream-server:1080
```

#### With authentication (HTTP proxy)

```bash
./socks2http --proxy-url http://username:password@upstream-server:8080
# or short version
./socks2http -u http://username:password@upstream-server:8080
```

#### Full example (long parameters)

```bash
./socks2http \
  --listen-host 127.0.0.1 \
  --listen-port 8888 \
  --proxy-url socks5://user:pass@proxy.example.com:1080 \
  --log-level DEBUG
```

#### Full example (short parameters)

```bash
./socks2http -h 127.0.0.1 -p 8888 -u http://user:pass@proxy.example.com:8080 -l DEBUG
```

### Command Line Parameters

| Long parameter | Short | Description | Default value |
|---|---|---|---|
| `--listen-host` | `-h` | Local address for incoming connections | `127.0.0.1` |
| `--listen-port` | `-p` | Local port for incoming connections | `8888` |
| `--proxy-url` | `-u` | Proxy URL in format `socks5://...` or `http://...` | *required* |
| `--log-level` | `-l` | Log level (DEBUG, INFO, WARNING, ERROR, CRITICAL) | `INFO` |

### proxy-url Format

#### SOCKS proxy
```
socks5://server:port                          # Without authentication (default port: 1080)
socks5://username:password@server:port        # With authentication
socks4://server:port                          # SOCKS4 (SOCKS5 will be used)
```

#### HTTP proxy
```
http://server:port                            # Without authentication (default port: 8080)
http://username:password@server:port          # With authentication (Basic Auth)
```

**Notes:**
- SOCKS4 is not supported by the `golang.org/x/net/proxy` library, so when `socks4://` is specified, SOCKS5 will be used with a warning.
- HTTP proxy uses the CONNECT method for tunneling all connections.

### Usage Examples

#### Browser configuration

After starting the proxy, configure your browser to use:
- **HTTP proxy:** `127.0.0.1:8888`
- **HTTPS proxy:** `127.0.0.1:8888`
- **SOCKS proxy:** `127.0.0.1:8888`

#### Using with curl

```bash
# HTTP request
curl -x http://127.0.0.1:8888 http://example.com

# HTTPS via CONNECT
curl -x http://127.0.0.1:8888 https://example.com

# Via SOCKS5
curl --socks5 127.0.0.1:8888 http://example.com
```

#### Using with applications

Specify in the application settings:
```
HTTP Proxy: 127.0.0.1:8888
HTTPS Proxy: 127.0.0.1:8888
```

### Workflow Diagram

```
┌─────────────┐         ┌──────────────┐         ┌──────────────┐         ┌─────────────┐
│   Client    │ ──────> │  socks2http  │ ──────> │ SOCKS/HTTP   │ ──────> │   Target    │
│             │  HTTP/  │    (this     │  SOCKS5 │   Proxy      │  HTTP/  │   server    │
│             │  SOCKS5 │   project)   │  or     │  (upstream)  │  HTTPS  │             │
│             │         │              │  HTTP   │              │         │             │
└─────────────┘         └──────────────┘         └──────────────┘         └─────────────┘
      :8888                  :8888              :1080 or :8080
```

1. Client connects to socks2http proxy (e.g., on port 8888)
2. socks2http detects the protocol (HTTP/CONNECT/SOCKS5)
3. Establishes a connection to the target server through upstream proxy (SOCKS5 or HTTP CONNECT)
4. Transparently forwards data between client and target server

### Logging

Example log output:

```
2025/04/01 10:30:45 Proxy started on 127.0.0.1:8888
2025/04/01 10:30:45 Using SOCKS5 proxy proxy.example.com:1080
2025/04/01 10:30:45 Using authentication for username: user
2025/04/01 10:30:50 New connection from 127.0.0.1:54321
2025/04/01 10:30:50 Connection to example.com:443
```

### Stopping the Server

Use `Ctrl+C` or send `SIGINT`/`SIGTERM` signal for graceful shutdown:

```bash
# From another terminal
pkill -SIGTERM socks2http
```

The proxy will close all active connections and exit.

### Development

#### Makefile Commands

```bash
make help              # Show all available commands
make build             # Optimized build
make build-dev         # Fast build for development
make build-debug       # Build with debug information
make clean             # Clean built files
make test              # Run tests
make fmt               # Format code
make vet               # Check code
make check             # Full check (fmt + vet + test)
make tidy              # Update dependencies
make install           # Install binary to /usr/local/bin
make run               # Build and run in dev mode
```

#### Running in Development Mode

```bash
make run
# or
go run main.go -h 127.0.0.1 -p 8888 -u socks5://localhost:1080 -l DEBUG
```

### Testing

Run tests:
```bash
make test
```

Format and check code:
```bash
make check
```

### Architecture

The proxy consists of:
1. **Protocol Detection Layer** — determines incoming protocol (HTTP/CONNECT/SOCKS5)
2. **SOCKS Server** — handles SOCKS5 protocol on listening port
3. **HTTP Server** — handles HTTP and CONNECT methods on listening port
4. **Upstream Proxy Layer** — establishes connections through external proxy
5. **Connection Relay** — transparently forwards data between connections

### Limitations

- SOCKS5 authentication methods: only username/password (no GSS-API, SCRAM-SHA-1)
- HTTP proxy: only Basic Auth (no Digest, Kerberos, NTLM)
- IPv6 support depends on upstream proxy configuration

### License

MIT

---

## Русский

Универсальный прокси-сервер на Go, который принимает HTTP/HTTPS и SOCKS5 соединения и перенаправляет их через внешний SOCKS или HTTP прокси.

### Описание

SOCKS2HTTP прокси работает как промежуточный прокси-сервер, который:
- Принимает входящие соединения по различным протоколам (HTTP, HTTP CONNECT, SOCKS5)
- Перенаправляет их через внешний SOCKS4/SOCKS5 или HTTP прокси
- Поддерживает авторизацию на upstream прокси (Basic Auth для HTTP, user/pass для SOCKS5)

Это полезно, когда у вас есть SOCKS-прокси, но приложение поддерживает только HTTP/HTTPS прокси, или наоборот. Также позволяет конвертировать HTTP прокси в SOCKS5.

### Возможности

- ✅ Поддержка HTTP запросов (GET, POST, HEAD, PUT, DELETE, OPTIONS)
- ✅ Поддержка HTTP CONNECT метода для HTTPS туннелирования
- ✅ Поддержка SOCKS5 протокола на входе
- ✅ Перенаправление через SOCKS4/SOCKS5 прокси
- ✅ Перенаправление через HTTP прокси (CONNECT метод)
- ✅ Авторизация на upstream прокси (username/password для SOCKS, Basic Auth для HTTP)
- ✅ Graceful shutdown по сигналам SIGINT/SIGTERM
- ✅ Логирование соединений и ошибок

### Требования

- Go 1.23.0 или выше

### Установка

#### Сборка с помощью Makefile (рекомендуется)

```bash
git clone <repository-url>
cd socks2http
make build
```

Бинарный файл будет создан в директории `build/socks2http`.

#### Сборка из исходников

```bash
go build -o socks2http main.go
```

#### Установка в систему

```bash
make install
# Установит в /usr/local/bin/socks2http
```

### Использование

#### Базовый запуск (SOCKS5)

```bash
./socks2http --proxy-url socks5://upstream-server:1080
# или короткая версия
./socks2http -u socks5://upstream-server:1080
```

#### Базовый запуск (HTTP прокси)

```bash
./socks2http --proxy-url http://upstream-server:8080
# или короткая версия
./socks2http -u http://upstream-server:8080
```

#### С авторизацией (SOCKS5)

```bash
./socks2http --proxy-url socks5://username:password@upstream-server:1080
# или короткая версия
./socks2http -u socks5://username:password@upstream-server:1080
```

#### С авторизацией (HTTP прокси)

```bash
./socks2http --proxy-url http://username:password@upstream-server:8080
# или короткая версия
./socks2http -u http://username:password@upstream-server:8080
```

#### Полный пример (длинные параметры)

```bash
./socks2http \
  --listen-host 127.0.0.1 \
  --listen-port 8888 \
  --proxy-url socks5://user:pass@proxy.example.com:1080 \
  --log-level DEBUG
```

#### Полный пример (короткие параметры)

```bash
./socks2http -h 127.0.0.1 -p 8888 -u http://user:pass@proxy.example.com:8080 -l DEBUG
```

### Параметры командной строки

| Длинный параметр | Короткий | Описание | Значение по умолчанию |
|---|---|---|---|
| `--listen-host` | `-h` | Локальный адрес для входящих соединений | `127.0.0.1` |
| `--listen-port` | `-p` | Локальный порт для входящих соединений | `8888` |
| `--proxy-url` | `-u` | URL прокси в формате `socks5://...` или `http://...` | *обязательный* |
| `--log-level` | `-l` | Уровень логирования (DEBUG, INFO, WARNING, ERROR, CRITICAL) | `INFO` |

### Формат proxy-url

#### SOCKS прокси
```
socks5://server:port                          # Без авторизации (порт по умолчанию: 1080)
socks5://username:password@server:port        # С авторизацией
socks4://server:port                          # SOCKS4 (будет использован SOCKS5)
```

#### HTTP прокси
```
http://server:port                            # Без авторизации (порт по умолчанию: 8080)
http://username:password@server:port          # С авторизацией (Basic Auth)
```

**Примечания:**
- SOCKS4 не поддерживается библиотекой `golang.org/x/net/proxy`, поэтому при указании `socks4://` будет использован SOCKS5 с предупреждением.
- HTTP прокси использует метод CONNECT для туннелирования всех соединений.

### Примеры использования

#### Настройка браузера

После запуска прокси настройте браузер на использование:
- **HTTP прокси:** `127.0.0.1:8888`
- **HTTPS прокси:** `127.0.0.1:8888`
- **SOCKS прокси:** `127.0.0.1:8888`

#### Использование с curl

```bash
# HTTP запрос
curl -x http://127.0.0.1:8888 http://example.com

# HTTPS через CONNECT
curl -x http://127.0.0.1:8888 https://example.com

# Через SOCKS5
curl --socks5 127.0.0.1:8888 http://example.com
```

#### Использование с приложениями

Укажите в настройках приложения:
```
HTTP Proxy: 127.0.0.1:8888
HTTPS Proxy: 127.0.0.1:8888
```

### Схема работы

```
┌─────────────┐         ┌──────────────┐         ┌──────────────┐         ┌─────────────┐
│   Клиент    │ ──────> │  socks2http  │ ──────> │ SOCKS/HTTP   │ ──────> │  Целевой    │
│             │  HTTP/  │    (этот     │  SOCKS5 │   Прокси     │  HTTP/  │   сервер    │
│             │  SOCKS5 │   проект)    │  или    │  (upstream)  │  HTTPS  │             │
│             │         │              │  HTTP   │              │         │             │
└─────────────┘         └──────────────┘         └──────────────┘         └─────────────┘
      :8888                  :8888              :1080 или :8080
```

1. Клиент подключается к socks2http прокси (например, на порту 8888)
2. socks2http определяет протокол (HTTP/CONNECT/SOCKS5)
3. Устанавливает соединение с целевым сервером через upstream прокси (SOCKS5 или HTTP CONNECT)
4. Прозрачно передает данные между клиентом и целевым сервером

### Логирование

Пример вывода логов:

```
2025/04/01 10:30:45 Прокси запущен на 127.0.0.1:8888
2025/04/01 10:30:45 Использует SOCKS5-прокси proxy.example.com:1080
2025/04/01 10:30:45 Использует авторизацию для имени пользователя: user
2025/04/01 10:30:50 Новое соединение от 127.0.0.1:54321
2025/04/01 10:30:50 Соединение к example.com:443
```

### Остановка сервера

Для корректной остановки используйте `Ctrl+C` или отправьте сигнал `SIGINT`/`SIGTERM`:

```bash
# Из другого терминала
pkill -SIGTERM socks2http
```

Прокси закроет все активные соединения и завершит работу.

### Разработка

#### Makefile команды

```bash
make help              # Показать все доступные команды
make build             # Оптимизированная сборка
make build-dev         # Быстрая сборка для разработки
make build-debug       # Сборка с отладочной информацией
make clean             # Очистка собранных файлов
make test              # Запуск тестов
make fmt               # Форматирование кода
make vet               # Проверка кода
make check             # Полная проверка (fmt + vet + test)
make tidy              # Обновление зависимостей
make install           # Установка бинарного файла в /usr/local/bin
make run               # Сборка и запуск в режиме разработки
```

#### Запуск в режиме разработки

```bash
make run
# или
go run main.go -h 127.0.0.1 -p 8888 -u socks5://localhost:1080 -l DEBUG
```

### Тестирование

Запуск тестов:
```bash
make test
```

Форматирование и проверка кода:
```bash
make check
```

### Архитектура

Прокси состоит из:
1. **Слой определения протокола** — определяет входящий протокол (HTTP/CONNECT/SOCKS5)
2. **SOCKS сервер** — обрабатывает протокол SOCKS5 на порту прослушивания
3. **HTTP сервер** — обрабатывает HTTP и CONNECT методы на порту прослушивания
4. **Слой upstream прокси** — устанавливает соединения через внешний прокси
5. **Relay соединений** — прозрачно передает данные между соединениями

### Ограничения

- Методы аутентификации SOCKS5: только username/password (нет GSS-API, SCRAM-SHA-1)
- HTTP прокси: только Basic Auth (нет Digest, Kerberos, NTLM)
- Поддержка IPv6 зависит от конфигурации upstream прокси

### Лицензия

MIT
