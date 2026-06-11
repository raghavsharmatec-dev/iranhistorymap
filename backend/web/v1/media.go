package v1

import (
	"strconv"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/media"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

/**
 * @api {post} /api/v1/medias add media
 * @apiVersion 1.0.0
 * @apiName addMedia
 * @apiGroup Media
 *
 * @apiParam {File} file media file
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} media media model
 *
 * @apiError {String} error message
 */
func addMedia(c echo.Context) error {
	u := c.Get("user").(*user.User)

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	paths, err := media.UploadFile(file)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	m := &media.Media{
		OwnerID: u.ID,
		OldName: file.Filename,
		Paths:   *paths,
		Type:    file.Header.Get("Content-Type"),
		Size:    file.Size,
	}

	if err := m.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "media created successfully",
		"media":   m.Mini(),
	})
}

/**
 * @api {delete} /api/v1/medias/:id remove media
 * @apiVersion 1.0.0
 * @apiName removeMedia
 * @apiGroup Media
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func removeMedia(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Media

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	m, err := media.FindOne(filter)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	// remove document from mongodb
	if err := m.DeleteOne(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	// remove file from system
	if err := m.Paths.DeleteFile(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "media deleted successfully",
	})
}

/**
 * @api {get} /api/v1/medias/:id get media
 * @apiVersion 1.0.0
 * @apiName getMedia
 * @apiGroup Media
 *
 * @apiSuccess {Object} media media model
 *
 * @apiError {String} error message
 */
func getMedia(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Media

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	m, err := media.FindOne(filter)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"media": m.Mini(),
	})
}

/**
 * @api {get} /api/v1/medias list medias
 * @apiVersion 1.0.0
 * @apiName listMedias
 * @apiGroup Media
 *
 * @apiParam {Number} page list page
 * @apiParam {Number} limit list limit
 * @apiParam {String} sort sort list example -created,size,...
 *
 * @apiSuccess {Number} page page number
 * @apiSuccess {Number} total_count total number of results
 * @apiSuccess {Object[]} medias array of media model
 *
 * @apiError {String} error message
 */
func listMedias(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Media

	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	medias := media.Find(filter, page, limit, c.Get("sort").(bson.D)...)
	count := media.Count(filter)

	response := []bson.M{}
	for _, m := range medias {
		response = append(response, m.Mini())
	}

	return c.JSON(200, echo.Map{
		"page":        page,
		"total_count": count,
		"medias":      response,
	})
}
