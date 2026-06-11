package v1

import (
	"net/http"
	"strings"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
)

type accessFilter struct {
	User    bson.M
	Media   bson.M
	Event   bson.M
	Story   bson.M
	Comment bson.M
}

func setUser(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		token := user.GetToken(c.Request())
		u, err := user.LoadByToken(token)
		if err != nil {
			u = &user.User{}
		}

		c.Set("user", u)
		return next(c)
	}
}

func checkSorts(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		sorts := strings.Split(c.QueryParam("sort"), ",")
		sort := bson.D{}
		for _, s := range sorts {
			if s == "" {
				continue
			}

			value := 1
			if strings.Contains(s, "-") {
				value = -1
			}

			key := strings.Trim(s, "-")
			sort = append(sort, bson.E{Key: key, Value: value})
		}

		c.Set("sort", sort)
		return next(c)
	}
}

func hasPermission(entity string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			u := c.Get("user").(*user.User)

			if u.ID.IsZero() && c.Request().Method == http.MethodGet {
				return next(c)
			}

			method := strings.ToLower(c.Request().Method)
			action := entity + "." + method

			if !u.HasAccess(action) {
				return c.JSON(403, echo.Map{"error": "don't have permission"})
			}

			return next(c)
		}
	}
}

func setFilter(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) (err error) {
		userFilter := bson.M{}
		mediaFilter := bson.M{}
		eventFilter := bson.M{}
		storyFilter := bson.M{}
		commentFilter := bson.M{}

		if u, isGuest := user.GetUserFromContext(c); !u.HasAdmin() && !isGuest {
			userFilter["_id"] = u.ID

			mediaFilter["_owner_id"] = u.ID

			eventFilter["_owner_id"] = u.ID

			storyFilter["_owner_id"] = u.ID

			commentFilter["_owner_id"] = u.ID
		}

		c.Set("access_filter", accessFilter{
			User:    userFilter,
			Media:   mediaFilter,
			Event:   eventFilter,
			Story:   storyFilter,
			Comment: commentFilter,
		})

		return next(c)
	}
}
