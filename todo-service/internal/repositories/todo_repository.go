package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"todo-app/todo-service/internal/models"

	"github.com/jmoiron/sqlx"
)

var ErrNotFound = errors.New("todo not found")

type TodoRepository interface {
	Create(ctx context.Context, todo *models.Todo) error
	GetAll(ctx context.Context, filter models.TodoFilter) ([]models.Todo, int, error)
	GetByID(ctx context.Context, id int) (*models.Todo, error)
	Update(ctx context.Context, id int, todo *models.Todo) error
	Delete(ctx context.Context, id int) error
}

type todoRepository struct {
	db *sqlx.DB
}

func NewTodoRepository(db *sqlx.DB) TodoRepository {
	return &todoRepository{db: db}
}

func (r *todoRepository) Create(ctx context.Context, todo *models.Todo) error {
	query := `
		INSERT INTO todos(title, done)
		VALUES($1, $2)
		RETURNING id
	`
	return r.db.QueryRowxContext(ctx, query, todo.Title, todo.Done).Scan(&todo.ID)
}

func (r *todoRepository) GetAll(ctx context.Context, filter models.TodoFilter) ([]models.Todo, int, error) {
	var todos []models.Todo
	var totalCount int

	baseQuery := "FROM todos"
	whereClauses := []string{}
	args := []interface{}{}
	argId := 1

	if filter.Done != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("done = $%d", argId))
		args = append(args, *filter.Done)
		argId++
	}

	whereString := ""
	if len(whereClauses) > 0 {
		whereString = " WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Get total count
	countQuery := "SELECT COUNT(*) " + baseQuery + whereString
	err := r.db.GetContext(ctx, &totalCount, countQuery, args...)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated data
	offset := (filter.Page - 1) * filter.Limit
	dataQuery := "SELECT id, title, done " + baseQuery + whereString + fmt.Sprintf(" ORDER BY id ASC LIMIT $%d OFFSET $%d", argId, argId+1)
	args = append(args, filter.Limit, offset)

	err = r.db.SelectContext(ctx, &todos, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}

	if todos == nil {
		todos = []models.Todo{}
	}

	return todos, totalCount, nil
}

func (r *todoRepository) GetByID(ctx context.Context, id int) (*models.Todo, error) {
	var todo models.Todo
	query := `SELECT id, title, done FROM todos WHERE id=$1`
	err := r.db.GetContext(ctx, &todo, query, id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &todo, nil
}

func (r *todoRepository) Update(ctx context.Context, id int, todo *models.Todo) error {
	query := `
		UPDATE todos
		SET title=$1, done=$2
		WHERE id=$3
	`
	result, err := r.db.ExecContext(ctx, query, todo.Title, todo.Done, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrNotFound
	}

	todo.ID = id
	return nil
}

func (r *todoRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM todos WHERE id=$1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
