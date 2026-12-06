package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type BackupConfig struct {
	Path string
	Containers []string

	S3Enable bool
	S3Path string
	S3Bucket string

	S3Client s3.Client

	Cli client.APIClient
	Context context.Context
}

func (b BackupConfig) Create() BackupConfig {
	if err := godotenv.Load(os.Args[1]); err != nil {
		log.Fatal(err)
	}

	b.Path = os.Getenv("BACKUP_PATH")
	b.Containers = strings.Split(os.Getenv("CONTAINER_LIST"), " ")
	b.Context = context.Background()

	// Docker Configuration
	cli, err := client.New(
		client.FromEnv,
		client.WithUserAgent("docker-backup/0.1.0"),
	)

	if err != nil {
		log.Fatalf("failed to initialize docker client: %v\n", err)
	}

	b.Cli = cli

	// S3 Configuraiton
	b.S3Enable, _ = strconv.ParseBool(os.Getenv("S3_ENABLED"))

	if b.S3Enable == true {

		region := os.Getenv("S3_REGION")
		accessKey := os.Getenv("S3_KEY")
		secretKey := os.Getenv("S3_SECRET_KEY")

		b.S3Bucket = os.Getenv("S3_BUCKET")
		b.S3Path = os.Getenv("S3_PATH")

		endpointURL := os.Getenv("S3_ENDPOINT")

		cfg, err := config.LoadDefaultConfig(
			b.Context,
			config.WithRegion(region),
			config.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
			),
		)
		if err != nil {
			log.Fatalf("failed to create s3client config: %v", err)
		}

		b.S3Client = *s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(endpointURL)
			o.UsePathStyle = true
		})

	}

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

func (b BackupConfig) UploadFile(src, dest string) error {
	file, err := os.Open(src)

	if err != nil {
		log.Printf("can't read backup: file: %s, error: %v\n", src, err)
	} else {
		defer file.Close()

		log.Printf("uploading to S3: file: %s, key: %s\n", src, dest)
		_, err = b.S3Client.PutObject(b.Context, &s3.PutObjectInput{
			Bucket: aws.String(b.S3Bucket),
			Key:    aws.String(dest),
			Body:   file,
			ContentType: aws.String("application/gzip"),
		})
	}

	return err
}

func (b BackupConfig) Close() {
	b.Cli.Close()
}


// Code From https://golangdocs.com/tar-gzip-in-golang
func Tar(source, target string) error {
    tarfile, err := os.OpenFile(target, os.O_CREATE|os.O_RDWR, 0600)
    if err != nil {
        return err
    }
    defer tarfile.Close()

    tarball := tar.NewWriter(tarfile)
    defer tarball.Close()

    info, err := os.Stat(source)
    if err != nil {
        return nil
    }

    var baseDir string
    if info.IsDir() {
        baseDir = filepath.Base(source)
    }

    return filepath.Walk(source,
        func(path string, info os.FileInfo, err error) error {
            if err != nil {
                return err
            }
            header, err := tar.FileInfoHeader(info, info.Name())
            if err != nil {
                return err
            }

            if baseDir != "" {
                header.Name = filepath.Join(baseDir, strings.TrimPrefix(path, source))
            }

            if err := tarball.WriteHeader(header); err != nil {
                return err
            }

            if info.IsDir() {
                return nil
            }

            file, err := os.Open(path)
            if err != nil {
                return err
            }
            defer file.Close()
            _, err = io.Copy(tarball, file)
            return err
        })
}

func Gzip(source, target string) error {
    reader, err := os.Open(source)
    if err != nil {
        return err
    }

    filename := filepath.Base(source)
    writer, err := os.Create(target)

    if err != nil {
        return err
    }
    defer writer.Close()

    archiver := gzip.NewWriter(writer)
    archiver.Name = filename
    defer archiver.Close()

    _, err = io.Copy(archiver, reader)

    return err
}

func BackupContainer(b BackupConfig, ctr container.Summary) error {
	if len(ctr.Mounts) == 0 {
		log.Printf("no mounts found for %s\n", ctr.ID)

		return nil
	}

	log.Printf("stopping container: %s\n", ctr.ID)

	b.Cli.ContainerPause(b.Context, ctr.ID, client.ContainerPauseOptions{})

	for _, mnt := range ctr.Mounts {
		if len(mnt.Source) == 0 {
			continue
		}

		var volume_name string

		if len(mnt.Name) == 0 {
			volume_name = path.Base(mnt.Source)
		} else {
			volume_name = mnt.Name
		}

		err := os.MkdirAll(fmt.Sprintf("%s/%s", b.Path, ctr.Names[0]), 0600)

		if err != nil {
			log.Fatalln(err)
		}

		if mnt.RW && mnt.Type == mount.TypeVolume {
			file_name := fmt.Sprintf("%s-%s.tar", time.Now().Format("2006-02-01"), volume_name)
			target_file := fmt.Sprintf("%s%s/%s", b.Path, ctr.Names[0], file_name)

			log.Printf("creating backup: container: %s, volume: %s, source_path: %s, dest_file: %s\n", ctr.Names[0], volume_name, mnt.Source, target_file)

			err := Tar(mnt.Source, target_file)

			if err != nil {
				log.Printf("failed to create backup: %v\n", err)
			} else {
				compressed_file := target_file + ".gz"
				file_name += ".gz"

				log.Printf("archiving backup %s with gzip", target_file)
				Gzip(target_file, compressed_file)

				log.Printf("removing uncompressed backup %s\n", target_file)
				os.Remove(target_file)
			}

			if b.S3Enable {
				compressed_file := target_file + ".gz"

				bucket_key := fmt.Sprintf("%s%s/%s", b.S3Path, ctr.Names[0], file_name)
				b.UploadFile(compressed_file, bucket_key)
			}
		}
	}

	log.Printf("starting container: %s", ctr.ID)

	_, start_err := b.Cli.ContainerUnpause(b.Context, ctr.ID, client.ContainerUnpauseOptions{})

	if start_err != nil {
		b.Cli.ContainerStart(b.Context, ctr.ID, client.ContainerStartOptions{})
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

	if bk_config.S3Enable {
		log.Println("cleaning backup path because of S3Enabled=true")
		os.RemoveAll(bk_config.Path)
	}
}
