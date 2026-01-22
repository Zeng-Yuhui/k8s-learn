package main

import (
    "io"
    "net/http"
    "os"
    "fmt"
)

func main() {
    // 业务接口
    http.HandleFunc("/", hello)

    // Liveness Probe：进程活着就 OK
    http.HandleFunc("/health", health)

    // Readiness Probe：模拟“是否就绪”
    http.HandleFunc("/ready", ready)

    http.ListenAndServe(":3000", nil)
}

func hello(w http.ResponseWriter, r *http.Request) {
	host, _ := os.Hostname()
	dbURL := os.Getenv("DB_URL")
	io.WriteString(w, fmt.Sprintf("[v5] Hello, Kubernetes! From host: %s, Get Database Connect URL: %s", host, dbURL))
}

func health(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("ok"))
}

func ready(w http.ResponseWriter, r *http.Request) {
    // 现在先假装永远就绪
    w.WriteHeader(http.StatusOK)
}
