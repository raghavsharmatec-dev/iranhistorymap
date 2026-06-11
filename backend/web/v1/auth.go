package v1

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jeyem/passwd"
	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/fpjwt"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/gmail"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/setting"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type registerForm struct {
	Firstname      string `json:"firstname" form:"firstname"`
	Lastname       string `json:"lastname" form:"lastname"`
	Description    string `json:"description" form:"description"`
	Email          string `json:"email" form:"email" validate:"required,email"`
	Password       string `json:"password" form:"password" validate:"required"`
	RepeatPassword string `json:"repeat_password" form:"repeat_password" validate:"required"`
}

type loginForm struct {
	Email    string `json:"email" form:"email" validate:"required,email"`
	Password string `json:"password" form:"password" validate:"required"`
}

type forgetPasswordForm struct {
	Email string `json:"email" form:"email" validate:"required,email"`
}

type resetPasswordForm struct {
	Password       string `json:"password" form:"password" validate:"required"`
	RepeatPassword string `json:"repeat_password" form:"repeat_password" validate:"required"`
}

/**
 * @api {post} /api/v1/auth/register register user
 * @apiVersion 1.0.0
 * @apiName register
 * @apiGroup Auth
 *
 * @apiParam {String} firstname first name
 * @apiParam {String} lastname last name
 * @apiParam {String} email email address
 * @apiParam {String} password password
 * @apiParam {String} repeat_password repeat password
 *
 * @apiSuccess {String} message message
 * @apiSuccess {String} token user token
 * @apiSuccess {Object} user user model
 *
 * @apiError {String} error message
 */
func register(c echo.Context) error {
	form := new(registerForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := c.Validate(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if _, err := user.FindOne(bson.M{"email": strings.ToLower(form.Email)}); err == nil {
		return c.JSON(400, echo.Map{"error": "email already exists"})
	}

	if form.Password != form.RepeatPassword {
		return c.JSON(400, echo.Map{"error": errors.New("password not equal with repeat password").Error()})
	}

	s, _ := setting.Getter()

	u := &user.User{
		Firstname:   form.Firstname,
		Lastname:    form.Lastname,
		Description: form.Description,
		Email:       strings.ToLower(form.Email),
		Password:    passwd.Make(form.Password),
		RoleID:      s.DefaultRole,
	}

	if err := u.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	t, err := u.CreateToken()
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	g := gmail.New(config.C.Gmail.Email, config.C.Gmail.Password)
	go g.Send(form.Email, config.C.RegisterEmail.Subject, config.C.RegisterEmail.Message)

	return c.JSON(200, echo.Map{
		"message": "successfully registered",
		"token":   t,
		"user":    u.Mini(),
	})
}

/**
 * @api {post} /api/v1/auth/login login user
 * @apiVersion 1.0.0
 * @apiName login
 * @apiGroup Auth
 *
 * @apiParam {String} email email address
 * @apiParam {String} password password
 *
 * @apiSuccess {String} message message
 * @apiSuccess {String} token user token
 * @apiSuccess {Object} user user model
 *
 * @apiError {String} error message
 */
func login(c echo.Context) error {
	form := new(loginForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := c.Validate(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	u, err := user.AuthByEmail(strings.ToLower(form.Email), form.Password)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	t, err := u.CreateToken()
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "successfully login",
		"token":   t,
		"user":    u.Mini(),
	})
}

/**
 * @api {post} /api/v1/auth/forget_password forget password
 * @apiVersion 1.0.0
 * @apiName forgetPassword
 * @apiGroup Auth
 *
 * @apiParam {String} email email address
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func forgetPassword(c echo.Context) error {
	form := new(forgetPasswordForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := c.Validate(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	u, err := user.FindOne(bson.M{"email": strings.ToLower(form.Email)})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	token, err := fpjwt.CreateToken(config.C.SecretKey, u.ID.Hex())
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	URL := fmt.Sprintf("%v://panel.%v/auth/reset-password?token=%v", c.Scheme(), c.Request().Host, token)
	message := "جهت تغییر رمز کاربری بر روی لینک زیر کلیک کنید.\r\n" + URL

	// init config for gmail
	g := gmail.New(config.C.Gmail.Email, config.C.Gmail.Password)

	if err := g.Send(form.Email, "Reset Password", message); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "email sent successfully",
	})
}

/**
 * @api {post} /api/v1/auth/reset_password reset password
 * @apiVersion 1.0.0
 * @apiName resetPassword
 * @apiGroup Auth
 *
 * @apiParam {String} password password
 * @apiParam {String} repeat_password repeat password
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func resetPassword(c echo.Context) error {
	form := new(resetPasswordForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := c.Validate(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if form.Password != form.RepeatPassword {
		return c.JSON(400, echo.Map{"error": errors.New("password not equal with repeat password").Error()})
	}

	token := fpjwt.GetTokenFromRequest(c.Request())

	jwtID, err := fpjwt.GetID(config.C.SecretKey, token)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	id, err := primitive.ObjectIDFromHex(jwtID)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	u, err := user.FindOne(bson.M{"_id": id})
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	u.Password = passwd.Make(form.Password)

	if err := u.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "password reset successfully",
	})
}
