package repository

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/val-async/golang-cli-app/internal/models"
)

type TodoRepository struct {
	DB *sql.DB
}

func InitDB() TodoRepository {
	var todoRepo TodoRepository
	var err error
	todoRepo.DB, err = sql.Open("sqlite3", "file:todo.db")
	if err != nil {
		fmt.Println(err)
		os.Exit(0)
	}
	return todoRepo
}

func (t *TodoRepository) CreateTable() {
	_, err := t.DB.Exec(`
	 	CREATE TABLE IF NOT EXISTS todos(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			todo VARCHAR(255),
			finished BOOL
		)
	 `)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("++ Table created ++")
}

func (t *TodoRepository) Add(todo string) error {
	_, err := t.DB.Exec(`
		INSERT INTO todos(todo,finished)
		VALUES (?,false)
	`, todo)
	if err != nil {
		return err
	}
	fmt.Println("++ todo added ++")
	return nil
}

func (t *TodoRepository) GetAll() {
	rows, err := t.DB.Query(`
		SELECT * FROM todos;
	`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer rows.Close()

	// var list []Todo
	fmt.Printf(" %-5s |   %-13s | %s\n", "ID", "Status", "Task")
	fmt.Println("--------------------------------------------------")
	var status string
	for rows.Next() {
		newTodo := models.Todo{}

		err := rows.Scan(&newTodo.Id, &newTodo.Todo, &newTodo.Finished)
		if err != nil {
			fmt.Println(err)
			return
		}

		if newTodo.Finished == true {
			status = "finished"
		} else {
			status = "in progress"
		}

		fmt.Printf(" %-5d |   %-13s | %s\n", newTodo.Id, status, newTodo.Todo)
		// fmt.Printf("ID: %d | Status: %v | Task: %s\n", newTodo.Id, status, newTodo.Todo)
	}

	if err := rows.Err(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println()
	fmt.Println()
}

func (t *TodoRepository) ToggleCompletion(id int) {
	var status bool
	row := t.DB.QueryRow(`
		Select finished from todos WHERE id = ?
	`, id)

	if err := row.Scan(&status); err != nil {
		fmt.Println(err)
		return
	}

	_, err := t.DB.Exec(`
		UPDATE todos SET Finished =? WHERE id = ?
	`, !status, id)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("++ todo completed, good job")
	fmt.Println()
}

func (t *TodoRepository) Remove(id int) {
	if _, err := t.DB.Exec(`
		DELETE FROM todos WHERE id =?
	`, id); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("+> deleted ")

	// 	res, _ := t.DB.Exec(...)
	// rowsAffected, _ := res.RowsAffected()

	// if rowsAffected == 0 {
	//     return errors.New("todo not found")
	// }

}
