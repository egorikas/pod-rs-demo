package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

var ready = true

func main() {
	hostname, _ := os.Hostname()
	pod := os.Getenv("POD_NAME")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello from host=%s pod=%s time=%s\n", hostname, pod, time.Now().Format(time.RFC3339))
	})

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	http.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if ready {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ready"))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("not ready"))
	})

	http.HandleFunc("/toggle-ready", func(w http.ResponseWriter, r *http.Request) {
		ready = !ready
		_, _ = fmt.Fprintf(w, "ready=%v\n", ready)
	})

	// Optional: exit after FAIL_AFTER duration (e.g., 20s) to demo restarts
	if dstr := os.Getenv("FAIL_AFTER"); dstr != "" {
		if d, err := time.ParseDuration(dstr); err == nil {
			go func() {
				time.Sleep(d)
				log.Printf("exiting after %s", d)
				os.Exit(1)
			}()
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
