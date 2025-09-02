// internal/delivery/cli/todo_command.go
package delivery

import (
    "fmt"
    // "strconv"
    "todo_app_go/internal/usecase"
    
    "github.com/spf13/cobra"
)

var (
    id int = 1
)

type TodoCLI interface {
    Run() error
}

type TodoHandler struct {
    todoUsecase *usecase.TodoUseCase
}

func NewTodoHandler(uc *usecase.TodoUseCase) *TodoHandler {
    return &TodoHandler{todoUsecase: uc}
}


func (h *TodoHandler) GetCommands() *cobra.Command {
    var todoCmd = &cobra.Command{
        Use:   "add_comands",
        Short: "Управление задачами",
    }
    
    todoCmd.AddCommand(
        h.createCommand(),
        h.ShowListTodosCommand(),
    )
    
    return todoCmd
}

func (h *TodoHandler) createCommand() *cobra.Command {
    
    cmd := &cobra.Command{
        Use:   "create [title]",
        Short: "Создать новую задачу",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            topic := args[0]
            todo, err := h.todoUsecase.CreateTodo(id, topic)
            if err != nil {
                return fmt.Errorf("ошибка создания: %v", err)
            }
            id++
            fmt.Printf("✅ Создана задача #%d: %s\n", todo.ID, todo.Topic)

            return nil
        },
    }
    
    return cmd
}

func (h *TodoHandler) ShowListTodosCommand() *cobra.Command {
    
    cmd := &cobra.Command{
        Use:   "showlist",
        Short: "Показать список задач",
        RunE: func(cmd *cobra.Command, args []string) error {
            todo, err := h.todoUsecase.CreateTodo(id, topic)
            if err != nil {
                return fmt.Errorf("ошибка создания: %v", err)
            }
            id++
            fmt.Printf("✅ Создана задача #%d: %s\n", todo.ID, todo.Topic)
            return nil
        },
    }
    
    return cmd
}