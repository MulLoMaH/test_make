package db_table

import (
	"4/db/model"
	"context"

	"github.com/jackc/pgx/v5"
)

func Add_db(ctx context.Context, conn *pgx.Conn, task model.Tasks) error {
	sqlQuery := `
		INSERT INTO tasks(title, note)
		VALUES($1, $2);	
	`
	_, err := conn.Exec(ctx, sqlQuery, task.Title, task.Note)

	return err
}

func GetAll_db(ctx context.Context, conn *pgx.Conn) (map[int]model.Tasks, error) {
	sqlQuery := `
	SELECT id, title, note
	FROM tasks
	`

	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make(map[int]model.Tasks)

	for rows.Next() {
		var task model.Tasks

		if err := rows.Scan(
			&task.Id,
			&task.Title,
			&task.Note,
		); err != nil {
			return nil, err
		}

		tasks[task.Id] = task
	}

	if err = rows.Err(); err != nil {
		return tasks, err
	}
	return tasks, nil

}
