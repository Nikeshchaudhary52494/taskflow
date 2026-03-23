package main

import (
	"context"
	"errors"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"todo-app/proto/todo"
	"todo-app/todo-service/internal/database"
	"todo-app/todo-service/internal/models"
	"todo-app/todo-service/internal/repositories"
)

type server struct {
	todo.UnimplementedTodoServiceServer
	repo repositories.TodoRepository
}

func (s *server) CreateTodo(ctx context.Context, req *todo.CreateTodoRequest) (*todo.TodoResponse, error) {
	t := &models.Todo{
		Title: req.Title,
		Done:  req.Done,
	}
	err := s.repo.Create(ctx, t)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create todo: %v", err)
	}
	return &todo.TodoResponse{
		Todo: &todo.Todo{
			Id:    int32(t.ID),
			Title: t.Title,
			Done:  t.Done,
		},
	}, nil
}

func (s *server) GetTodos(ctx context.Context, req *todo.GetTodosRequest) (*todo.PaginatedTodosResponse, error) {
	filter := models.TodoFilter{
		Page:  int(req.Page),
		Limit: int(req.Limit),
	}
	if req.Done != nil {
		val := req.GetDone()
		filter.Done = &val
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}

	todos, total, err := s.repo.GetAll(ctx, filter)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch todos: %v", err)
	}

	var pbTodos []*todo.Todo
	for _, t := range todos {
		pbTodos = append(pbTodos, &todo.Todo{
			Id:    int32(t.ID),
			Title: t.Title,
			Done:  t.Done,
		})
	}

	return &todo.PaginatedTodosResponse{
		Data:       pbTodos,
		TotalCount: int32(total),
		Page:       int32(filter.Page),
		Limit:      int32(filter.Limit),
	}, nil
}

func (s *server) GetTodoByID(ctx context.Context, req *todo.GetTodoByIDRequest) (*todo.TodoResponse, error) {
	t, err := s.repo.GetByID(ctx, int(req.Id))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "todo not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to get todo: %v", err)
	}
	return &todo.TodoResponse{
		Todo: &todo.Todo{
			Id:    int32(t.ID),
			Title: t.Title,
			Done:  t.Done,
		},
	}, nil
}

func (s *server) UpdateTodo(ctx context.Context, req *todo.UpdateTodoRequest) (*todo.TodoResponse, error) {
	t := &models.Todo{
		Title: req.Title,
		Done:  req.Done,
	}
	err := s.repo.Update(ctx, int(req.Id), t)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "todo not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to update todo: %v", err)
	}
	t.ID = int(req.Id)
	return &todo.TodoResponse{
		Todo: &todo.Todo{
			Id:    int32(t.ID),
			Title: t.Title,
			Done:  t.Done,
		},
	}, nil
}

func (s *server) DeleteTodo(ctx context.Context, req *todo.DeleteTodoRequest) (*todo.DeleteTodoResponse, error) {
	err := s.repo.Delete(ctx, int(req.Id))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "todo not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to delete todo: %v", err)
	}
	return &todo.DeleteTodoResponse{Success: true}, nil
}

func main() {
	database.InitDB()
	repo := repositories.NewTodoRepository(database.DB)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	todo.RegisterTodoServiceServer(s, &server{repo: repo})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
