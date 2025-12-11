package handler

import (
	"fmt"
	"library/service/models"
	"library/service/repository/db"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func CreateCategory(name string) (int64, error) {
	query := db.CreateNewCategoryQuery

	var id int64

	err := db.DB.QueryRow(query, name).Scan(&id)

	if err != nil {
		fmt.Printf("error occurred %v\n", err)
		return 0, err
	}

	return id, nil
}

func UpdateCategory(category_id int64, category models.Categories) (int64, error) {
	update_query := db.UpdateCategoryQuery

	var id int64

	err := db.DB.QueryRow(update_query, category_id, category.Name).Scan(&id)

	if err != nil {
		fmt.Printf("error occurred while executing query %v\n", err)
		return 0, err
	}

	return id, nil

}

func CreateBook(book models.Book) (int64, error) {
	query := db.CreateNewBookQuery

	var book_id int64

	err := db.DB.QueryRow(query, book.Title, book.Author, book.ISBN, book.CategoryID, book.TotalCopies).Scan(&book_id)

	if err != nil {
		fmt.Printf("error occurred %v\n", err)
		return 0, err
	}

	_, err = db.DB.Exec(
		`INSERT INTO book_copies (book_id) SELECT $1 FROM generate_series(1, $2)`,
		book_id, book.TotalCopies,
	)

	if err != nil {
		return 0, err
	}

	return book_id, nil

}

func CreateBorrower(borrower models.Borrower) (int64, error) {
	query := db.CreateBorrowerQuery

	membership_no := uuid.New().String()

	var borrower_id int64

	err := db.DB.QueryRow(query, &borrower.Name, &borrower.Email, &membership_no).Scan(&borrower_id)

	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	return borrower_id, nil
}

// func BorrowBook(book_id int64, borrower_id int64, loan_days int64) (int64, error) {
// 	query := `SELECT id FROM book_copies WHERE book_id = $1 AND status = 'available'
// 	LIMIT 1 FOR UPDATE;`

// 	var id int64

// 	var loan_id int64

// 	err := db.DB.QueryRow(query, book_id).Scan(&id)

// 	if err != nil {
// 		return 0, err
// 	}

// 	query = `UPDATE book_copies SET status = 'loaned' WHERE id = $1;`

// 	_, err = db.DB.Exec(query, id)

// 	if err != nil {
// 		return 0, err
// 	}

// 	query = `INSERT INTO loans (book_copy_id, borrower_id, borrowed_at, due_at, returned_at,
// 	status) VALUES ($1, $2, now(), $3, NULL, 'borrowed') RETURNING id;`

// 	dueAt := time.Now().UTC().Add(time.Hour * 24 * time.Duration(loan_days))

// 	err = db.DB.QueryRow(query, id, borrower_id, dueAt).Scan(&loan_id)

// 	if err != nil {
// 		return 0, err
// 	}
// 	return loan_id, nil

// }

func BorrowBook(book_id int64, borrower_id int64, loan_days int64) (int64, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		return 0, err
	}

	defer tx.Rollback()

	query := `SELECT id FROM book_copies WHERE book_id = $1 AND status = 'available' LIMIT 1 FOR UPDATE;`
	var copyID int64
	if err := tx.QueryRow(query, book_id).Scan(&copyID); err != nil {
		return 0, err
	}

	_, err = tx.Exec(`UPDATE book_copies SET status = 'loaned' WHERE id = $1;`, copyID)
	if err != nil {
		return 0, err
	}

	dueAt := time.Now().UTC().Add(time.Hour * 24 * time.Duration(loan_days))

	var loan_id int64
	insertQ := `
	INSERT INTO loans (book_copy_id, borrower_id, borrowed_at, due_at, returned_at, status)
	VALUES ($1, $2, now(), $3, NULL, 'borrowed') RETURNING id;
	`
	if err := tx.QueryRow(insertQ, copyID, borrower_id, dueAt).Scan(&loan_id); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return loan_id, nil
}

func ReturnBook(loan_id int64) (*models.Loan, error) {
	query := `SELECT book_copy_id, returned_at FROM loans WHERE id=$1 FOR UPDATE;`

	var book_copy_id int64
	var returned_at *time.Time

	err := db.DB.QueryRow(query, loan_id).Scan(&book_copy_id, &returned_at)

	if err != nil {
		return nil, fmt.Errorf("loan not found")
	}

	if returned_at != nil {
		return nil, fmt.Errorf("book already returned")
	}

	query = `UPDATE loans SET returned_at = now(), status = 'returned' WHERE id = $1;`

	_, err = db.DB.Exec(query, loan_id)

	if err != nil {
		return nil, err
	}

	query = `UPDATE book_copies SET status = 'available' WHERE id = $1;`

	_, err = db.DB.Exec(query, book_copy_id)

	if err != nil {
		return nil, err
	}

	get_loan := `SELECT id, book_copy_id, borrower_id, borrowed_at, due_at, returned_at, status
        FROM loans
        WHERE id = $1;`

	var loan models.Loan

	err = db.DB.QueryRow(get_loan, loan_id).Scan(&loan.ID, &loan.Book_copy_id, &loan.Borrower_id, &loan.Borrowed_at,
		&loan.Due_at, &loan.Returned_at, &loan.Status)

	if err != nil {
		return nil, err
	}

	return &loan, nil

}

func HashPassword(password string) (string, error) {
	byte_password, err := bcrypt.GenerateFromPassword([]byte(password), 12)

	if err != nil {
		return "", err
	}

	return string(byte_password), nil
}

func IsUser(password, hashed_password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed_password), []byte(password))

	return err == nil
}
