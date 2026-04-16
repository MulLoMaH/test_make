package main

import (
	"4/db/conn"
	"4/db/db_table"
	"4/db/model"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	ctx := context.Background()
	conn, err := conn.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Успешное подключение к базе данных")
	choice := strings.ToLower(os.Getenv("CHOICE"))

	switch choice {
	case "add":
		task := model.Tasks{
			Title: "Покормить кролика",
			Note:  "Насыпать кролику корма преред работой",
		}
		if err := db_table.Add_db(ctx, conn, task); err != nil {
			log.Fatal(err)
			return
		}

		fmt.Println("Добавлено")
	case "get":
		tasks, err := db_table.GetAll_db(ctx, conn)
		var slcTasks []map[int]model.Tasks
		if err != nil {
			log.Fatal(err)
			return
		}

		slcTasks = append(slcTasks, tasks)

		print(slcTasks)
	default:
		fmt.Println("Введено не корректное значение: ", choice)

	}

}

func print(tasks []map[int]model.Tasks) {
	for _, v := range tasks {

		for _, task := range v {
			fmt.Println("================")
			fmt.Println("ID: ", task.Id)
			fmt.Println("Title: ", task.Title)
			fmt.Println("Note: ", task.Note)
		}
	}
}
