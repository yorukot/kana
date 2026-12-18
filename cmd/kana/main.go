// Command kana serves a self-hosted app for memorising hiragana and katakana.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the binary must not depend on the host's timezone files

	"kana/internal/auth"
	"kana/internal/database"
	"kana/internal/httpserver"
	"kana/internal/review"
	"kana/web"
)

// version is set by the Makefile.
var version = "dev"

const usage = `Kana: a self-hosted app for memorising hiragana and katakana.

Usage:
  kana [serve] [flags]     start the server (default)
  kana hash-password       read a password from stdin and print its bcrypt hash
  kana backup <file>       write a consistent copy of the database
  kana version             print the version

Flags for serve and backup, with their environment variables:
  --data-dir DIR           KANA_DATA_DIR      where kana.db lives (default ./data)
  --database FILE          KANA_DATABASE      database file (default <data-dir>/kana.db)
Flags for serve:
  --host HOST              KANA_HOST          address to listen on (default 127.0.0.1)
  --port PORT              KANA_PORT          port to listen on (default 8080)
  --public-url URL         KANA_PUBLIC_URL    address users open, e.g. https://kana.example.com
  --trust-proxy            KANA_TRUST_PROXY   trust X-Forwarded-* from a reverse proxy

The password has no flag, because flags are visible to other users. Set one of:
  KANA_PASSWORD            the password itself
  KANA_PASSWORD_FILE       a file containing the password
  KANA_PASSWORD_HASH       a bcrypt hash, from "kana hash-password"
If none is set, a password is generated on first start and printed once.
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "kana:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	command := "serve"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command, args = args[0], args[1:]
	}
	switch command {
	case "serve":
		return serve(args, stdout)
	case "hash-password":
		return hashPassword(stdin, stdout)
	case "backup":
		return backup(args, stdout)
	case "version":
		fmt.Fprintln(stdout, version)
		return nil
	case "help":
		fmt.Fprint(stdout, usage)
		return nil
	}
	return fmt.Errorf("unknown command %q; try \"kana help\"", command)
}

type options struct {
	dataDir, database, host, publicURL string
	port                               int
	trustProxy                         bool
}

func (o options) databasePath() string {
	if o.database != "" {
		return o.database
	}
	return filepath.Join(o.dataDir, "kana.db")
}

func env(name, fallback string) string {
	if v, ok := os.LookupEnv(name); ok && v != "" {
		return v
	}
	return fallback
}

func parse(args []string) (options, []string, error) {
	port, err := strconv.Atoi(env("KANA_PORT", "8080"))
	if err != nil {
		return options{}, nil, fmt.Errorf("KANA_PORT: %w", err)
	}
	trust, err := strconv.ParseBool(env("KANA_TRUST_PROXY", "false"))
	if err != nil {
		return options{}, nil, fmt.Errorf("KANA_TRUST_PROXY: %w", err)
	}
	var o options
	f := flag.NewFlagSet("kana", flag.ContinueOnError)
	f.Usage = func() { fmt.Fprint(f.Output(), usage) }
	f.StringVar(&o.dataDir, "data-dir", env("KANA_DATA_DIR", "data"), "")
	f.StringVar(&o.database, "database", env("KANA_DATABASE", ""), "")
	f.StringVar(&o.host, "host", env("KANA_HOST", "127.0.0.1"), "")
	f.IntVar(&o.port, "port", port, "")
	f.StringVar(&o.publicURL, "public-url", env("KANA_PUBLIC_URL", ""), "")
	f.BoolVar(&o.trustProxy, "trust-proxy", trust, "")
	if err := f.Parse(args); err != nil {
		return options{}, nil, err
	}
	return o, f.Args(), nil
}

func passwordConfig() (auth.Config, error) {
	c := auth.Config{Password: os.Getenv("KANA_PASSWORD"), PasswordHash: os.Getenv("KANA_PASSWORD_HASH")}
	if file := os.Getenv("KANA_PASSWORD_FILE"); file != "" {
		if c.Password != "" {
			return c, errors.New("set either KANA_PASSWORD or KANA_PASSWORD_FILE, not both")
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return c, fmt.Errorf("KANA_PASSWORD_FILE: %w", err)
		}
		if c.Password = strings.TrimRight(string(b), "\r\n"); c.Password == "" {
			return c, fmt.Errorf("KANA_PASSWORD_FILE: %s is empty", file)
		}
	}
	return c, nil
}

func serve(args []string, stdout io.Writer) error {
	o, rest, err := parse(args)
	if err != nil {
		return err
	}
	if len(rest) > 0 {
		return fmt.Errorf("unexpected argument %q", rest[0])
	}
	var public *url.URL
	if o.publicURL != "" {
		public, err = url.Parse(o.publicURL)
		if err != nil || public.Host == "" || public.Scheme != "http" && public.Scheme != "https" {
			return fmt.Errorf("--public-url %q must look like https://kana.example.com", o.publicURL)
		}
		if strings.Trim(public.Path, "/") != "" {
			return errors.New("--public-url must not contain a path; kana has to run at the root of a host")
		}
	}
	password, err := passwordConfig()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	db, err := database.Open(ctx, o.databasePath())
	if err != nil {
		return err
	}
	defer db.Close()
	authService, generated, err := auth.New(ctx, db, password, time.Now)
	if err != nil {
		return err
	}
	handler, err := httpserver.New(httpserver.Config{
		Auth: authService, Review: review.NewService(db, time.Now), Assets: web.Files(), Log: log,
		PublicURL: public, TrustProxy: o.trustProxy, Version: version,
	})
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", net.JoinHostPort(o.host, strconv.Itoa(o.port)))
	if err != nil {
		return err
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	address := "http://" + listener.Addr().String()
	if public != nil {
		address = public.String()
	}
	fmt.Fprintf(stdout, "Kana %s is running at %s\nData: %s\n", version, address, o.databasePath())
	if generated != "" {
		fmt.Fprintf(stdout, "\n  Your password is: %s\n\n  It will not be shown again. Set KANA_PASSWORD to choose your own.\n\n", generated)
	}

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	stop() // a second Ctrl-C now kills the process immediately
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}

func hashPassword(stdin io.Reader, stdout io.Writer) error {
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	hash, err := auth.HashPassword(strings.TrimRight(line, "\r\n"))
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, hash)
	return nil
}

func backup(args []string, stdout io.Writer) error {
	o, rest, err := parse(args)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return errors.New("usage: kana backup [--data-dir DIR] <file>")
	}
	if _, err := os.Stat(o.databasePath()); err != nil {
		return err // do not create an empty database just to copy it
	}
	ctx := context.Background()
	db, err := database.Open(ctx, o.databasePath())
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Backup(ctx, db, rest[0]); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Wrote", rest[0])
	return nil
}
