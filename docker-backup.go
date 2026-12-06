package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/moby/moby/client"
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

	cli, err := client.New(
		client.FromEnv,
		client.WithUserAgent("docker-backup/0.1.0"),
	)

	if err != nil {
		log.Fatalf("failed to initialize docker client: %v", err)
	}

	defer cli.Close()

	filters := make(client.Filters).Add("name", bk_config.Containers...)

	result, err := cli.ContainerList(context.Background(), client.ContainerListOptions{
		All: true,
		Filters: filters,
	})

	if err != nil {
		log.Fatalln(err)
	}

	log.Printf("%s  %-22s  %s\n", "ID", "STATUS", "IMAGE")
	for _, ctr := range result.Items {
		log.Printf("%s  %-22s  %s\n", ctr.ID, ctr.Status, ctr.Image)
	}
}
