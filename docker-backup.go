package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/walle/targz"
	"github.com/joho/godotenv"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type BackupConfig struct {
	Path string
	Containers []string

	Cli client.APIClient
	Context context.Context
}

func (b BackupConfig) Create() BackupConfig {
	if err := godotenv.Load(os.Args[1]); err != nil {
		log.Fatal(err)
	}

	b.Path = os.Getenv("BACKUP_PATH")
	b.Containers = strings.Split(os.Getenv("CONTAINER_LIST"), ",")
	b.Context = context.Background()

	cli, err := client.New(
		client.FromEnv,
		client.WithUserAgent("docker-backup/0.1.0"),
	)

	if err != nil {
		log.Fatalf("failed to initialize docker client: %v\n", err)
	}

	b.Cli = cli

	return b
}


func (b BackupConfig) GetContainers() client.ContainerListResult {
	filters := make(client.Filters).Add("name", b.Containers...)

	result, err := b.Cli.ContainerList(b.Context, client.ContainerListOptions{
		All: true,
		Filters: filters,
	})

	if err != nil {
		log.Fatalln(err)
	}

	return result
}

func (b BackupConfig) Close() {
	b.Cli.Close()
}

func BackupContainer(b BackupConfig, ctr container.Summary) error {
	if len(ctr.Mounts) == 0 {
		log.Printf("no mounts found for %s\n", ctr.ID)

		return nil
	}

	log.Printf("stopping container: %s\n", ctr.ID)

	b.Cli.ContainerPause(b.Context, ctr.ID, client.ContainerPauseOptions{})

	for _, mount := range ctr.Mounts {
		if mount.RW {
			file_name := fmt.Sprintf("%s-%s.tar.gz", time.Now().Format("2006-02-01"), mount.Name)
			target_file := fmt.Sprintf("%s/%s/%s", b.Path, ctr.Names[0], file_name)

			log.Printf("creating backup: container: %s, volume: %s, source_path: %s, target: %s\n", ctr.Names[0], mount.Name, mount.Source, target_file)

			err := targz.Compress(mount.Source, target_file)

			if err != nil {
				log.Printf("failed to create backup: %v\n", err)
			}
		}
	}

	log.Printf("starting container: %s", ctr.ID)

	_, start_err := b.Cli.ContainerUnpause(b.Context, ctr.ID, client.ContainerUnpauseOptions{})

	if start_err != nil {
		return start_err
	}

	return nil
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Missing configuration file, usage: docker-backup <CONFIG_FILE>")
	}

	bk_config := BackupConfig{}.Create()

	defer bk_config.Close()

	log.Println("config file: ", os.Args[1])
	log.Println("backup path: ", bk_config.Path)
	log.Println("containers: ", bk_config.Containers)

	container_list := bk_config.GetContainers()

	for _, ctr := range container_list.Items {
		err := BackupContainer(bk_config, ctr)

		if err != nil {
			log.Fatalf("failed backup for container [%s]: %v\n", ctr.ID, err)
		}
	}
}
