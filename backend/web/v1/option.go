package v1

import (
	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/option"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
)

type optionForm struct {
	Title       string `json:"title" form:"title"`
	Description string `json:"description" form:"description"`
}

/**
 * @api {put} /api/v1/options set option
 * @apiVersion 1.0.0
 * @apiName setOption
 * @apiGroup Option
 *
 * @apiParam {String} title title
 * @apiParam {String} description description
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} option option model
 *
 * @apiError {String} error message
 */
func setOption(c echo.Context) error {
	form := new(optionForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	o, err := option.FindOne()
	if err != nil {
		o = new(option.Option)
	}

	o.Title = form.Title
	o.Description = form.Description

	if err := o.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "option updated successfully",
		"option":  o.Mini(),
	})
}

/**
 * @api {get} /api/v1/options get option
 * @apiVersion 1.0.0
 * @apiName getOption
 * @apiGroup Option
 *
 * @apiSuccess {Object} option option model
 *
 * @apiError {String} error message
 */
func getOption(c echo.Context) error {
	o, err := option.FindOne()
	if err != nil {
		o = new(option.Option)
	}

	return c.JSON(200, echo.Map{
		"option": o.Mini(),
	})
}

/**
 * @api {get} /api/v1/options/action get action list
 * @apiVersion 1.0.0
 * @apiName getAction
 * @apiGroup Option
 *
 * @apiSuccess {Object} option option model
 *
 * @apiError {String} error message
 */
func getAction(c echo.Context) error {
	return c.JSON(200, echo.Map{
		"actions": user.ActionList,
	})
}
