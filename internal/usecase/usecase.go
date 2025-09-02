// Команда: create task => 
package usecase 

// содержит логику приложения (данные лежат в entity)
// usecase использует entity для хранения данных
// обязательно должны быть интерфейсы, каждый интрейфейс для отдельного сервиса
// затем структура должна иметь поля, тип которых есть тип каждого интерфейса

import (
    "time"
	"todo_app_go/internal/entity"
)

type TodoRepository interface {
    Create(todo *entity.TodoItem) error
}

type TodoUseCase struct {
    repo TodoRepository
}

func NewTodoUseCase(repo TodoRepository) *TodoUseCase {
    return &TodoUseCase{repo: repo}
}

func (uc *TodoUseCase) CreateTodo(id int, topic string) (*entity.TodoItem, error) {
    todo, err := entity.NewTodo(id, topic, time.Now())
    if err != nil {
        return nil, err
    }
    
    if err := uc.repo.Create(todo); err != nil {
        return nil, err
    }
    
    return todo, nil
}

func (uc *TodoUseCase) ShowListTodos() (*entity.TodoItem, error) {
    todos, err := uc.repo.
    if err != nil {
        return nil, err
    }
    
    if err := uc.repo.Create(todo); err != nil {
        return nil, err
    }
    
    return todo, nil
}



// func UpdateItem(topic string) *entity.Item {
//     return &entity.Item{
//         topic:    topic,
//     }
// }

// func DeleteItem(topic string) *entity.Item {
//     return &entity.Item{
//         topic:    topic,
//     }
// }