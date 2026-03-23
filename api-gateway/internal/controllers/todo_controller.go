package controllers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"todo-app/api-gateway/internal/models"
	"todo-app/api-gateway/internal/utils"
	"todo-app/proto/todo"
)

type TodoController struct {
	client todo.TodoServiceClient
}

func NewTodoController(client todo.TodoServiceClient) *TodoController {
	return &TodoController{client: client}
}

// CreateTodo godoc
// @Summary Create a new todo
// @Description Create a new todo item
// @Tags todos
// @Accept json
// @Produce json
// @Param todo body models.Todo true "Todo object"
// @Success 201 {object} utils.APIResponse{data=models.Todo}
// @Failure 400 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /todos [post]
func (ctrl *TodoController) CreateTodo(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var t models.Todo
	if err := c.ShouldBindJSON(&t); err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid input")
		return
	}

	res, err := ctrl.client.CreateTodo(ctx, &todo.CreateTodoRequest{
		Title: t.Title,
		Done:  t.Done,
	})
	if err != nil {
		utils.MapGRPCErrToHTTP(c, err)
		return
	}

	t.ID = int(res.Todo.Id)
	utils.SendSuccess(c, http.StatusCreated, t)
}

// GetTodos godoc
// @Summary Get all todos
// @Description Get a paginated list of todos, optionally filtered
// @Tags todos
// @Accept json
// @Produce json
// @Param done query bool false "Filter by done status"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Items per page (default 10)"
// @Success 200 {object} utils.APIResponse{models.PaginatedResponse[models.Todo]}
// @Failure 500 {object} utils.APIResponse
// @Router /todos [get]
func (ctrl *TodoController) GetTodos(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var filter models.TodoFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid query parameters")
		return
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}

	req := &todo.GetTodosRequest{
		Page:  int32(filter.Page),
		Limit: int32(filter.Limit),
	}

	if filter.Done != nil {
		req.Done = filter.Done
	}

	res, err := ctrl.client.GetTodos(ctx, req)
	if err != nil {
		utils.MapGRPCErrToHTTP(c, err)
		return
	}

	todos := make([]models.Todo, 0, len(res.Data))
	for _, pt := range res.Data {
		todos = append(todos, models.Todo{
			ID:    int(pt.Id),
			Title: pt.Title,
			Done:  pt.Done,
		})
	}

	paginatedData := models.PaginatedResponse[models.Todo]{
		Items: todos,
		Pagination: models.Pagination{
			Total: int(res.TotalCount),
			Page:  int(res.Page),
			Limit: int(res.Limit),
		},
	}

	utils.SendSuccess(c, http.StatusOK, paginatedData)
}

// GetTodoByID godoc
// @Summary Get a todo by ID
// @Description Get detailed information about a single todo
// @Tags todos
// @Accept json
// @Produce json
// @Param id path int true "Todo ID"
// @Success 200 {object} utils.APIResponse{data=models.Todo}
// @Failure 400 {object} utils.APIResponse
// @Failure 404 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /todos/{id} [get]
func (ctrl *TodoController) GetTodoByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	res, err := ctrl.client.GetTodoByID(ctx, &todo.GetTodoByIDRequest{Id: int32(id)})
	if err != nil {
		utils.MapGRPCErrToHTTP(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, models.Todo{
		ID:    int(res.Todo.Id),
		Title: res.Todo.Title,
		Done:  res.Todo.Done,
	})
}

// UpdateTodo godoc
// @Summary Update a todo
// @Description Update an existing todo item
// @Tags todos
// @Accept json
// @Produce json
// @Param id path int true "Todo ID"
// @Param todo body models.Todo true "Todo object"
// @Success 200 {object} utils.APIResponse{data=models.Todo}
// @Failure 400 {object} utils.APIResponse
// @Failure 404 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /todos/{id} [put]
func (ctrl *TodoController) UpdateTodo(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var t models.Todo
	if err := c.ShouldBindJSON(&t); err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid input")
		return
	}

	res, err := ctrl.client.UpdateTodo(ctx, &todo.UpdateTodoRequest{
		Id:    int32(id),
		Title: t.Title,
		Done:  t.Done,
	})
	if err != nil {
		utils.MapGRPCErrToHTTP(c, err)
		return
	}

	t.ID = int(res.Todo.Id)
	utils.SendSuccess(c, http.StatusOK, t)
}

// DeleteTodo godoc
// @Summary Delete a todo
// @Description Delete an existing todo item
// @Tags todos
// @Accept json
// @Produce json
// @Param id path int true "Todo ID"
// @Success 200 {object} utils.APIResponse
// @Failure 400 {object} utils.APIResponse
// @Failure 404 {object} utils.APIResponse
// @Failure 500 {object} utils.APIResponse
// @Router /todos/{id} [delete]
func (ctrl *TodoController) DeleteTodo(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	_, err = ctrl.client.DeleteTodo(ctx, &todo.DeleteTodoRequest{Id: int32(id)})
	if err != nil {
		utils.MapGRPCErrToHTTP(c, err)
		return
	}

	utils.SendSuccess(c, http.StatusOK, "Todo deleted")
}
