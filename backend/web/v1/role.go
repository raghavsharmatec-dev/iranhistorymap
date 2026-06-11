package v1

import (
	"fmt"
	"strconv"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/role"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/slug"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type roleForm struct {
	Name    string   `json:"name" form:"name"`
	Super   bool     `json:"super" form:"super"`
	Actions []string `json:"actions" form:"actions"`
}

/**
 * @api {post} /api/v1/roles add role
 * @apiVersion 1.0.0
 * @apiName addRole
 * @apiGroup Role
 *
 * @apiParam {String} name role name
 * @apiParam {Boolean} super super admin
 * @apiParam {String[]} actions array of action
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} role role model
 *
 * @apiError {String} error message
 */
func addRole(c echo.Context) error {
	form := new(roleForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	r := &role.Role{
		Name:    form.Name,
		Slug:    slug.Generate(form.Name),
		Super:   form.Super,
		Actions: form.Actions,
	}

	if err := r.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "role created successfully",
		"role":    r.Mini(),
	})
}

/**
 * @api {put} /api/v1/roles/:id edit role
 * @apiVersion 1.0.0
 * @apiName editRole
 * @apiGroup Role
 *
 * @apiParam {String} name role name
 * @apiParam {Boolean} super super admin
 * @apiParam {String[]} actions array of action
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} role role model
 *
 * @apiError {String} error message
 */
func editRole(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	r, err := role.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	form := new(roleForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	r.Name = form.Name
	r.Slug = slug.Generate(form.Name)
	r.Super = form.Super
	r.Actions = form.Actions

	if err := r.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "role updated successfully",
		"role":    r.Mini(),
	})
}

/**
 * @api {delete} /api/v1/roles/:id remove role
 * @apiVersion 1.0.0
 * @apiName removeRole
 * @apiGroup Role
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func removeRole(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	r, err := role.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := r.DeleteOne(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "role deleted successfully",
	})
}

/**
 * @api {get} /api/v1/roles/:id get role
 * @apiVersion 1.0.0
 * @apiName getRole
 * @apiGroup Role
 *
 * @apiSuccess {Object} role role model
 *
 * @apiError {String} error message
 */
func getRole(c echo.Context) error {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	r, err := role.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"role": r.Mini(),
	})
}

/**
 * @api {get} /api/v1/roles list roles
 * @apiVersion 1.0.0
 * @apiName listRoles
 * @apiGroup Role
 *
 * @apiParam {String} q query search
 * @apiParam {Number} page list page
 * @apiParam {Number} limit list limit
 * @apiParam {String} sort sort list example -created,name,...
 *
 * @apiSuccess {Number} page page number
 * @apiSuccess {Number} total_count total number of results
 * @apiSuccess {Object[]} roles array of role model
 *
 * @apiError {String} error message
 */
func listRoles(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	filter := bson.M{}
	if q := c.QueryParam("q"); q != "" {
		filter["$text"] = bson.M{"$search": fmt.Sprintf("\"%v\"", q)}
	}

	roles := role.Find(filter, page, limit, c.Get("sort").(bson.D)...)
	count := role.Count(filter)

	response := []bson.M{}
	for _, r := range roles {
		response = append(response, r.Mini())
	}

	return c.JSON(200, echo.Map{
		"page":        page,
		"total_count": count,
		"roles":       response,
	})
}
