# Docker-Backup
Simple go program to backup docker volumes using a list of containers

## Backup Tree:
Date time formats are in ISO (8096) format: (yyyy-mm-dd)
```
`-- backup_folder
    |-- postgresql-1
    |   |-- database-2026-06-13.tar.xz
    |   |-- database-2026-06-15.tar.xz
    |   `-- database-2026-06-16.tar.xz
    |-- dashboard-db
    |   |-- database-2026-06-13.tar.xz
    |   |-- database-2026-06-15.tar.xz
    |   `-- database-2026-06-16.tar.xz
    `-- generic-container
        |-- generic_container-data-2026-06-15.tar.xz
        |-- generic_container-data-2026-06-16.tar.xz
        |-- generic_container-ssl-2026-06-15.tar.xz
        `-- generic_container-ssl-2026-06-16.tar.xz
```
## Install
---
### Debian:

``` bash
wget <LATEST_GITLAB_RELEASE>.deb
sudo dkpg -i <LATEST_GITLAB_RELEASE>.deb
# or
sudo apt install -f ./<LATEST_GITLAB_RELEASE>.deb
```

## Usage
Only run as root user with `sudo` or through systemd timer
### Building
```bash
go build .
```

### Running
```bash
docker-backup <config_file>
```

### Variables
```bash
CONTAINER_LIST="CONTAINER_A CONTAINER_B CONTAINER_C"
BACKUP_PATH="<BACKUP_PATH>"

S3_ENABLED="<true|false>"
```

#### S3 Upload
Uploads backup files to S3 and clears backup files afterword.

Only needed when `S3_ENABLED=true`
``` bash
S3_BUCKET="<BUCKET_NAME>"
S3_PATH="<UPLOAD PATH PREFIX>"
S3_KEY="<Access Key>"
S3_SECRET_KEY="<Secret Key>"
S3_REGION="<us-east-1>" # S3 Region
S3_ENDPOINT="<http://example:3900>" # IP or FQDN
```
#### Systemd
Create `/etc/docker-backup/production.conf` file containing variables
#### Enable Timer
```bash
systemctl enable docker-backup@production.timer
```


