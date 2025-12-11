package models

import "time"

type Categories struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name" binding:"required"`
	CreatedAt time.Time `json:"created_at"`
}

type Book struct {
	ID          int64  `json:"id"`
	Title       string `json:"title" binding:"required"`
	Author      string `json:"author" binding:"required"`
	ISBN        string `json:"isbn"`
	CategoryID  int64  `json:"category_id"`
	TotalCopies int64  `json:"total_copies"`
}

type BookCopy struct {
	ID     int64  `json:"id"`
	BookID int64  `json:"book_id"`
	Status string `json:"status"`
}

type Borrower struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name" binding:"required"`
	Email         string    `json:"email" binding:"required"`
	Membership_no string    `json:"membership_no"`
	Created_at    time.Time `json:"created_at"`
}

type Loan struct {
	ID           int64      `json:"id"`
	Book_copy_id int64      `json:"book_copy_id"`
	Borrower_id  int64      `json:"borrower_id"`
	Borrowed_at  time.Time  `json:"borrowed_at"`
	Due_at       time.Time  `json:"due_at"`
	Returned_at  *time.Time `json:"returned_at"`
	Status       string     `json:"status"`
}

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}
