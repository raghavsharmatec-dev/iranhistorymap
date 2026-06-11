package v1

import (
	"net/http"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/fpjwt"
)

// Register routes
func Register(e *echo.Echo) {
	var jwt = middleware.JWTWithConfig(middleware.JWTConfig{
		SigningKey: []byte(config.C.SecretKey),
		Claims:     new(user.JwtClaims),
		BeforeFunc: func(c echo.Context) {
			if fpjwt.IsValidFromRequest(config.C.SecretKey, c.Request()) {
				c.Request().Header.Set("Authorization", "Bearer x.x.x")
			}
		},
	})

	var jwtWithSkipper = middleware.JWTWithConfig(middleware.JWTConfig{
		SigningKey: []byte(config.C.SecretKey),
		Claims:     new(user.JwtClaims),
		BeforeFunc: func(c echo.Context) {
			if fpjwt.IsValidFromRequest(config.C.SecretKey, c.Request()) {
				c.Request().Header.Set("Authorization", "Bearer x.x.x")
			}
		},
		Skipper: func(c echo.Context) bool {
			return c.Request().Method == http.MethodGet
		},
	})

	v1 := e.Group("/api/v1", checkSorts)

	authGroup := v1.Group("/auth")
	authGroup.POST("/register", register)
	authGroup.POST("/login", login)
	authGroup.POST("/forget_password", forgetPassword)
	authGroup.POST("/reset_password", resetPassword, middleware.JWT([]byte(config.C.SecretKey)))

	profileGroup := v1.Group("/profiles", jwt, setUser, setFilter)
	profileGroup.GET("", getProfile)
	profileGroup.PUT("", editProfile)

	userGroup := v1.Group("/users", jwt, setUser, hasPermission("user"), setFilter)
	userGroup.GET("", listUsers)
	userGroup.GET("/:id", getUser)
	userGroup.PUT("/:id", editUser)
	userGroup.DELETE("/:id", removeUser)

	roleGroup := v1.Group("/roles", jwt, setUser, hasPermission("role"), setFilter)
	roleGroup.GET("", listRoles)
	roleGroup.POST("", addRole)
	roleGroup.GET("/:id", getRole)
	roleGroup.PUT("/:id", editRole)
	roleGroup.DELETE("/:id", removeRole)

	mediaGroup := v1.Group("/medias", jwt, setUser, hasPermission("media"), setFilter)
	mediaGroup.GET("", listMedias)
	mediaGroup.POST("", addMedia)
	mediaGroup.GET("/:id", getMedia)
	mediaGroup.DELETE("/:id", removeMedia)

	etypeGroup := v1.Group("/etypes", jwtWithSkipper, setUser, hasPermission("etype"), setFilter)
	etypeGroup.GET("", listEtypes)
	etypeGroup.POST("", addEtype)
	etypeGroup.GET("/:id", getEtype)
	etypeGroup.PUT("/:id", editEtype)
	etypeGroup.DELETE("/:id", removeEtype)

	tagGroup := v1.Group("/tags", jwtWithSkipper, setUser, hasPermission("tag"), setFilter)
	tagGroup.GET("", listTags)
	tagGroup.POST("", addTag)
	tagGroup.GET("/:id", getTag)
	tagGroup.PUT("/:id", editTag)
	tagGroup.DELETE("/:id", removeTag)

	eventGroup := v1.Group("/events", jwtWithSkipper, setUser, hasPermission("event"), setFilter)
	eventGroup.GET("", listEvents)
	eventGroup.PUT("", findAndReplace)
	eventGroup.POST("", addEvent)
	eventGroup.GET("/:id", getEvent)
	eventGroup.PUT("/:id", editEvent)
	eventGroup.DELETE("/:id", removeEvent)

	optionGroup := v1.Group("/options", jwt, setUser, hasPermission("option"), setFilter)
	optionGroup.GET("", getOption)
	optionGroup.PUT("", setOption)
	optionGroup.GET("/action", getAction)

	mailGroup := v1.Group("/mails", jwt, setUser, hasPermission("mail"), setFilter)
	mailGroup.POST("", sendMail)

	settingGroup := v1.Group("/settings", jwt, setUser, hasPermission("setting"), setFilter)
	settingGroup.GET("", getSetting)
	settingGroup.PUT("", setSetting)

	storyGroup := v1.Group("/stories", jwt, setUser, hasPermission("story"), setFilter)
	storyGroup.GET("", listStories)
	storyGroup.POST("", addStory)
	storyGroup.GET("/:id", getStory)
	storyGroup.PUT("/:id", editStory)
	storyGroup.DELETE("/:id", removeStory)

	commentGroup := v1.Group("/comments", jwtWithSkipper, setUser, hasPermission("comment"), setFilter)
	commentGroup.GET("", listComments)
	commentGroup.POST("", addComment)
	commentGroup.GET("/:id", getComment)
	commentGroup.DELETE("/:id", removeComment)

	backupGroup := v1.Group("/backups", jwt, setUser, hasPermission("backup"), setFilter)
	backupGroup.GET("", downloadBackupFile)
}
