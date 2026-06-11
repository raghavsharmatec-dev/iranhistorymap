package v1

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/labstack/echo"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/comment"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/internal/pkg/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type commentForm struct {
	EventID     primitive.ObjectID `json:"event_id" form:"event_id"`
	Title       string             `json:"title" form:"title"`
	Description string             `json:"description" form:"description"`
}

/**
 * @api {post} /api/v1/comments add comment
 * @apiVersion 1.0.0
 * @apiName addComment
 * @apiGroup Comment
 *
 * @apiParam {String} event_id event id
 * @apiParam {String} title title
 * @apiParam {String} description description
 *
 * @apiSuccess {String} message message
 * @apiSuccess {Object} comment comment model
 *
 * @apiError {String} error message
 */
func addComment(ctx echo.Context) error {
	u := ctx.Get("user").(*user.User)

	form := new(commentForm)
	if err := ctx.Bind(form); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	c := &comment.Comment{
		OwnerID:     u.ID,
		EventID:     form.EventID,
		Title:       form.Title,
		Description: form.Description,
	}

	if err := c.Save(); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return ctx.JSON(http.StatusOK, echo.Map{
		"message": "comment created successfully",
		"comment": c.Mini(),
	})
}

/**
 * @api {delete} /api/v1/comments/:id remove comment
 * @apiVersion 1.0.0
 * @apiName removeComment
 * @apiGroup Comment
 *
 * @apiSuccess {String} message message
 *
 * @apiError {String} error message
 */
func removeComment(ctx echo.Context) error {
	filter := ctx.Get("access_filter").(accessFilter).Comment

	id, err := primitive.ObjectIDFromHex(ctx.Param("id"))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	c, err := comment.FindOne(filter)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := c.DeleteOne(); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return ctx.JSON(http.StatusOK, echo.Map{
		"message": "comment deleted successfully",
	})
}

/**
 * @api {get} /api/v1/comments/:id get comment
 * @apiVersion 1.0.0
 * @apiName getComment
 * @apiGroup Comment
 *
 * @apiSuccess {Object} comment comment model
 *
 * @apiError {String} error message
 */
func getComment(ctx echo.Context) error {
	filter := ctx.Get("access_filter").(accessFilter).Comment

	id, err := primitive.ObjectIDFromHex(ctx.Param("id"))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	filter["_id"] = id

	c, err := comment.FindOne(filter)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return ctx.JSON(http.StatusOK, echo.Map{
		"comment": c.Mini(),
	})
}

/**
 * @api {get} /api/v1/comments list comments
 * @apiVersion 1.0.0
 * @apiName listComment
 * @apiGroup Comment
 *
 * @apiParam {String} q query search
 * @apiParam {String} event event object id
 * @apiParam {Number} page list page
 * @apiParam {Number} limit list limit
 * @apiParam {String} sort sort list example -created,title,...
 *
 * @apiSuccess {Number} page page number
 * @apiSuccess {Number} total_count total number of results
 * @apiSuccess {Object[]} comments array of comment model
 *
 * @apiError {String} error message
 */
func listComments(ctx echo.Context) error {
	filter := ctx.Get("access_filter").(accessFilter).Comment

	page, _ := strconv.Atoi(ctx.QueryParam("page"))
	limit, _ := strconv.Atoi(ctx.QueryParam("limit"))

	if q := ctx.QueryParam("q"); q != "" {
		filter["$text"] = bson.M{"$search": fmt.Sprintf("\"%v\"", q)}
	}

	if eventID, _ := primitive.ObjectIDFromHex(ctx.QueryParam("event")); !eventID.IsZero() {
		filter["_event_id"] = eventID
	}

	comments := comment.Find(filter, page, limit, ctx.Get("sort").(bson.D)...)
	count := comment.Count(filter)

	response := []bson.M{}
	for _, c := range comments {
		response = append(response, c.Mini())
	}

	return ctx.JSON(http.StatusOK, echo.Map{
		"page":        page,
		"total_count": count,
		"comments":    response,
	})
}
