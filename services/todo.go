package services

import (
	"todo-api/db"
	"todo-api/dto"
	"todo-api/ent/todo"
	"todo-api/ent/user"
)

type TodoService struct{}

func (s TodoService) GetAllTodosOfUser(userID int) ([]dto.TodoResponse, error) {
	var rs = []dto.TodoResponse{}

	ctx, cancel := GetContext()
	defer cancel()

	u, err := db.GetDB().User.Get(ctx, userID)
	if err != nil {
		return rs, err
	}

	todos, err := u.QueryTodos().All(ctx)
	if err != nil {
		return rs, nil
	}

	for _, todo := range todos {
		t := dto.TodoResponse{
			ID:        todo.ID,
			Task:      todo.Task,
			Completed: todo.Completed,
		}

		rs = append(rs, t)
	}

	return rs, nil
}

func (s TodoService) GetTodoByID(todoID int) (dto.TodoResponse, error) {
	var rs = dto.TodoResponse{}

	cxt, cancel := GetContext()
	defer cancel()

	t, err := db.GetDB().Todo.Get(cxt, todoID)
	if err != nil {
		return rs, err
	}

	rs.ID = t.ID
	rs.Task = t.Task
	rs.Completed = t.Completed

	return rs, nil
}

func (s TodoService) AddTodo(userID int, rq dto.CreateTodoRequest) (dto.TodoResponse, error) {
	ctx, cancel := GetContext()
	defer cancel()

	t, err := db.GetDB().Todo.Create().
		SetTask(rq.Task).
		SetOwnerID(userID).
		Save(ctx)
	if err != nil {
		return dto.TodoResponse{}, err
	}

	return dto.TodoResponse{
		ID:        t.ID,
		Task:      t.Task,
		Completed: t.Completed,
	}, nil
}

func (s TodoService) UpdateTodo(userID, todoID int, rq dto.UpdateTodoRequest) (dto.TodoResponse, error) {
	ctx, cancel := GetContext()
	defer cancel()

	t, err := db.GetDB().
		User.
		Query().
		Where(user.ID(userID)).
		QueryTodos().
		Where(todo.ID(todoID)).
		First(ctx)
	if err != nil {
		return dto.TodoResponse{}, err
	}

	ut, err := t.Update().SetTask(rq.Task).SetCompleted(rq.Completed).Save(ctx)
	if err != nil {
		return dto.TodoResponse{}, err
	}

	return dto.TodoResponse{
		ID:        ut.ID,
		Task:      ut.Task,
		Completed: ut.Completed,
	}, err
}

func (s TodoService) DeleteTodo(todoID int) error {
	ctx, cancel := GetContext()
	defer cancel()

	if err := db.GetDB().Todo.DeleteOneID(todoID).Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (s TodoService) ToggleCompleted(todoID int) error {
	ctx, cancel := GetContext()
	defer cancel()

	t, err := db.GetDB().Todo.Get(ctx, todoID)
	if err != nil {
		return err
	}

	err = t.Update().SetCompleted(!t.Completed).Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s TodoService) ValidateOwner(userID, todoID int) bool {
	ctx, cancel := GetContext()
	defer cancel()

	t, err := db.GetDB().Todo.Get(ctx, todoID)
	if err != nil {
		return false
	}

	ownerID, err := t.QueryOwner().OnlyID(ctx)
	if err != nil {
		return false
	}

	return ownerID == userID
}
