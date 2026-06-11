package v1

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/story"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type storyForm struct {
	EventIDs       []primitive.ObjectID `json:"event_ids" form:"event_ids"`
	Title          string               `json:"title" form:"title"`
	TitleENG       string               `json:"title_eng" form:"title_eng"`
	Description    string               `json:"description" form:"description"`
	DescriptionENG string               `json:"description_eng" form:"description_eng"`
}

/**
 * @api {post} /api/v1/stories add story
 * @apiVersion 1.0.0
 * @apiName addStory
 * @apiGroup Story
 *
 * @apiParam {String[]} event_ids array of event id
 * @apiParam {String} title story title
 * @apiParam {String} title_eng english story title
 * @apiParam {String} description story description
 * @apiParam {String} description_eng english story description
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} story story model
 *
 * @apiError {String} error message
 */
func addStory(c echo.Context) error {
	u := c.Get("user").(*user.User)

	form := new(storyForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	s := &story.Story{
		OwnerID:        u.ID,
		EventIDs:       form.EventIDs,
		Title:          form.Title,
		TitleENG:       form.TitleENG,
		Description:    form.Description,
		DescriptionENG: form.DescriptionENG,
	}

	if err := s.Save(); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "story created successfully",
		"story":   s.Mini(),
	})
}

/**
 * @api {put} /api/v1/stories/:id edit story
 * @apiVersion 1.0.0
 * @apiName editStory
 * @apiGroup Story
 *
 * @apiParam {String[]} event_ids array of event id
 * @apiParam {String} title story title
 * @apiParam {String} title_eng english story title
 * @apiParam {String} description story description
 * @apiParam {String} description_eng english story description
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} story story model
 *
 * @apiError {String} error message
 */
func editStory(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Story

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	s, err := story.FindOne(filter)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	form := new(storyForm)
	if err := c.Bind(form); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	s.EventIDs = form.EventIDs
	s.Title = form.Title
	s.TitleENG = form.TitleENG
	s.Description = form.Description
	s.DescriptionENG = form.DescriptionENG

	if err := s.Save(); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "story updated successfully",
		"story":   s.Mini(),
	})
}

/**
 * @api {delete} /api/v1/stories/:id remove story
 * @apiVersion 1.0.0
 * @apiName removeStory
 * @apiGroup Story
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func removeStory(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Story

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	s, err := story.FindOne(filter)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := s.DeleteOne(); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "story deleted successfully",
	})
}

/**
 * @api {get} /api/v1/stories/:id get story
 * @apiVersion 1.0.0
 * @apiName getStory
 * @apiGroup Story
 *
 * @apiSuccess {Object} story story model
 *
 * @apiError {String} error message
 */
func getStory(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Story

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	s, err := story.FindOne(filter)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"story": s.Mini(),
	})
}

/**
 * @api {get} /api/v1/stories list stories
 * @apiVersion 1.0.0
 * @apiName listStories
 * @apiGroup Story
 *
 * @apiParam {String} q query search
 * @apiParam {Number} page list page
 * @apiParam {Number} limit list limit
 * @apiParam {String} sort sort list example -created,title,...
 *
 * @apiSuccess {Number} page page number
 * @apiSuccess {Number} total_count total number of results
 * @apiSuccess {Object[]} stories array of story model
 *
 * @apiError {String} error message
 */
func listStories(c echo.Context) error {
	filter := c.Get("access_filter").(accessFilter).Story

	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	if q := c.QueryParam("q"); q != "" {
		filter["$text"] = bson.M{"$search": fmt.Sprintf("\"%v\"", q)}
	}

	stories := story.Find(filter, page, limit, c.Get("sort").(bson.D)...)
	count := story.Count(filter)

	response := []bson.M{}
	for _, s := range stories {
		response = append(response, s.Mini())
	}

	return c.JSON(http.StatusOK, echo.Map{
		"page":        page,
		"total_count": count,
		"stories":     response,
	})
}
