package v1

import (
	"fmt"
	"strconv"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type userForm struct {
	RoleID    primitive.ObjectID `json:"role_id" form:"role_id"`
	Firstname string             `json:"firstname" form:"firstname"`
	Lastname  string             `json:"lastname" form:"lastname"`
	Email     string             `json:"email" form:"email"`
	Thumbnail string             `json:"thumbnail" form:"thumbnail"`
}

/**
 * @api {put} /api/v1/users/:id edit user
 * @apiVersion 1.0.0
 * @apiName editUser
 * @apiGroup User
 *
 * @apiParam {String} role_id role id
 * @apiParam {String} firstname first name
 * @apiParam {String} lastname last name
 * @apiParam {String} email email
 * @apiParam {String} thumbnail thumbnail
 *
 * @apiSuccess {String} message success message.
 * @apiSuccess {Object} user user model
 *
 * @apiError {String} error api error message
 */
func editUser(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).User

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	u, err := user.FindOne(filter)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	form := new(userForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	u.RoleID = form.RoleID
	u.Firstname = form.Firstname
	u.Lastname = form.Lastname
	u.Email = form.Email
	u.Thumbnail = form.Thumbnail

	if err := u.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "user updated successfully",
		"user":    u.Mini(),
	})
}

/**
 * @api {delete} /api/v1/users/:id remove user
 * @apiVersion 1.0.0
 * @apiName removeUser
 * @apiGroup User
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func removeUser(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).User

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	u, err := user.FindOne(filter)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := u.DeleteOne(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "user deleted successfully",
	})
}

/**
 * @api {get} /api/v1/users/:id get user
 * @apiVersion 1.0.0
 * @apiName getUser
 * @apiGroup User
 *
 * @apiSuccess {Object} user user model
 *
 * @apiError {String} error message
 */
func getUser(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).User

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	u, err := user.FindOne(filter)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"user": u.Mini(),
	})
}

/**
 * @api {get} /api/v1/users list users
 * @apiVersion 1.0.0
 * @apiName listUsers
 * @apiGroup User
 *
 * @apiParam {String} q query search
 * @apiParam {String} role role objectID
 * @apiParam {Number} page list page
 * @apiParam {Number} limit list limit
 * @apiParam {String} sort sort list example -created,title,...
 *
 * @apiSuccess {Number} page page number
 * @apiSuccess {Number} total_count total number of results
 * @apiSuccess {Object[]} users array of user model
 *
 * @apiError {String} error message
 */
func listUsers(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).User

	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	if q := c.QueryParam("q"); q != "" {
		filter["$text"] = bson.M{"$search": fmt.Sprintf("\"%v\"", q)}
	}

	if roleID, _ := primitive.ObjectIDFromHex(c.QueryParam("role")); !roleID.IsZero() {
		filter["_role_id"] = roleID
	}

	users := user.Find(filter, page, limit, c.Get("sort").(bson.D)...)
	count := user.Count(filter)

	response := []bson.M{}
	for _, u := range users {
		response = append(response, u.Mini())
	}

	return c.JSON(200, echo.Map{
		"page":        page,
		"total_count": count,
		"users":       response,
	})
}
