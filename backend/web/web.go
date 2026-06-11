package web

import (
	"github.com/go-playground/validator"
	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	v1 "gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/web/v1"
)

type customValidator struct {
	validator *validator.Validate
}

// Validate forms
func (cv *customValidator) Validate(i interface{}) error {
	return cv.validator.Struct(i)
}

// Start webservice
func Start() {
	engine := echo.New()
	engine.Validator = &customValidator{validator: validator.New()}
	engine.Use(middleware.Logger(), middleware.CORS())

	engine.Static("/assets", "./assets")
	engine.Static("/docs", config.C.DocsPath)

	v1.Register(engine)

	engine.Start(":8081")
}
