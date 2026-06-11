package v1

import (
	"errors"

	"github.com/jeyem/passwd"
	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
)

type profileForm struct {
	Firstname      string `json:"firstname" form:"firstname"`
	Lastname       string `json:"lastname" form:"lastname"`
	Password       string `json:"password" form:"password"`
	RepeatPassword string `json:"repeat_password" form:"repeat_password" validate:"required"`
	Thumbnail      string `json:"thumbnail" form:"thumbnail"`
}

/**
 * @api {get} /api/v1/profiles get current user
 * @apiVersion 1.0.0
 * @apiName getProfile
 * @apiGroup Profile
 *
 * @apiSuccess {Object} user user object
 *
 * @apiError {String} error api error message
 */
func getProfile(c echo.Context) error {
	u := c.Get("user").(*user.User)

	return c.JSON(200, echo.Map{
		"user": u.Mini(),
	})
}

/**
 * @api {put} /api/v1/profiles edit current user
 * @apiVersion 1.0.0
 * @apiName editProfile
 * @apiGroup Profile
 *
 * @apiParam {String} firstname first name
 * @apiParam {String} lastname last name
 * @apiParam {String} password password
 * @apiParam {String} thumbnail thumbnail
 *
 * @apiSuccess {String} message success message.
 * @apiSuccess {Object} user user model
 *
 * @apiError {String} error api error message
 */
func editProfile(c echo.Context) error {
	id := c.Get("user").(*user.User).ID

	u, err := user.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	form := new(profileForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if form.Password != form.RepeatPassword {
		return c.JSON(400, echo.Map{"error": errors.New("password not equal with repeat password").Error()})
	}

	u.Firstname = form.Firstname
	u.Lastname = form.Lastname
	u.Thumbnail = form.Thumbnail

	if form.Password != "" {
		u.Password = passwd.Make(form.Password)
	}

	if err := u.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "user updated successfully",
		"user":    u.Mini(),
	})
}
