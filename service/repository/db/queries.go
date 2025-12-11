package db

import (
	"library/service/models"
)

var CreateCategoriesTable = `
CREATE TABLE IF NOT EXISTS categories (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);`

var CreateBooksTable = `
CREATE TABLE IF NOT EXISTS books (
  id SERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  author TEXT NOT NULL,
  isbn VARCHAR(32) UNIQUE,
  category_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
  total_copies INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);`

var CreateBookCopiesTable = `
CREATE TABLE IF NOT EXISTS book_copies (
  id SERIAL PRIMARY KEY,
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  status TEXT NOT NULL DEFAULT 'available',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);`

var CreateBorrowersTable = `
CREATE TABLE IF NOT EXISTS borrowers (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  email TEXT UNIQUE,
  membership_no TEXT UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);`

var CreateLoansTable = `
CREATE TABLE IF NOT EXISTS loans (
  id SERIAL PRIMARY KEY,
  book_copy_id INTEGER NOT NULL REFERENCES book_copies(id) ON DELETE RESTRICT,
  borrower_id INTEGER NOT NULL REFERENCES borrowers(id) ON DELETE CASCADE,
  borrowed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  due_at TIMESTAMPTZ,
  returned_at TIMESTAMPTZ,
  status TEXT NOT NULL DEFAULT 'borrowed',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);`

var CreateUserTable string = `CREATE TABLE IF NOT EXISTS users(
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	email TEXT NOT NULL,
	password TEXT NOT NULL
	)`

var CreateNewCategoryQuery string = `INSERT INTO categories (name) VALUES ($1) RETURNING id;`

var UpdateCategoryQuery string = `UPDATE categories SET name=$1 where id=$2;`

var CreateNewBookQuery string = `INSERT INTO books (title, author, isbn, category_id, total_copies)
VALUES ($1, $2, $3, $4, $5) RETURNING id;`

var CreateBorrowerQuery string = `INSERT INTO borrowers (name, email, membership_no) VALUES 
 ($1, $2, $3) RETURNING id;`

var InsertBookCopies = `
INSERT INTO book_copies (book_id)
SELECT $1 FROM generate_series(1, $2);
`

var UpdateBookTotalCopies = `
UPDATE books
SET total_copies = total_copies + $2,
    updated_at = now()
WHERE id = $1
RETURNING id;
`

func GetLoanByID(loanID int64) (*models.Loan, error) {
	query := `
        SELECT id, book_copy_id, borrower_id, borrowed_at, due_at, returned_at, status
        FROM loans WHERE id = $1;
    `
	row := DB.QueryRow(query, loanID)

	var l models.Loan
	err := row.Scan(&l.ID, &l.Book_copy_id, &l.Borrower_id, &l.Borrowed_at, &l.Due_at, &l.Returned_at, &l.Status)
	if err != nil {
		return nil, err
	}
	return &l, nil
}
