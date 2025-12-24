package main

import (
	"log"
	"net"

	"MangaHub/internal/tcp"
)

func main() {
	listener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	hub := tcp.NewHub()
	log.Println("TCP Sync Server running on :9090")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go tcp.HandleConnection(conn, hub)
	}
}
