// CyberChefGO: a low-memory, local-only CyberChef-style workbench.
package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
	"cyberchefgo/internal/server"
)

func main() {
	host := flag.String("host", "127.0.0.1", "listen address (loopback by default)")
	port := flag.Int("port", 8080, "listen port")
	openBrowserFlag := flag.Bool("open", true, "open the default browser on Windows")
	flag.Parse()
	portExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			portExplicit = true
		}
	})

	if !isLoopback(*host) {
		fmt.Fprintln(os.Stderr, "CyberChefGO listens on loopback only. Use a loopback address such as 127.0.0.1 or localhost.")
		os.Exit(2)
	}
	if *port < 1 || *port > 65535 {
		fmt.Fprintln(os.Stderr, "invalid port")
		os.Exit(2)
	}

	temp, err := engine.NewTempStore()
	if err != nil {
		fmt.Fprintln(os.Stderr, "temporary directory:", err)
		os.Exit(1)
	}
	defer temp.RemoveAll()

	handler := server.New(ops.NewRegistry(), temp).Handler()
	httpServer := &http.Server{
		Addr:              net.JoinHostPort(*host, strconv.Itoa(*port)),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}
	listener, err := net.Listen("tcp", httpServer.Addr)
	if err != nil && !portExplicit {
		// Default port is busy: let the OS pick a free one so a double-clicked exe still starts.
		fmt.Fprintf(os.Stderr, "port %d is unavailable (%v); choosing a free port\n", *port, err)
		listener, err = net.Listen("tcp", net.JoinHostPort(*host, "0"))
		if err == nil {
			*port = listener.Addr().(*net.TCPAddr).Port
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "listen:", err)
		os.Exit(1)
	}

	displayHost := *host
	if displayHost == "0.0.0.0" || displayHost == "::" {
		displayHost = "127.0.0.1"
	}
	url := fmt.Sprintf("http://%s/", net.JoinHostPort(displayHost, strconv.Itoa(*port)))
	fmt.Println("CyberChefGO 0.1.0")
	fmt.Println("UI:", url)
	fmt.Println("Press Ctrl+C to stop. Temporary files are removed on exit.")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	if *openBrowserFlag {
		openBrowser(url)
	}

	if err := httpServer.Serve(listener); err != nil && err != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1)
	}
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
