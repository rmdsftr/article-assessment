package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server Server
	DB     DB
}

type Server struct {
	Addr string
	Mode string

	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

type DB struct {
	Host     string
	Port     string
	User     string
	Name     string
	Password string
	SSLMode  string

	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	ConnectTimeout  time.Duration
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("config gagal memuat env: %w", err)
	}

	var l loader
	cfg := Config{
		Server: Server{
			Addr: l.str("SERVER_ADDR", ":8080"),
			Mode: l.str("SERVER_MODE", "development"),

			ReadTimeout:       l.dur("SERVER_READ_TIMEOUT", 5*time.Second),
			ReadHeaderTimeout: l.dur("SERVER_READ_HEADER_TIMEOUT", 2*time.Second),
			WriteTimeout:      l.dur("SERVER_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:       l.dur("SERVER_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout:   l.dur("SERVER_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		DB: DB{
			Host:     l.str("DB_HOST", "localhost"),
			Port:     l.str("DB_PORT", "5432"),
			User:     l.required("DB_USER"),
			Password: l.required("DB_PASSWORD"),
			Name:     l.required("DB_NAME"),
			SSLMode:  l.str("DB_SSLMODE", "disable"),

			MaxOpenConns:    l.num("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    l.num("DB_MAX_IDLE_CONNS", 25),
			ConnMaxLifetime: l.dur("DB_CONN_MAX_LIFETIME", 5*time.Minute),
			ConnMaxIdleTime: l.dur("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
			ConnectTimeout:  l.dur("DB_CONNECT_TIMEOUT", 5*time.Second),
		},
	}

	if err := l.err(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (db DB) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(db.User, db.Password),
		Host:     net.JoinHostPort(db.Host, db.Port),
		Path:     "/" + db.Name,
		RawQuery: url.Values{"sslmode": {db.SSLMode}}.Encode(),
	}
	return u.String()
}

type loader struct {
	errs []error
}

func (l *loader) required(key string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		l.errs = append(l.errs, fmt.Errorf("%s wajib diisi", key))
	}
	return v
}

func (l *loader) str(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func (l *loader) num(key string, def int) int {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s harus berupa angka, dapat %q", key, s))
		return def
	}
	return v
}

func (l *loader) dur(key string, def time.Duration) time.Duration {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s harusnya berupa durasi, dapat %q", key, s))
		return def
	}
	return v
}

func (l *loader) err() error {
	if len(l.errs) == 0 {
		return nil
	}
	return fmt.Errorf("error config : %w", errors.Join(l.errs...))
}
