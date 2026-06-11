package v1

import (
	"fmt"
	"strconv"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/etype"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type etypeForm struct {
	Parent              primitive.ObjectID `json:"parent" form:"parent"`
	Name                string             `json:"name" form:"name"`
	NameENG             string             `json:"name_eng" form:"name_eng"`
	Description         string             `json:"description" form:"description"`
	DescriptionENG      string             `json:"description_eng" form:"description_eng"`
	Icon                string             `json:"icon" form:"icon"`
	BackgroundColor     string             `json:"background_color" form:"background_color"`
	TextColor           string             `json:"text_color" form:"text_color"`
	IconDark            string             `json:"icon_dark" form:"icon_dark"`
	BackgroundColorDark string             `json:"background_color_dark" form:"background_color_dark"`
	TextColorDark       string             `json:"text_color_dark" form:"text_color_dark"`
}

/**
 * @api {post} /api/v1/etypes add event type
 * @apiVersion 1.0.0
 * @apiName addEtype
 * @apiGroup Type
 *
 * @apiParam {String} parent parent id
 * @apiParam {String} name event type name
 * @apiParam {String} name_eng event type english name
 * @apiParam {String} description description
 * @apiParam {String} description_eng english description
 * @apiParam {String} icon icon
 * @apiParam {String} background_color background color
 * @apiParam {String} text_color text color
 * @apiParam {String} icon_dark icon dark
 * @apiParam {String} background_color_dark background color dark
 * @apiParam {String} text_color_dark text color dark
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} etype etype model
 *
 * @apiError {String} error message
 */
func addEtype(c echo.Context) error {
	form := new(etypeForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	e := &etype.Etype{
		Parent:              form.Parent,
		Name:                form.Name,
		NameENG:             form.NameENG,
		Description:         form.Description,
		DescriptionENG:      form.DescriptionENG,
		Icon:                form.Icon,
		BackgroundColor:     form.BackgroundColor,
		TextColor:           form.TextColor,
		IconDark:            form.IconDark,
		BackgroundColorDark: form.BackgroundColorDark,
		TextColorDark:       form.TextColorDark,
	}

	if err := e.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "event type created successfully",
		"etype":   e.Mini(),
	})
}

/**
 * @api {put} /api/v1/etypes/:id edit event type
 * @apiVersion 1.0.0
 * @apiName editEtype
 * @apiGroup Type
 *
 * @apiParam {String} parent parent id
 * @apiParam {String} name event type name
 * @apiParam {String} name_eng event type english name
 * @apiParam {String} description description
 * @apiParam {String} description_eng english description
 * @apiParam {String} icon icon
 * @apiParam {String} background_color background color
 * @apiParam {String} text_color text color
 * @apiParam {String} icon_dark icon dark
 * @apiParam {String} background_color_dark background color dark
 * @apiParam {String} text_color_dark text color dark
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} etype etype model
 *
 * @apiError {String} error message
 */
func editEtype(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	e, err := etype.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	form := new(etypeForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	e.Parent = form.Parent
	e.Name = form.Name
	e.NameENG = form.NameENG
	e.Description = form.Description
	e.DescriptionENG = form.DescriptionENG
	e.Icon = form.Icon
	e.BackgroundColor = form.BackgroundColor
	e.TextColor = form.TextColor
	e.IconDark = form.IconDark
	e.BackgroundColorDark = form.BackgroundColorDark
	e.TextColorDark = form.TextColorDark

	if err := e.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "etype updated successfully",
		"etype":   e.Mini(),
	})
}

/**
 * @api {delete} /api/v1/etypes/:id remove event types
 * @apiVersion 1.0.0
 * @apiName removeEtype
 * @apiGroup Type
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func removeEtype(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	e, err := etype.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := e.DeleteOne(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "event type deleted successfully",
	})
}

/**
 * @api {get} /api/v1/etypes/:id get event type
 * @apiVersion 1.0.0
 * @apiName getEtype
 * @apiGroup Type
 *
 * @apiSuccess {Object} etype etype model
 *
 * @apiError {String} error message
 */
func getEtype(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	e, err := etype.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"etype": e.Mini(),
	})
}

/**
 * @api {get} /api/v1/etypes list event types
 * @apiVersion 1.0.0
 * @apiName listEtypes
 * @apiGroup Type
 *
 * @apiParam {String} q query search
 * @apiParam {Number} page list page
 * @apiParam {Number} limit list limit
 * @apiParam {String} sort sort list example -created,name,...
 *
 * @apiSuccess {Number} page page number
 * @apiSuccess {Number} total_count total number of results
 * @apiSuccess {Object[]} etypes array of etype model
 *
 * @apiError {String} error message
 */
func listEtypes(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	filter := bson.M{}
	if q := c.QueryParam("q"); q != "" {
		filter["$text"] = bson.M{"$search": fmt.Sprintf("\"%v\"", q)}
	}

	etypes := etype.Find(filter, page, limit, c.Get("sort").(bson.D)...)
	count := etype.Count(filter)

	response := []bson.M{}
	for _, e := range etypes {
		response = append(response, e.Mini())
	}

	return c.JSON(200, echo.Map{
		"page":        page,
		"total_count": count,
		"etypes":      response,
	})
}
