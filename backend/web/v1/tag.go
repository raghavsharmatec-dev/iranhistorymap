package v1

import (
	"fmt"
	"strconv"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/tag"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/slug"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type tagForm struct {
	Parent  primitive.ObjectID `json:"parent" form:"parent"`
	Name    string             `json:"name" form:"name"`
	NameENG string             `json:"name_eng" form:"name_eng"`
}

/**
 * @api {post} /api/v1/tags add tag
 * @apiVersion 1.0.0
 * @apiName addTag
 * @apiGroup Tag
 *
 * @apiParam {String} parent parent id
 * @apiParam {String} name tag name
 * @apiParam {String} name_eng english tag name
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} tag tag model
 *
 * @apiError {String} error message
 */
func addTag(c echo.Context) error {
	form := new(tagForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	t := &tag.Tag{
		Parent:  form.Parent,
		Name:    form.Name,
		NameENG: form.NameENG,
	}

	if t.NameENG != "" {
		t.Slug = slug.Generate(t.NameENG)
	} else {
		t.Slug = slug.Generate(t.Name)
	}

	if err := t.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "tag created successfully",
		"tag":     t.Mini(),
	})
}

/**
 * @api {put} /api/v1/tags/:id edit tag
 * @apiVersion 1.0.0
 * @apiName editTag
 * @apiGroup Tag
 *
 * @apiParam {String} parent parent id
 * @apiParam {String} name tag name
 * @apiParam {String} name_eng english tag name
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} tag tag model
 *
 * @apiError {String} error message
 */
func editTag(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	t, err := tag.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	form := new(tagForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	t.Parent = form.Parent
	t.Name = form.Name
	t.NameENG = form.NameENG

	if t.NameENG != "" {
		t.Slug = slug.Generate(t.NameENG)
	} else {
		t.Slug = slug.Generate(t.Name)
	}

	if err := t.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "tag updated successfully",
		"tag":     t.Mini(),
	})
}

/**
 * @api {delete} /api/v1/tags/:id remove tag
 * @apiVersion 1.0.0
 * @apiName removeTag
 * @apiGroup Tag
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func removeTag(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	t, err := tag.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := t.DeleteOne(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "tag deleted successfully",
	})
}

/**
 * @api {get} /api/v1/tags/:id get tag
 * @apiVersion 1.0.0
 * @apiName getTag
 * @apiGroup Tag
 *
 * @apiSuccess {Object} tag tag model
 *
 * @apiError {String} error message
 */
func getTag(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	t, err := tag.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"tag": t.Mini(),
	})
}

/**
 * @api {get} /api/v1/tags list tags
 * @apiVersion 1.0.0
 * @apiName listTags
 * @apiGroup Tag
 *
 * @apiParam {String} q query search
 * @apiParam {Number} page list page
 * @apiParam {Number} limit list limit
 * @apiParam {String} sort sort list example -created,name,...
 *
 * @apiSuccess {Number} page page number
 * @apiSuccess {Number} total_count total number of results
 * @apiSuccess {Object[]} tags array of tag model
 *
 * @apiError {String} error message
 */
func listTags(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	filter := bson.M{}
	if q := c.QueryParam("q"); q != "" {
		filter["$text"] = bson.M{"$search": fmt.Sprintf("\"%v\"", q)}
	}

	tags := tag.Find(filter, page, limit, c.Get("sort").(bson.D)...)
	count := tag.Count(filter)

	response := []bson.M{}
	for _, r := range tags {
		response = append(response, r.Mini())
	}

	return c.JSON(200, echo.Map{
		"page":        page,
		"total_count": count,
		"tags":        response,
	})
}
