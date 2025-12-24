package main

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

func SyncMonitor(token string) error {
	conn, err := net.Dial("tcp", "localhost:9090")
	if err != nil {
		return err
	}
	defer conn.Close()

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	// auth
	encoder.Encode(map[string]string{
		"type":  "auth",
		"token": token,
	})

	fmt.Println("Monitoring real-time sync updates... (Ctrl+C to exit)")

	for {
		var msg map[string]interface{}
		if err := decoder.Decode(&msg); err != nil {
			return err
		}

		if msg["type"] == "progress_update" {
			fmt.Printf(
				"[%s] Update: %s → Chapter %v\n",
				time.Now().Format("15:04:05"),
				msg["manga_id"],
				msg["chapter"],
			)
		}
	}
}
