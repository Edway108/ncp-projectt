package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

func runServer(path string) error {
	cmd := exec.Command("go", "run", path)

	cmd.Dir = projectRoot()

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Start()
}

func projectRoot() string {
	dir, _ := os.Getwd()

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	log.Fatal("Cannot find project root (go.mod)")
	return ""
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Manage MangaHub servers",
}

var serverStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start all MangaHub servers",
	Run: func(cmd *cobra.Command, args []string) {
		log.Println("Starting MangaHub servers...")

		must(runServer("./cmd/tcp_server"))
		must(runServer("./cmd/udp_server"))
		must(runServer("./cmd/grpc_server"))
		must(runServer("./cmd/ws_server"))
		must(runServer("./cmd/api_server"))

		log.Println("All servers started")
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.AddCommand(serverStartCmd)
}
