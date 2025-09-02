package main

// Инициализируем все слои архитектуры
// import (
//     "todo-app/internal/delivery/cli"
//     "todo-app/internal/repository/inmemory"
//     "todo-app/internal/usecase"
    
//     "github.com/spf13/cobra"
// )

// func main() {
//     // Инициализация inmemory репозитория
//     todoRepo := inmemory.NewTodoRepository()
//     todoUsecase := usecase.NewTodoUseCase(todoRepo)
    
//     // Инициализация CLI команд
//     todoCommand := cli.NewTodoCommand(todoUsecase)
    
//     // Настройка корневой команды
//     var rootCmd = &cobra.Command{Use: "todoapp"}
//     rootCmd.AddCommand(todoCommand.GetCreateCommand())
//     rootCmd.AddCommand(todoCommand.GetListCommand())
    
//     // Запуск CLI
//     rootCmd.Execute()
// }

import (
	"fmt"
	"os"
	// "flag"
	"todo_app_go/internal/delivery"
	"todo_app_go/internal/repository"
	"todo_app_go/internal/usecase"
	"todo_app_go/internal/storage"
    
    "github.com/spf13/cobra"
)

func main(){
	storage := storage.NewInMemoryStorage()
	repo := repository.NewTodoRepository(storage)
	uc := usecase.NewTodoUseCase(repo)
	handler := delivery.NewTodoHandler(uc)

    // Создание корневой команды
    var rootCmd = &cobra.Command{
        Use:   "todo",
        Short: "Менеджер задач",
        Long:  "Простое CLI приложение для управления вашими задачами",
    }
    
    // Добавление команд
    rootCmd.AddCommand(handler.GetCommands())
    
    // Добавляем команду version
    rootCmd.AddCommand(&cobra.Command{
        Use:   "version",
        Short: "Показать версию приложения",
        Run: func(cmd *cobra.Command, args []string) {
            fmt.Println("TodoApp v1.0.0")
        },
    })
    
    // Запуск приложения
    if err := rootCmd.Execute(); err != nil {
        fmt.Printf("Ошибка: %v\n", err)
        os.Exit(1)
    }
}

// func main(){
// 	var name = flag.String("name", "Guest", "Your name")
//     var age = flag.Int("age", 18, "Your age")
// 	flag.Parse()
// 	if cnt_args := flag.NFlag(); cnt_args != 2 {
// 		fmt.Println("err:", "кол-во аргументов должно быть равно 2, а передано", cnt_args)
// 		os.Exit(1) // Завершаем программу с кодом ошибки
// 	}
// 	fmt.Println("flag.NArg=",flag.NArg(), "flag.NFlag=",flag.NFlag(), "*name",*name, "*age=",*age)
// }