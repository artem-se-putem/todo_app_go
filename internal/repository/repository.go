package repository

// Сохранение через репозиторий
// if err := uc.repo.Create(todo); err != nil {
//     return nil, err
// }

// В репозитории используем entity и usecase
// Реализация интерфейсов Usecase
// Реализуем интерфейс из usecase, затем здесь же сможем использовать методы из интерфейса db.DoSomething() 
// type todoRepository struct {
//     db *sql.DB
// }

// internal/repository/inmemory/todo_repository.go - часть слоя Repository

import (
    "todo_app_go/internal/entity"
    "todo_app_go/internal/storage"  // Использует storage, но не зависит от него
)

type todoRepository struct {
    storage *storage.InMemoryStorage
}

func NewTodoRepository(storage *storage.InMemoryStorage) *todoRepository {
    return &todoRepository{storage: storage}
}

// Repository зависит от ИНТЕРФЕЙСА usecase, а не от конкретного storage
func (r *todoRepository) Create(todo *entity.TodoItem) error {
    todo.ID = r.storage.NextID
    r.storage.Todos[todo.ID] = todo
    r.storage.NextID++
    return nil
}