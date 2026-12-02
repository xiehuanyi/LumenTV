package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"runtime"

	webview "github.com/webview/webview_go"

	"lumentv/internal/server"
	"lumentv/internal/store"
)

func main() {
	runtime.LockOSThread()

	webOnly := flag.Bool("web", false, "run HTTP server only without opening native WebView")
	addr := flag.String("addr", "127.0.0.1:0", "HTTP listen address (use e.g. 127.0.0.1:8080 with -web)")
	debug := flag.Bool("debug", false, "enable WebView developer tools")
	flag.Parse()

	st, err := store.New()
	if err != nil {
		log.Fatalf("init store: %v", err)
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen %s: %v", *addr, err)
	}
	url := fmt.Sprintf("http://%s", ln.Addr().String())

	srv := server.New(st)
	httpServer := &http.Server{Handler: srv.Handler()}

	if *webOnly {
		log.Printf("LumenTV running at %s", url)
		log.Fatal(httpServer.Serve(ln))
	}

	go func() {
		if err := httpServer.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("http server error: %v", err)
		}
	}()

	w := webview.New(*debug)
	if w == nil {
		log.Fatalf("failed to create native webview; try running with -web")
	}
	defer w.Destroy()

	w.SetTitle("LumenTV")
	w.SetSize(1280, 820, webview.HintNone)
	w.Navigate(url)
	w.Run()
}
