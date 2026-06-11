package v1

import (
	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/gmail"
)

type mailForm struct {
	To      string `json:"to" form:"to"`
	Subject string `json:"subject" form:"subject"`
	Message string `json:"message" form:"message"`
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
func sendMail(c echo.Context) error {
	form := new(mailForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	g := gmail.New(config.C.Gmail.Email, config.C.Gmail.Password)

	if err := g.Send(form.To, form.Subject, form.Message); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "email sent successfully",
	})
}
