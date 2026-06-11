package user

import (
	"net/http"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/role"
	"go.mongodb.org/mongo-driver/bson"
)

// ActionList list of actions
var ActionList = []string{
	"user.get",
	"user.put",
	"user.delete",
	"role.get",
	"role.post",
	"role.put",
	"role.delete",
	"media.get",
	"media.post",
	"media.put",
	"etype.get",
	"etype.post",
	"etype.put",
	"etype.delete",
	"tag.get",
	"tag.post",
	"tag.put",
	"tag.delete",
	"event.get",
	"event.post",
	"event.put",
	"event.delete",
	"option.get",
	"option.put",
	"mail.post",
	"setting.get",
	"setting.put",
	"story.get",
	"story.post",
	"story.put",
	"story.delete",
	"comment.get",
	"comment.post",
	"comment.delete",
	"backup.get",
}

// HasAccess user has access
func (u *User) HasAccess(action string) bool {
	if u.HasAdmin() {
		return true
	}

	r, err := role.FindOne(bson.M{"_id": u.RoleID})
	if err != nil {
		return false
	}

	access := false
	for _, a := range r.Actions {
		if a == action {
			access = true
			break
		}
	}

	return access
}

// HasAdmin check user for has admin
func (u *User) HasAdmin() bool {
	if u == nil {
		return false
	}

	r, err := role.FindOne(bson.M{"_id": u.RoleID})
	if err != nil {
		return false
	}

	return r.Super
}

// GetUserFromContext Get user from echo context and check guest user or not
func GetUserFromContext(c echo.Context) (*User, bool) {
	u := c.Get("user").(*User)

	if u.ID.IsZero() && c.Request().Method == http.MethodGet {
		return nil, true
	}

	return u, false
}
