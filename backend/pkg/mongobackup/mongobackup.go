package mongobackup

import (
	"fmt"
	"os/exec"
	"time"

	"github.com/jasonlvhit/gocron"
)

// Start mongo auto backup
func Start(interval uint64, database string) {
	gocron.Every(interval).Day().Do(Backup, database)
	<-gocron.Start()
}

// Backup from mongodb
func Backup(database string) (string, error) {
	path := fmt.Sprintf("backup/%v.gz", time.Now().Format("2006-01-02"))
	db := fmt.Sprintf("--db=%v", database)
	archive := fmt.Sprintf("--archive=%v", path)

	cmd := exec.Command("mongodump", db, "--gzip", archive)

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return path, nil
}
