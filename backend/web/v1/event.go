package v1

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/event"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/cedate"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type eventForm struct {
	Title      string               `json:"title" form:"title"`
	TitleENG   string               `json:"title_eng" form:"title_eng"`
	Content    string               `json:"content" form:"content"`
	ContentENG string               `json:"content_eng" form:"content_eng"`
	StartDate  string               `json:"start_date" form:"start_date"`
	EndDate    string               `json:"end_date" form:"end_date"`
	TypeID     primitive.ObjectID   `json:"type_id" form:"type_id"`
	Exactitude string               `json:"exactitude" form:"exactitude"`
	Color      string               `json:"color" form:"color"`
	Zoom       string               `json:"zoom" form:"zoom"`
	Iranica    string               `json:"iranica" form:"iranica"`
	Wikipedia  string               `json:"wikipedia" form:"wikipedia"`
	TagIDs     []primitive.ObjectID `json:"tag_ids" form:"tag_ids"`
	Draft      bool                 `json:"draft" form:"draft"`
	Map        string               `json:"map" form:"map"`
	Thumbnails []string             `json:"thumbnails" form:"thumbnails"`
}

type findAndReplaceForm struct {
	StartDate string `json:"start_date" form:"start_date"`
	EndDate   string `json:"end_date" form:"end_date"`
	Find      string `json:"find" form:"find"`
	Replace   string `json:"replace" form:"replace"`
}

/**
 * @api {post} /api/v1/events add event
 * @apiVersion 1.0.0
 * @apiName addEvent
 * @apiGroup Event
 *
 * @apiParam {String} title event title
 * @apiParam {String} title_eng english event title
 * @apiParam {String} content event content
 * @apiParam {String} content_eng english event content
 * @apiParam {String} start_date start date (e.g. 2006.01.01 or -1200-01.01)
 * @apiParam {String} end_date end date (e.g. 2006.01.01 or -1200-01.01)
 * @apiParam {String} type_id type object id
 * @apiParam {String} exactitude exactitude
 * @apiParam {String} color color
 * @apiParam {String} zoom zoom
 * @apiParam {String} iranica iranica
 * @apiParam {String} wikipedia wikipedia
 * @apiParam {String[]} tag_ids array of tag object id
 * @apiParam {Boolean} draft draft
 * @apiParam {String} map map image url
 * @apiParam {String[]} thumbnails thumbnails
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} event event model
 *
 * @apiError {String} error message
 */
func addEvent(c echo.Context) error {
	u := c.Get("user").(*user.User)

	form := new(eventForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	startDate, err := cedate.Parse(form.StartDate)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	endDate, err := cedate.Parse(form.EndDate)
	if err != nil {
		if form.EndDate == "" {
			endDate = startDate
		} else {
			return c.JSON(400, echo.Map{"error": err.Error()})
		}
	}

	e := &event.Event{
		OwnerID:    u.ID,
		Title:      form.Title,
		TitleENG:   form.TitleENG,
		Content:    form.Content,
		ContentENG: form.ContentENG,
		StartDate:  startDate,
		EndDate:    endDate,
		TypeID:     form.TypeID,
		Exactitude: form.Exactitude,
		Color:      form.Color,
		Zoom:       form.Zoom,
		Iranica:    form.Iranica,
		Wikipedia:  form.Wikipedia,
		TagIDs:     form.TagIDs,
		Draft:      false,
		Map:        form.Map,
		Thumbnails: form.Thumbnails,
	}

	if u.HasAdmin() {
		e.Draft = form.Draft
	}

	if err := e.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "event created successfully",
		"event":   e.Mini(),
	})
}

/**
 * @api {put} /api/v1/events/:id edit event
 * @apiVersion 1.0.0
 * @apiName editEvent
 * @apiGroup Event
 *
 * @apiParam {String} title event title
 * @apiParam {String} title_eng english event title
 * @apiParam {String} content event content
 * @apiParam {String} content_eng english event content
 * @apiParam {String} start_date start date (e.g. 2006.01.01 or -1200-01.01)
 * @apiParam {String} end_date end date (e.g. 2006.01.01 or -1200-01.01)
 * @apiParam {String} type_id type object id
 * @apiParam {String} exactitude exactitude
 * @apiParam {String} color color
 * @apiParam {String} zoom zoom
 * @apiParam {String} iranica iranica
 * @apiParam {String} wikipedia wikipedia
 * @apiParam {String[]} tag_ids array of tag object id
 * @apiParam {Boolean} draft draft
 * @apiParam {String} map map image url
 * @apiParam {String[]} thumbnails thumbnails
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} event event model
 *
 * @apiError {String} error message
 */
func editEvent(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Event

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	e, err := event.FindOne(filter)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	form := new(eventForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	startDate, err := cedate.Parse(form.StartDate)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	endDate, err := cedate.Parse(form.EndDate)
	if err != nil {
		if form.EndDate == "" {
			endDate = startDate
		} else {
			return c.JSON(400, echo.Map{"error": err.Error()})
		}
	}

	e.Title = form.Title
	e.TitleENG = form.TitleENG
	e.Content = form.Content
	e.ContentENG = form.ContentENG
	e.StartDate = startDate
	e.EndDate = endDate
	e.TypeID = form.TypeID
	e.Exactitude = form.Exactitude
	e.Color = form.Color
	e.Zoom = form.Zoom
	e.Iranica = form.Iranica
	e.Wikipedia = form.Wikipedia
	e.TagIDs = form.TagIDs
	e.Draft = false
	e.Map = form.Map
	e.Thumbnails = form.Thumbnails

	if u := c.Get("user").(*user.User); u.HasAdmin() {
		e.Draft = form.Draft
	}

	if err := e.Save(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "event updated successfully",
		"event":   e.Mini(),
	})
}

/**
 * @api {delete} /api/v1/events/:id remove event
 * @apiVersion 1.0.0
 * @apiName removeEvent
 * @apiGroup Event
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func removeEvent(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Event

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	e, err := event.FindOne(filter)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	if err := e.DeleteOne(); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"message": "event deleted successfully",
	})
}

/**
 * @api {get} /api/v1/events/:id get event
 * @apiVersion 1.0.0
 * @apiName getEvent
 * @apiGroup Event
 *
 * @apiSuccess {Object} event event model
 *
 * @apiError {String} error message
 */
func getEvent(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Event

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	e, err := event.FindOne(filter)
	if err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	return c.JSON(200, echo.Map{
		"event": e.Mini(),
	})
}

/**
 * @api {get} /api/v1/events list events
 * @apiVersion 1.0.0
 * @apiName listEvent
 * @apiGroup Event
 *
 * @apiParam {String} q query search
 * @apiParam {String} q_content query search in event's content
 * @apiParam {String} type type object id
 * @apiParam {String} tag tag object id
 * @apiParam {Number} page list page
 * @apiParam {Number} limit list limit
 * @apiParam {String} sort sort list example -created,title,...
 * @apiParam {String} start_date start date (e.g. 2006.01.01 or -1200-01.01)
 * @apiParam {String} end_date end date (e.g. 2006.01.01 or -1200-01.01)
 *
 * @apiSuccess {Number} page page number
 * @apiSuccess {Number} total_count total number of results
 * @apiSuccess {Object[]} events array of event model
 *
 * @apiError {String} error message
 */
func listEvents(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Event

	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	startDate, startErr := cedate.Parse(c.QueryParam("start_date"))
	endDate, endErr := cedate.Parse(c.QueryParam("end_date"))

	switch {
	case startErr == nil && endErr != nil:
		filter["$or"] = []bson.M{
			{"start_date": bson.M{"$gte": startDate}},
			{"end_date": bson.M{"$gte": startDate}},
		}

	case startErr != nil && endErr == nil:
		filter["$or"] = []bson.M{
			{"start_date": bson.M{"$lte": endDate}},
			{"end_date": bson.M{"$lte": endDate}},
		}

	case startErr == nil && endErr == nil:
		filter["$or"] = []bson.M{
			{"start_date": bson.M{"$gte": startDate, "$lte": endDate}},
			{"end_date": bson.M{"$gte": startDate, "$lte": endDate}},
		}
	}

	if q := c.QueryParam("q"); q != "" {
		filter["$text"] = bson.M{"$search": fmt.Sprintf("\"%v\"", q)}
	}

	if qContent := c.QueryParam("q_content"); qContent != "" {
		filter["$and"] = []bson.M{
			{
				"$or": []bson.M{
					{"content": bson.M{"$regex": qContent, "$options": "i"}},
					{"content_eng": bson.M{"$regex": qContent, "$options": "i"}},
				},
			},
		}
	}

	if typeID, _ := primitive.ObjectIDFromHex(c.QueryParam("type")); !typeID.IsZero() {
		filter["_type_id"] = typeID
	}

	if tagID, _ := primitive.ObjectIDFromHex(c.QueryParam("tag")); !tagID.IsZero() {
		filter["_tag_ids"] = tagID
	}

	events := event.Find(filter, page, limit, c.Get("sort").(bson.D)...)
	count := event.Count(filter)

	response := []bson.M{}
	for _, e := range events {
		response = append(response, e.Mini())
	}

	return c.JSON(200, echo.Map{
		"page":        page,
		"total_count": count,
		"events":      response,
	})
}

/**
 * @api {put} /api/v1/events find and replace events
 * @apiVersion 1.0.0
 * @apiName findAndReplace
 * @apiGroup Event
 *
 * @apiParam {String} find find text
 * @apiParam {String} replace replace text
 * @apiParam {String} start_date start date (e.g. 2006.01.01 or -1200-01.01)
 * @apiParam {String} end_date end date (e.g. 2006.01.01 or -1200-01.01)
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func findAndReplace(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Event

	form := new(findAndReplaceForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(400, echo.Map{"error": err.Error()})
	}

	startDate, startErr := cedate.Parse(form.StartDate)
	endDate, endErr := cedate.Parse(form.EndDate)

	switch {
	case startErr == nil && endErr != nil:
		filter["$or"] = []bson.M{
			{"start_date": bson.M{"$gte": startDate}},
			{"end_date": bson.M{"$gte": startDate}},
		}

	case startErr != nil && endErr == nil:
		filter["$or"] = []bson.M{
			{"start_date": bson.M{"$lte": endDate}},
			{"end_date": bson.M{"$lte": endDate}},
		}

	case startErr == nil && endErr == nil:
		filter["$or"] = []bson.M{
			{"start_date": bson.M{"$gte": startDate, "$lte": endDate}},
			{"end_date": bson.M{"$gte": startDate, "$lte": endDate}},
		}
	}

	events := event.Find(filter, 1, -1)
	for _, e := range events {
		e.Title = strings.ReplaceAll(e.Title, form.Find, form.Replace)
		e.TitleENG = strings.ReplaceAll(e.TitleENG, form.Find, form.Replace)
		e.Content = strings.ReplaceAll(e.Content, form.Find, form.Replace)
		e.ContentENG = strings.ReplaceAll(e.ContentENG, form.Find, form.Replace)

		e.Save()
	}

	return c.JSON(200, echo.Map{
		"message": "events updated successfully",
	})
}
