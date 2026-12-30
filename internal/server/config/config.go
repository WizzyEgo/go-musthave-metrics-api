// Package config читает настройки сервера из флагов и переменных окружения.
package config

import (
	"flag"
	"io"
	"os"
	"reflect"
	"strconv"
	"time"

	"github.com/caarlos0/env/v11"
)

const (
	// DefaultAddress — адрес HTTP-сервера по умолчанию.
	DefaultAddress = "localhost:8080"
	// DefaultLogLevel — уровень логирования по умолчанию.
	DefaultLogLevel = "debug"
	// DefaultStoreInterval — период сохранения метрик на диск.
	DefaultStoreInterval = 300 * time.Second
	// DefaultFileStoragePath — файл с текущими значениями метрик.
	// Пустое значение отключает запись на диск.
	DefaultFileStoragePath = "/tmp/metrics-db.json"
	// DefaultRestore — загружать ли файл метрик при старте сервера.
	DefaultRestore = true
)

// ServerConfig — параметры запуска HTTP-сервера метрик.
type ServerConfig struct {
	Address         string        `env:"ADDRESS"`           // адрес HTTP-сервера
	LogLevel        string        `env:"LOG_LEVEL"`         // уровень логирования
	StoreInterval   time.Duration `env:"STORE_INTERVAL"`    // период сохранения на диск; 0 — синхронная запись
	FileStoragePath string        `env:"FILE_STORAGE_PATH"` // файл метрик; пустая строка отключает запись
	Restore         bool          `env:"RESTORE"`           // загружать файл метрик при старте
	DatabaseDSN     string        `env:"DATABASE_DSN"`      // строка подключения к PostgreSQL
	Key             string        `env:"KEY"`               // ключ HMAC-SHA256; пустая строка отключает подпись
	AuditFile       string        `env:"AUDIT_FILE"`        // файл аудита; пустая строка отключает запись
	AuditURL        string        `env:"AUDIT_URL"`         // URL аудита; пустая строка отключает отправку
}

// ParseServer читает флаги командной строки и переменные окружения.
// Переменные окружения имеют приоритет над флагами.
func ParseServer() (ServerConfig, error) {
	return parseServer(os.Args[1:], os.Stderr, nil)
}

func parseServerFlags(args []string, output io.Writer) (ServerConfig, error) {
	return parseServer(args, output, map[string]string{})
}

func parseServer(args []string, output io.Writer, environ map[string]string) (ServerConfig, error) {
	cfg := ServerConfig{
		Address:         DefaultAddress,
		LogLevel:        DefaultLogLevel,
		StoreInterval:   DefaultStoreInterval,
		FileStoragePath: DefaultFileStoragePath,
		Restore:         DefaultRestore,
	}
	storeSec := int(DefaultStoreInterval / time.Second)

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.SetOutput(output)
	fs.StringVar(&cfg.Address, "a", DefaultAddress, "адрес эндпоинта HTTP-сервера")
	fs.StringVar(&cfg.LogLevel, "l", DefaultLogLevel, "уровень логирования")
	fs.IntVar(&storeSec, "i", int(DefaultStoreInterval/time.Second), "интервал сохранения метрик на диск в секундах (0 — синхронная запись)")
	fs.StringVar(&cfg.FileStoragePath, "f", DefaultFileStoragePath, "файл для сохранения метрик (пустое значение отключает запись)")
	fs.BoolVar(&cfg.Restore, "r", DefaultRestore, "загружать сохранённые метрики при старте сервера")
	fs.StringVar(&cfg.DatabaseDSN, "d", "", "адрес подключения к PostgreSQL")
	fs.StringVar(&cfg.Key, "k", "", "ключ для проверки подписи тела запроса HMAC-SHA256")
	fs.StringVar(&cfg.AuditFile, "audit-file", "", "файл для логов аудита (пустое значение отключает запись)")
	fs.StringVar(&cfg.AuditURL, "audit-url", "", "URL для отправки логов аудита (пустое значение отключает отправку)")
	if err := fs.Parse(args); err != nil {
		return ServerConfig{}, err
	}

	cfg.StoreInterval = time.Duration(storeSec) * time.Second

	if err := env.ParseWithOptions(&cfg, env.Options{
		Environment: environ,
		FuncMap:     secondsParsers(),
	}); err != nil {
		return ServerConfig{}, err
	}
	applyFileStoragePath(&cfg, environ)
	return cfg, nil
}

func applyFileStoragePath(cfg *ServerConfig, environ map[string]string) {
	const key = "FILE_STORAGE_PATH"
	if environ != nil {
		if value, ok := environ[key]; ok {
			cfg.FileStoragePath = value
		}
		return
	}
	if value, ok := os.LookupEnv(key); ok {
		cfg.FileStoragePath = value
	}
}

func secondsParsers() map[reflect.Type]env.ParserFunc {
	return map[reflect.Type]env.ParserFunc{
		reflect.TypeOf(time.Duration(0)): func(v string) (interface{}, error) {
			seconds, err := strconv.Atoi(v)
			if err != nil {
				return nil, err
			}
			return time.Duration(seconds) * time.Second, nil
		},
	}
}
