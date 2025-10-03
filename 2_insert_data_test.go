package go_db_migration

import (
	"context"
	"fmt"
	"testing"
)

type name struct {
	nameWhy string `json:"name_why"`
}

func TestInsert(t *testing.T) {

	fmt.Println("TestInsert")

	ctx := context.Context(context.Background())

	connection := GetConnection()
	tx, err := connection.Begin()
	if err != nil {
		panic(err)
	}

	value1 := "Belanja"

	Query := `INSERT INTO "categories" (name) Values (?)`
	execContext, err := tx.ExecContext(ctx, Query, value1)
	if err != nil {
		panic(err)
	}

	id, err := execContext.LastInsertId()
	if err != nil {
		panic(err)
	}
	fmt.Println(id)

	err = tx.Commit()
	if err != nil {
		panic(err)
	}

}
