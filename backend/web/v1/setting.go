package v1

import (
	"net/http"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/setting"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type settingForm struct {
	Title          string             `json:"title" form:"title"`
	Description    string             `json:"description" form:"description"`
	Logo           string             `json:"logo" form:"logo"`
	WelcomeMessage string             `json:"welcome_message" form:"welcome_message"`
	EmailMessage   string             `json:"email_message" form:"email_message"`
	DefaultRole    primitive.ObjectID `json:"default_role" form:"default_role"`
}

/**
 * @api {get} /api/v1/settings get setting
 * @apiVersion 1.0.0
 * @apiName getSetting
 * @apiGroup Setting
 *
 * @apiSuccess {Object} setting setting model
 *
 * @apiError {String} error message
 */
func getSetting(c echo.Context) error {
	s, err := setting.Getter()
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"setting": s,
	})
}

/**
 * @api {put} /api/v1/settings set setting
 * @apiVersion 1.0.0
 * @apiName setSetting
 * @apiGroup Setting
 *
 * @apiSuccess {Object} setting setting model
 *
 * @apiError {String} error message
 */
func setSetting(c echo.Context) error {
	form := new(settingForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	s := &setting.Setting{
		Title:          form.Title,
		Description:    form.Description,
		Logo:           form.Logo,
		WelcomeMessage: form.WelcomeMessage,
		EmailMessage:   form.EmailMessage,
		DefaultRole:    form.DefaultRole,
	}

	if err := s.Setter(); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"setting": s,
	})
}
