package entity 

// содержит данные, несколько структур

// Entity может содержать следующие функции, но вызываются они в usecase: 
// Валидация своих данных
// Базовые операции с собой
// Проверка состояний

import (
    "time"
)

type TodoItem struct {
    ID        int    
    Topic     string
    // status    string
    CreatedAt time.Time
}

func NewTodo(id int, topic string, createdAt time.Time) (*TodoItem, error) {
    todo := &TodoItem{
        ID:             id, // TODO: потом поменяю на то, чтобы id сам генерился
        Topic:          topic,
        CreatedAt:      time.Now(),
    }

    // TODO: затем можно добавить функции валидации
    // if err := todo.Validate(); err != nil {
    //     return nil, err
    // }
    
    return todo, nil
}
