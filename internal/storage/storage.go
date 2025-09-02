package storage

import "todo_app_go/internal/entity"

// Storage - техническая деталь, не часть бизнес-логики
type InMemoryStorage struct {
    Todos  map[int]*entity.TodoItem  // Просто хранилище данных
    NextID int
}

func NewInMemoryStorage() *InMemoryStorage {
    return &InMemoryStorage{
        Todos:  make(map[int]*entity.TodoItem),
        NextID: 1,
    }
}