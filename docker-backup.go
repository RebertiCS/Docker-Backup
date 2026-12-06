package main

import (
	"os"
	"log"
	"strings"

	"github.com/joho/godotenv"
)

type BackupConfig struct {
	Path string
	Containers []string
}

func (b BackupConfig) Create() BackupConfig {
	if err := godotenv.Load(os.Args[1]); err != nil {
		log.Fatal(err)
	}

	b.Path = os.Getenv("BACKUP_PATH")
	b.Containers = strings.Split(os.Getenv("CONTAINER_LIST"), ",")

	return b
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Missing configuration file, usage: docker-backup <CONFIG_FILE>")
	}

	bk_config := BackupConfig{}.Create()

	log.Println("Config File: ", os.Args[1])
	log.Println("Backup Path: ", bk_config.Path)
	log.Println("Containers: ", bk_config.Containers)
}
