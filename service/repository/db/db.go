package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() error {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=library_user password=lib_user dbname=library sslmode=disable"
	}

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return err
	}

	if err := DB.Ping(); err != nil {
		return err
	}

	err = InitSchema()

	if err != nil {
		return err
	}

	log.Println("Connected to Postgres")

	return nil
}

func InitSchema() error {
	stmts := []string{
		CreateCategoriesTable,
		CreateBooksTable,
		CreateBookCopiesTable,
		CreateBorrowersTable,
		CreateLoansTable,
		CreateUserTable,
	}

	for _, stmt := range stmts {
		if _, err := DB.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
