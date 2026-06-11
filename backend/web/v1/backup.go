package v1

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/mongobackup"
)

/**
 * @api {get} /api/v1/backups download backup file
 * @apiVersion 1.0.0
 * @apiName downloadBackupFile
 * @apiGroup Backup
 *
 * @apiSuccess {File} file backup file
 *
 * @apiError {String} error message
 */

func downloadBackupFile(ctx echo.Context) error {
	path, err := mongobackup.Backup(config.C.Mongo.DB)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	f, err := os.Open(path)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	filename := filepath.Base(f.Name())

	ctx.Response().Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%v", filename))
	return ctx.Stream(http.StatusOK, "application/gzip", f)
}
