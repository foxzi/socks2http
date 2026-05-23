package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/net/proxy"
)

// Информация о версии (заполняется через ldflags при сборке)
var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

// Константы типов прокси
const (
	ProxyTypeSOCKS4 = 4
	ProxyTypeSOCKS5 = 5
	ProxyTypeHTTP   = 10
)

// ProxyServer структура для управления прокси
type ProxyServer struct {
	ListenHost  string
	ListenPort  int
	ProxyHost   string
	ProxyPort   int
	ProxyType   int // ProxyTypeSOCKS4, ProxyTypeSOCKS5, ProxyTypeHTTP
	Username    string
	Password    string
	LogLevel    string
	listener    net.Listener
	running     atomic.Bool
	connections map[net.Conn]struct{}
	connMutex   sync.Mutex
}

// NewProxyServer создает новый экземпляр ProxyServer
func NewProxyServer(listenHost string, listenPort int, proxyHost string, proxyPort int, proxyType int, username, password, logLevel string) *ProxyServer {
	return &ProxyServer{
		ListenHost:  listenHost,
		ListenPort:  listenPort,
		ProxyHost:   proxyHost,
		ProxyPort:   proxyPort,
		ProxyType:   proxyType,
		Username:    username,
		Password:    password,
		LogLevel:    logLevel,
		connections: make(map[net.Conn]struct{}),
	}
}

// Start запускает прокси-сервер
func (s *ProxyServer) Start() error {
	var err error
	listenAddr := fmt.Sprintf("%s:%d", s.ListenHost, s.ListenPort)
	s.listener, err = net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}

	log.Printf("Прокси запущен на %s", listenAddr)
	proxyTypeName := s.getProxyTypeName()
	log.Printf("Использует %s-прокси %s:%d", proxyTypeName, s.ProxyHost, s.ProxyPort)
	if s.Username != "" {
		log.Printf("Использует авторизацию для имени пользователя: %s", s.Username)
	}

	s.running.Store(true)

	// Обработка входящих соединений
	for s.running.Load() {
		conn, err := s.listener.Accept()
		if err != nil {
			if !s.running.Load() {
				return nil
			}
			log.Printf("Ошибка при принятии соединения: %v", err)
			continue
		}

		clientAddr := conn.RemoteAddr().String()
		log.Printf("Новое соединение от %s", clientAddr)

		// Добавляем соединение в список активных
		s.connMutex.Lock()
		s.connections[conn] = struct{}{}
		s.connMutex.Unlock()

		// Запускаем горутину для обработки соединения
		go s.handleConnection(conn)
	}

	return nil
}

// Stop останавливает прокси-сервер
func (s *ProxyServer) Stop() {
	s.running.Store(false)
	if s.listener != nil {
		s.listener.Close()
	}

	// Закрываем все активные соединения
	s.connMutex.Lock()
	for conn := range s.connections {
		conn.Close()
	}
	s.connections = make(map[net.Conn]struct{})
	s.connMutex.Unlock()

	log.Println("Прокси остановлен")
}

// handleConnection обрабатывает входящее клиентское соединение
func (s *ProxyServer) handleConnection(clientConn net.Conn) {
	defer func() {
		clientConn.Close()
		// Удаляем соединение из списка активных
		s.connMutex.Lock()
		delete(s.connections, clientConn)
		s.connMutex.Unlock()
	}()

	// Читаем первые байты для определения типа протокола
	peek := make([]byte, 4096)
	n, err := clientConn.Read(peek)
	if err != nil {
		log.Printf("Ошибка при чтении первых байт: %v", err)
		return
	}

	if n == 0 {
		return
	}

	// Определяем тип запроса: HTTP, CONNECT, SOCKS5
	var targetHost string
	var targetPort int
	var skipForwarding bool

	if bytes.HasPrefix(peek[:n], []byte{0x05}) {
		// SOCKS5 протокол
		targetHost, targetPort, err = s.handleSocks5(clientConn, peek[:n])
		if err != nil {
			log.Printf("Ошибка при обработке SOCKS5: %v", err)
			return
		}
		skipForwarding = true

	} else if bytes.HasPrefix(peek[:n], []byte("CONNECT")) {
		// HTTP CONNECT метод
		targetHost, targetPort, err = s.handleConnect(clientConn, peek[:n])
		if err != nil {
			log.Printf("Ошибка при обработке CONNECT: %v", err)
			return
		}
		skipForwarding = true

	} else if bytes.HasPrefix(peek[:n], []byte("GET")) || bytes.HasPrefix(peek[:n], []byte("POST")) ||
		bytes.HasPrefix(peek[:n], []byte("HEAD")) || bytes.HasPrefix(peek[:n], []byte("PUT")) ||
		bytes.HasPrefix(peek[:n], []byte("DELETE")) || bytes.HasPrefix(peek[:n], []byte("OPTIONS")) {
		// HTTP запрос
		targetHost, targetPort, err = s.extractHostFromHTTP(peek[:n])
		if err != nil {
			log.Printf("Ошибка при извлечении хоста из HTTP запроса: %v", err)
			return
		}
		skipForwarding = false
	} else {
		log.Printf("Неизвестный протокол")
		return
	}

	log.Printf("Соединение к %s:%d", targetHost, targetPort)

	// Создаем соединение через прокси
	dialer, err := s.createDialer()
	if err != nil {
		log.Printf("Ошибка при создании диалера: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	targetConn, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", targetHost, targetPort))
	if err != nil {
		log.Printf("Ошибка при соединении через прокси: %v", err)
		return
	}
	defer targetConn.Close()

	// Если это HTTP запрос, отправляем оригинальные данные
	if !skipForwarding {
		_, err = targetConn.Write(peek[:n])
		if err != nil {
			log.Printf("Ошибка при отправке данных: %v", err)
			return
		}
	}

	// Настраиваем двусторонний обмен данными
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		s.transfer(clientConn, targetConn, "client->target")
	}()

	go func() {
		defer wg.Done()
		s.transfer(targetConn, clientConn, "target->client")
	}()

	// Ждем завершения обеих горутин
	wg.Wait()
}

// handleSocks5 обрабатывает запрос SOCKS5
func (s *ProxyServer) handleSocks5(conn net.Conn, initialData []byte) (string, int, error) {
	// Отвечаем на приветствие SOCKS5
	_, err := conn.Write([]byte{0x05, 0x00})
	if err != nil {
		return "", 0, err
	}

	// Читаем команду соединения
	commandBuf := make([]byte, 1024)
	n, err := conn.Read(commandBuf)
	if err != nil {
		return "", 0, err
	}

	if n < 7 || commandBuf[0] != 0x05 || commandBuf[1] != 0x01 {
		return "", 0, fmt.Errorf("некорректный SOCKS5 запрос")
	}

	// Определяем тип адреса
	var host string
	var port int

	addrType := commandBuf[3]
	switch addrType {
	case 0x01: // IPv4
		host = net.IPv4(commandBuf[4], commandBuf[5], commandBuf[6], commandBuf[7]).String()
		port = int(binary.BigEndian.Uint16(commandBuf[8:10]))
	case 0x03: // Domain name
		domainLen := int(commandBuf[4])
		if 5+domainLen+2 > n {
			return "", 0, fmt.Errorf("некорректная длина доменного имени")
		}
		host = string(commandBuf[5 : 5+domainLen])
		port = int(binary.BigEndian.Uint16(commandBuf[5+domainLen : 5+domainLen+2]))
	default:
		return "", 0, fmt.Errorf("неподдерживаемый тип адреса: %d", addrType)
	}

	// Отправляем ответ об успешном соединении
	reply := []byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0}
	_, err = conn.Write(reply)
	if err != nil {
		return "", 0, err
	}

	return host, port, nil
}

// handleConnect обрабатывает метод HTTP CONNECT
func (s *ProxyServer) handleConnect(conn net.Conn, initialData []byte) (string, int, error) {
	// Извлекаем целевой хост и порт из запроса CONNECT
	lines := strings.Split(string(initialData), "\r\n")
	if len(lines) == 0 {
		return "", 0, fmt.Errorf("пустой запрос CONNECT")
	}

	connectLine := strings.Split(lines[0], " ")
	if len(connectLine) < 2 {
		return "", 0, fmt.Errorf("неверный формат CONNECT запроса")
	}

	// Парсим адрес назначения
	target := connectLine[1]
	hostPort := strings.Split(target, ":")
	if len(hostPort) != 2 {
		return "", 0, fmt.Errorf("неверный формат адреса: %s", target)
	}

	host := hostPort[0]
	port, err := strconv.Atoi(hostPort[1])
	if err != nil {
		return "", 0, err
	}

	// Отправляем ответ о успешном соединении
	response := "HTTP/1.1 200 Connection established\r\n\r\n"
	_, err = conn.Write([]byte(response))
	if err != nil {
		return "", 0, err
	}

	return host, port, nil
}

// extractHostFromHTTP извлекает хост из HTTP запроса
func (s *ProxyServer) extractHostFromHTTP(data []byte) (string, int, error) {
	// Ищем заголовок Host в HTTP запросе
	lines := strings.Split(string(data), "\r\n")
	if len(lines) < 2 {
		return "", 0, fmt.Errorf("некорректный HTTP запрос")
	}

	// Извлекаем URL из первой строки
	requestLine := strings.Split(lines[0], " ")
	if len(requestLine) < 3 {
		return "", 0, fmt.Errorf("некорректная строка запроса")
	}

	urlStr := requestLine[1]
	if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "/") {
		urlStr = "http://" + urlStr
	}

	var host string
	var port int = 80 // По умолчанию HTTP порт

	// Если это относительный URL, ищем хост в заголовках
	if strings.HasPrefix(urlStr, "/") {
		for _, line := range lines[1:] {
			if strings.HasPrefix(strings.ToLower(line), "host:") {
				hostHeader := strings.TrimSpace(line[5:])
				hostParts := strings.Split(hostHeader, ":")
				host = hostParts[0]
				if len(hostParts) > 1 {
					portVal, err := strconv.Atoi(hostParts[1])
					if err == nil {
						port = portVal
					}
				}
				break
			}
		}
		if host == "" {
			return "", 0, fmt.Errorf("заголовок Host не найден")
		}
	} else {
		// Если это абсолютный URL, извлекаем хост из URL
		parsedURL, err := url.Parse(urlStr)
		if err != nil {
			return "", 0, err
		}
		host = parsedURL.Hostname()
		if parsedURL.Port() != "" {
			portVal, err := strconv.Atoi(parsedURL.Port())
			if err == nil {
				port = portVal
			}
		} else if parsedURL.Scheme == "https" {
			port = 443
		}
	}

	return host, port, nil
}

// getProxyTypeName возвращает строковое название типа прокси
func (s *ProxyServer) getProxyTypeName() string {
	switch s.ProxyType {
	case ProxyTypeSOCKS4:
		return "SOCKS4"
	case ProxyTypeSOCKS5:
		return "SOCKS5"
	case ProxyTypeHTTP:
		return "HTTP"
	default:
		return "UNKNOWN"
	}
}

// createDialer создает диалер в зависимости от типа прокси
func (s *ProxyServer) createDialer() (ContextDialer, error) {
	switch s.ProxyType {
	case ProxyTypeSOCKS4, ProxyTypeSOCKS5:
		return s.createSocksDialer()
	case ProxyTypeHTTP:
		return s.createHTTPDialer()
	default:
		return nil, fmt.Errorf("неподдерживаемый тип прокси: %d", s.ProxyType)
	}
}

// ContextDialer интерфейс для диалера с поддержкой контекста
type ContextDialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// createSocksDialer создает диалер для SOCKS-прокси
func (s *ProxyServer) createSocksDialer() (ContextDialer, error) {
	var auth *proxy.Auth
	if s.Username != "" || s.Password != "" {
		auth = &proxy.Auth{
			User:     s.Username,
			Password: s.Password,
		}
	}

	socksAddr := fmt.Sprintf("%s:%d", s.ProxyHost, s.ProxyPort)
	var dialer proxy.Dialer
	var err error

	// В golang.org/x/net/proxy нет SOCKS4, поэтому используем только SOCKS5
	// Если требуется SOCKS4, выводим предупреждение и используем SOCKS5
	if s.ProxyType == ProxyTypeSOCKS4 {
		log.Printf("ПРЕДУПРЕЖДЕНИЕ: SOCKS4 не поддерживается в x/net/proxy, используем SOCKS5")
	}

	dialer, err = proxy.SOCKS5("tcp", socksAddr, auth, proxy.Direct)
	if err != nil {
		return nil, err
	}

	contextDialer, ok := dialer.(proxy.ContextDialer)
	if !ok {
		return nil, fmt.Errorf("не удалось преобразовать диалер в ContextDialer")
	}

	return contextDialer, nil
}

// httpProxyDialer реализует ContextDialer для HTTP прокси
type httpProxyDialer struct {
	proxyHost string
	proxyPort int
	username  string
	password  string
}

// DialContext устанавливает соединение через HTTP прокси используя метод CONNECT
func (d *httpProxyDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	// Подключаемся к HTTP прокси
	proxyAddr := fmt.Sprintf("%s:%d", d.proxyHost, d.proxyPort)

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", proxyAddr)
	if err != nil {
		return nil, fmt.Errorf("не удалось подключиться к HTTP прокси: %v", err)
	}

	// Формируем CONNECT запрос
	connectReq := fmt.Sprintf("CONNECT %s HTTP/1.1\r\nHost: %s\r\n", address, address)

	// Добавляем авторизацию если указаны учетные данные
	if d.username != "" {
		credentials := base64.StdEncoding.EncodeToString([]byte(d.username + ":" + d.password))
		connectReq += fmt.Sprintf("Proxy-Authorization: Basic %s\r\n", credentials)
	}

	connectReq += "\r\n"

	// Отправляем CONNECT запрос
	_, err = conn.Write([]byte(connectReq))
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("не удалось отправить CONNECT запрос: %v", err)
	}

	// Читаем ответ от прокси
	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, nil)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("не удалось прочитать ответ от HTTP прокси: %v", err)
	}
	resp.Body.Close()

	// Проверяем статус ответа
	if resp.StatusCode != http.StatusOK {
		conn.Close()
		return nil, fmt.Errorf("HTTP прокси вернул ошибку: %s", resp.Status)
	}

	return conn, nil
}

// createHTTPDialer создает диалер для HTTP-прокси
func (s *ProxyServer) createHTTPDialer() (ContextDialer, error) {
	return &httpProxyDialer{
		proxyHost: s.ProxyHost,
		proxyPort: s.ProxyPort,
		username:  s.Username,
		password:  s.Password,
	}, nil
}

// transfer копирует данные между двумя соединениями
func (s *ProxyServer) transfer(dst io.Writer, src io.Reader, direction string) {
	_, err := io.Copy(dst, src)
	if err != nil && s.LogLevel == "DEBUG" {
		log.Printf("Ошибка передачи данных (%s): %v", direction, err)
	}
}

// parseProxyURL парсит строку прокси в формате socks5://user:password@server:port или http://user:password@server:port
func parseProxyURL(proxyURL string) (proxyType int, username, password, server string, port int, err error) {
	parsedURL, err := url.Parse(proxyURL)
	if err != nil {
		return 0, "", "", "", 0, fmt.Errorf("не удалось разобрать прокси URL: %v", err)
	}

	switch parsedURL.Scheme {
	case "socks5":
		proxyType = ProxyTypeSOCKS5
	case "socks4":
		proxyType = ProxyTypeSOCKS4
	case "http", "https":
		proxyType = ProxyTypeHTTP
	default:
		return 0, "", "", "", 0, fmt.Errorf("неподдерживаемый тип прокси: %s (поддерживаются: socks4, socks5, http)", parsedURL.Scheme)
	}

	if parsedURL.User != nil {
		username = parsedURL.User.Username()
		password, _ = parsedURL.User.Password()
	}

	server = parsedURL.Hostname()
	portStr := parsedURL.Port()
	if portStr == "" {
		// Порты по умолчанию
		switch proxyType {
		case ProxyTypeHTTP:
			port = 8080
		default:
			port = 1080
		}
	} else {
		port, err = strconv.Atoi(portStr)
		if err != nil {
			return 0, "", "", "", 0, fmt.Errorf("неверный порт: %v", err)
		}
	}

	return proxyType, username, password, server, port, nil
}

func main() {
	// Разбор аргументов командной строки
	var listenHost string
	var listenPort int
	var proxyURL string
	var logLevel string
	var showVersion bool

	// Длинные версии параметров
	flag.StringVar(&listenHost, "listen-host", "127.0.0.1", "Локальный адрес для входящих соединений")
	flag.IntVar(&listenPort, "listen-port", 8888, "Локальный порт для входящих соединений")
	flag.StringVar(&proxyURL, "proxy-url", "", "URL прокси в формате socks5://user:password@server:port или http://user:password@server:port")
	flag.StringVar(&logLevel, "log-level", "INFO", "Уровень логирования (DEBUG, INFO, WARNING, ERROR, CRITICAL)")
	flag.BoolVar(&showVersion, "version", false, "Показать версию и выйти")

	// Короткие версии параметров
	flag.StringVar(&listenHost, "h", "127.0.0.1", "Локальный адрес (короткая версия)")
	flag.IntVar(&listenPort, "p", 8888, "Локальный порт (короткая версия)")
	flag.StringVar(&proxyURL, "u", "", "URL прокси (короткая версия)")
	flag.StringVar(&logLevel, "l", "INFO", "Уровень логирования (короткая версия)")
	flag.BoolVar(&showVersion, "v", false, "Показать версию (короткая версия)")

	flag.Parse()

	if showVersion {
		fmt.Printf("socks2http %s\ncommit: %s\nbuilt:  %s\n", Version, GitCommit, BuildTime)
		os.Exit(0)
	}

	if proxyURL == "" {
		log.Fatalf("Необходимо указать URL прокси (-u или --proxy-url)")
	}

	// Парсим прокси URL
	proxyType, username, password, proxyHost, proxyPort, err := parseProxyURL(proxyURL)
	if err != nil {
		log.Fatalf("Ошибка при разборе прокси URL: %v", err)
	}

	// Настройка логирования
	log.SetOutput(os.Stdout)
	if logLevel == "DEBUG" {
		log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	} else {
		log.SetFlags(log.Ldate | log.Ltime)
	}

	// Создание и запуск прокси
	server := NewProxyServer(listenHost, listenPort, proxyHost, proxyPort, proxyType, username, password, logLevel)

	// Обработка сигналов для плавного завершения
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("Получен сигнал завершения...")
		server.Stop()
	}()

	log.Println("Запуск прокси-сервера...")
	err = server.Start()
	if err != nil {
		log.Fatalf("Ошибка при запуске прокси: %v", err)
	}
}