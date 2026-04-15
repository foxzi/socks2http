# socks2http

Универсальный прокси-сервер на Go, который принимает HTTP/HTTPS и SOCKS5 соединения и перенаправляет их через внешний SOCKS или HTTP прокси.

## Описание

SOCKS2HTTP прокси работает как промежуточный прокси-сервер, который:
- Принимает входящие соединения по различным протоколам (HTTP, HTTP CONNECT, SOCKS5)
- Перенаправляет их через внешний SOCKS4/SOCKS5 или HTTP прокси
- Поддерживает авторизацию на upstream прокси (Basic Auth для HTTP, user/pass для SOCKS5)

Это полезно, когда у вас есть SOCKS-прокси, но приложение поддерживает только HTTP/HTTPS прокси, или наоборот. Также позволяет конвертировать HTTP прокси в SOCKS5.

## Возможности

- ✅ Поддержка HTTP запросов (GET, POST, HEAD, PUT, DELETE, OPTIONS)
- ✅ Поддержка HTTP CONNECT метода для HTTPS туннелирования
- ✅ Поддержка SOCKS5 протокола на входе
- ✅ Перенаправление через SOCKS4/SOCKS5 прокси
- ✅ Перенаправление через HTTP прокси (CONNECT метод)
- ✅ Авторизация на upstream прокси (username/password для SOCKS, Basic Auth для HTTP)
- ✅ Graceful shutdown по сигналам SIGINT/SIGTERM
- ✅ Логирование соединений и ошибок

## Требования

- Go 1.23.0 или выше

## Установка

### Сборка с помощью Makefile (рекомендуется)

```bash
git clone <repository-url>
cd socks2http
make build
```

Бинарный файл будет создан в директории `build/socks2http`.

### Сборка из исходников

```bash
go build -o socks2http main.go
```

### Установка в систему

```bash
make install
# Установит в /usr/local/bin/socks2http
```

## Использование

### Базовый запуск (SOCKS5)

```bash
./socks2http --proxy-url socks5://upstream-server:1080
# или короткая версия
./socks2http -u socks5://upstream-server:1080
```

### Базовый запуск (HTTP прокси)

```bash
./socks2http --proxy-url http://upstream-server:8080
# или короткая версия
./socks2http -u http://upstream-server:8080
```

### С авторизацией (SOCKS5)

```bash
./socks2http --proxy-url socks5://username:password@upstream-server:1080
# или короткая версия
./socks2http -u socks5://username:password@upstream-server:1080
```

### С авторизацией (HTTP прокси)

```bash
./socks2http --proxy-url http://username:password@upstream-server:8080
# или короткая версия
./socks2http -u http://username:password@upstream-server:8080
```

### Полный пример (длинные параметры)

```bash
./socks2http \
  --listen-host 127.0.0.1 \
  --listen-port 8888 \
  --proxy-url socks5://user:pass@proxy.example.com:1080 \
  --log-level DEBUG
```

### Полный пример (короткие параметры)

```bash
./socks2http -h 127.0.0.1 -p 8888 -u http://user:pass@proxy.example.com:8080 -l DEBUG
```

## Параметры командной строки

| Длинный параметр | Короткий | Описание | Значение по умолчанию |
|------------------|----------|----------|----------------------|
| `--listen-host` | `-h` | Локальный адрес для входящих соединений | `127.0.0.1` |
| `--listen-port` | `-p` | Локальный порт для входящих соединений | `8888` |
| `--proxy-url` | `-u` | URL прокси в формате `socks5://...` или `http://...` | *обязательный* |
| `--log-level` | `-l` | Уровень логирования (DEBUG, INFO, WARNING, ERROR, CRITICAL) | `INFO` |

## Формат proxy-url

### SOCKS прокси
```
socks5://server:port                          # Без авторизации (порт по умолчанию: 1080)
socks5://username:password@server:port        # С авторизацией
socks4://server:port                          # SOCKS4 (будет использован SOCKS5)
```

### HTTP прокси
```
http://server:port                            # Без авторизации (порт по умолчанию: 8080)
http://username:password@server:port          # С авторизацией (Basic Auth)
```

**Примечания:**
- SOCKS4 не поддерживается библиотекой `golang.org/x/net/proxy`, поэтому при указании `socks4://` будет использован SOCKS5 с предупреждением.
- HTTP прокси использует метод CONNECT для туннелирования всех соединений.

## Примеры использования

### Настройка браузера

После запуска прокси настройте браузер на использование:
- **HTTP прокси:** `127.0.0.1:8888`
- **HTTPS прокси:** `127.0.0.1:8888`
- **SOCKS прокси:** `127.0.0.1:8888`

### Использование с curl

```bash
# HTTP запрос
curl -x http://127.0.0.1:8888 http://example.com

# HTTPS через CONNECT
curl -x http://127.0.0.1:8888 https://example.com

# Через SOCKS5
curl --socks5 127.0.0.1:8888 http://example.com
```

### Использование с приложениями

Укажите в настройках приложения:
```
HTTP Proxy: 127.0.0.1:8888
HTTPS Proxy: 127.0.0.1:8888
```

## Схема работы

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

## Логирование

Пример вывода логов:

```
2025/04/01 10:30:45 Прокси запущен на 127.0.0.1:8888
2025/04/01 10:30:45 Использует SOCKS5-прокси proxy.example.com:1080
2025/04/01 10:30:45 Использует авторизацию для имени пользователя: user
2025/04/01 10:30:50 Новое соединение от 127.0.0.1:54321
2025/04/01 10:30:50 Соединение к example.com:443
```

## Остановка сервера

Для корректной остановки используйте `Ctrl+C` или отправьте сигнал `SIGINT`/`SIGTERM`:

```bash
# Из другого терминала
pkill -SIGTERM socks2http
```

Прокси закроет все активные соединения и завершит работу.

## Разработка

### Makefile команды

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
make install           # Установка в /usr/local/bin
make uninstall         # Удаление из системы
make cross-compile     # Сборка для всех платформ
make release           # Создание релиза
```

### Зависимости

```bash
make deps              # Загрузить зависимости
# или
go get golang.org/x/net/proxy
```

### Обновление зависимостей

```bash
make tidy
# или
go mod tidy
```

### Запуск в режиме разработки

```bash
make build-dev
./build/socks2http -u socks5://localhost:1080 -l DEBUG

# или напрямую
go run main.go -u socks5://localhost:1080 -l DEBUG
```

### Кросс-компиляция

Сборка для разных платформ:

```bash
make cross-compile
```

Будут созданы бинарные файлы для:
- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64)

### Создание релиза

```bash
make release VERSION=1.0.0
```

Создаст tar.gz архивы для всех платформ в директории `dist/`.

## Известные ограничения

- SOCKS4 не поддерживается библиотекой `golang.org/x/net/proxy` (автоматически переключается на SOCKS5)
- IPv6 адреса в SOCKS5 запросах не поддерживаются (только IPv4 и доменные имена)
- HTTP прокси использует только метод CONNECT (не поддерживает прямое проксирование HTTP запросов)

## Лицензия

MIT

## Автор

Создано для удобного использования SOCKS-прокси с приложениями, поддерживающими только HTTP/HTTPS прокси.
