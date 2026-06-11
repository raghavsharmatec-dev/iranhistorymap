package initial

import (
	"errors"
	"time"

	"github.com/jeyem/passwd"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/etype"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/event"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/role"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/tag"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
)

// Init app
func Init(resetUser bool) error {
	if resetUser {
		// drop users collection
		user.Drop()

		// drop roles collection
		role.Drop()

		// create role
		r := &role.Role{
			Name:    "Admin",
			Slug:    "admin",
			Super:   true,
			Actions: []string{},
			Created: time.Now(),
		}

		if err := r.Insert(); err != nil {
			return errors.New("don't create role")
		}

		// create user
		u := &user.User{
			RoleID:    r.ID,
			Firstname: "admin",
			Email:     "admin@admin.com",
			Password:  passwd.Make("admin"),
			Created:   time.Now(),
		}

		if err := u.Save(); err != nil {
			return errors.New("don't create user")
		}
	}

	// create index for event type searching
	etype.SetIndex(bson.M{
		"name":     "text",
		"name_eng": "text",
	}, false)

	// create index for event searching
	event.SetIndex(bson.M{
		"title":     "text",
		"title_eng": "text",
	}, false)

	// create index for role searching
	role.SetIndex(bson.M{
		"name": "text",
	}, false)

	// create index for tag searching
	tag.SetIndex(bson.M{
		"name":     "text",
		"name_eng": "text",
	}, false)

	// create index for user searching
	user.SetIndex(bson.M{
		"firstname": "text",
		"lastname":  "text",
	}, false)

	// set unique for email user field
	user.SetIndex(bson.M{
		"email": 1,
	}, true)

	return nil
}
