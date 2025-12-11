package libhttp

import (
	"database/sql"
	"fmt"
	"library/service/handler"
	"library/service/models"
	"library/service/repository/db"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func CreateCategory(context *gin.Context) {
	var category models.Categories

	err := context.ShouldBindJSON(&category)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to insert data"})
		return
	}

	generated_id, err := handler.CreateCategory(category.Name)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to insert data"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "success", "id": generated_id})

}

func ListCategories(context *gin.Context) {
	query := `SELECT * FROM categories;`

	rows, err := db.DB.Query(query)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to execute query"})
		return
	}

	var categories []models.Categories

	for rows.Next() {
		var category models.Categories
		err = rows.Scan(&category.ID, &category.Name, &category.CreatedAt)

		if err != nil {
			fmt.Printf("error occurred %v\n", err)
			context.JSON(http.StatusInternalServerError, gin.H{"error": "error while retrieving data"})
			return
		}
		categories = append(categories, category)
	}
	total_entries := len(categories)
	context.JSON(http.StatusOK, gin.H{"total_entries": total_entries, "data": categories})
}

func UpdateCategory(context *gin.Context) {

	category_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to retrieve id"})
		return
	}

	var category models.Categories

	err = context.ShouldBindJSON(&category)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to retrieve data"})
		return
	}
	updated_id, err := handler.UpdateCategory(category_id, category)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to update the data"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "success", "id": updated_id})

}

func RetrieveCategory(context *gin.Context) {
	category_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to retrieve id"})
		return
	}

	var category models.Categories

	query := `SELECT * FROM categories WHERE id=$1;`

	row := db.DB.QueryRow(query, category_id)

	err = row.Scan(&category.ID, &category.Name, &category.CreatedAt)

	if err != nil {
		fmt.Printf("error occurred %v\n", err)
		context.JSON(http.StatusNotFound, gin.H{"error": "no data available"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "success", "data": category})
}

func DeleteCategory(context *gin.Context) {
	query := `DELETE FROM categories WHERE id=$1;`

	var category_id int64

	err := db.DB.QueryRow(query, category_id).Scan(&category_id)

	if err != nil {
		fmt.Printf("error occurred while inserting %v\n", err)
		context.JSON(http.StatusNotFound, gin.H{"error": "no data available"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "success", "id": &category_id})
}

func CreateBook(context *gin.Context) {
	var book models.Book

	err := context.ShouldBindJSON(&book)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	book_id, err := handler.CreateBook(book)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to store data"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "success", "id": book_id})

}

func ListBooks(context *gin.Context) {
	query := `SELECT id, title, author, isbn, category_id, total_copies FROM books;`
	rows, err := db.DB.Query(query)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not be able to retrieve data"})
		return
	}

	var books []models.Book

	for rows.Next() {
		var book models.Book

		err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.CategoryID, &book.TotalCopies)

		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to retrieve data"})
			return
		}
		books = append(books, book)
	}

	total_entries := len(books)

	context.JSON(http.StatusOK, gin.H{"total_entries": total_entries, "data": books})
}

func GetBook(context *gin.Context) {
	var book models.Book
	book_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "could not retrieve id"})
		return
	}

	query := `SELECT id, title, author, isbn, category_id, total_copies FROM books WHERE id=$1;`

	row := db.DB.QueryRow(query, book_id)
	err = row.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.CategoryID, &book.TotalCopies)

	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"error": "no data found"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"book": book})
}

func UpdateBook(context *gin.Context) {
	var input map[string]any
	var id int64

	book_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
	}

	err = context.ShouldBindJSON(&input)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	if len(input) == 0 {
		context.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
		return
	}

	fmt.Println("input", input)

	var keys []string
	var args []any
	i := 1

	for k, v := range input {
		keys = append(keys, fmt.Sprintf("%s=$%d", k, i))
		args = append(args, v)
		i++
	}
	args = append(args, book_id)

	query := fmt.Sprintf(`UPDATE books SET %s, updated_at=now() WHERE id=$%d RETURNING id;`, strings.Join(keys, ", "), i)

	err = db.DB.QueryRow(query, args...).Scan(&id)

	if err != nil {
		fmt.Println("UPDATE ERROR:", err)
		context.JSON(http.StatusInternalServerError, gin.H{"error": "can't able to update book"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "success", "id": id})

}

func DeleteBook(context *gin.Context) {
	book_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	query := `DELETE FROM books WHERE id=$1;`

	_, err = db.DB.Exec(query, book_id)

	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"error": "not available for deletion"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "success", "id": book_id})
}

func CreateBorrower(context *gin.Context) {
	var borrower models.Borrower

	err := context.ShouldBindJSON(&borrower)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	borrower_id, err := handler.CreateBorrower(borrower)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to insert data at this time"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "success", "id": borrower_id})
}

func ListBorrower(context *gin.Context) {
	query := `SELECT * FROM borrowers;`

	var borrowers []models.Borrower

	rows, err := db.DB.Query(query)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to retrieve"})
		return
	}

	for rows.Next() {
		var borrower models.Borrower
		err := rows.Scan(&borrower.ID, &borrower.Name, &borrower.Email, &borrower.Membership_no, &borrower.Created_at)

		if err != nil {
			context.JSON(http.StatusNotFound, gin.H{"error": "no data"})
			return
		}
		borrowers = append(borrowers, borrower)
	}

	total_entries := len(borrowers)

	context.JSON(http.StatusOK, gin.H{"total_entries": total_entries, "data": borrowers})

}

func UpdateBorrower(context *gin.Context) {
	var borrower map[string]any
	var args []any
	var id int64

	borrower_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	err = context.ShouldBindJSON(&borrower)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid json data"})
		return
	}

	var keys []string
	i := 1

	for k, v := range borrower {
		keys = append(keys, fmt.Sprintf("%s=$%d", k, i))
		args = append(args, v)
		i++
	}

	args = append(args, borrower_id)

	query := fmt.Sprintf(`UPDATE borrowers SET %s, updated_at=now() WHERE id=$%d RETURNING id;`, strings.Join(keys, ", "), i)

	err = db.DB.QueryRow(query, args...).Scan(&id)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "can't able to update borrower"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "success", "id": id})

}

func DeleteBorrower(context *gin.Context) {
	query := `DELETE FROM borrowers WHERE id=$1;`

	borrower_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	_, err = db.DB.Exec(query, borrower_id)

	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"error": "not available for deletion"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "success", "id": borrower_id})

}

func BorrowBook(context *gin.Context) {
	var req struct {
		BookID     int64 `json:"book_id" binding:"required"`
		BorrowerID int64 `json:"borrower_id" binding:"required"`
		LoanDays   int64 `json:"loan_days"`
	}

	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if req.LoanDays <= 0 {
		req.LoanDays = 14
	}

	loan_id, err := handler.BorrowBook(req.BookID, req.BorrowerID, req.LoanDays)

	if err != nil {
		fmt.Print(err)
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to borrow book"})
		return
	}

	loan, err := db.GetLoanByID(loan_id)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not able to retrieve loan data"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"data": loan})

}

func ReturnBook(context *gin.Context) {
	var loan map[string]int64

	err := context.ShouldBindJSON(&loan)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	loan_id := loan["loan_id"]
	fmt.Print("loan_id", loan_id)

	loan_data, err := handler.ReturnBook(loan_id)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"data": loan_data})

}

func RegisterUser(context *gin.Context) {
	var user models.User

	err := context.ShouldBindJSON(&user)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	hashed_password, err := handler.HashPassword(user.Password)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not register the user"})
	}

	query := `INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id;`

	var user_id int64

	err = db.DB.QueryRow(query, user.Name, user.Email, hashed_password).Scan(&user_id)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not register the user"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"id": user_id})

}

type UserCreds struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(context *gin.Context) {
	var usercreds UserCreds
	var user_id int64
	var password string

	err := context.ShouldBindJSON(&usercreds)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	query := `SELECT id, password FROM users WHERE email=$1;`

	err = db.DB.QueryRow(query, usercreds.Email).Scan(&user_id, &password)

	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	is_user := handler.IsUser(usercreds.Password, password)

	if !is_user {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token, err := handler.GenerateToken(usercreds.Email, user_id)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "error occurred while generating token"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"token": token})
}

func ListLoansByBorrower(context *gin.Context) {
	borrower_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	query := `SELECT id, book_copy_id, borrower_id, borrowed_at, due_at, returned_at, status
	FROM loans WHERE borrower_id = $1`

	rows, err := db.DB.Query(query, borrower_id)

	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"error": "no borrower found"})
		return
	}

	var loans []models.Loan

	for rows.Next() {
		var loan models.Loan
		err = rows.Scan(&loan.ID, &loan.Book_copy_id, &loan.Borrower_id, &loan.Borrowed_at,
			&loan.Due_at, &loan.Returned_at, &loan.Status)

		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": "error occurred while retrieveing data"})
			return
		}
		loans = append(loans, loan)
	}

	total_entries := len(loans)

	context.JSON(http.StatusOK, gin.H{"total_entries": total_entries, "data": loans})

}

func GetBorrowerLoans(context *gin.Context) {
	borrower_id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "could not able to retrieve the data"})
		return
	}

	rows, err := db.DB.Query(`
        SELECT id, book_copy_id, borrower_id, borrowed_at, due_at, returned_at, status
        FROM loans WHERE borrower_id = $1 ORDER BY borrowed_at DESC;`, borrower_id)

	if err != nil {
		fmt.Println("GetBorrowerLoans error:", err)
		context.JSON(http.StatusInternalServerError, gin.H{"error": "cannot retrieve loans"})
		return
	}

	var loans []models.Loan

	for rows.Next() {
		var l models.Loan
		var returnedAt sql.NullTime
		if err := rows.Scan(&l.ID, &l.Book_copy_id, &l.Borrower_id, &l.Borrowed_at, &l.Due_at, &returnedAt, &l.Status); err != nil {
			fmt.Println("GetBorrowerLoans scan error:", err)
			continue
		}
		if returnedAt.Valid {
			t := returnedAt.Time
			l.Returned_at = &t
		} else {
			l.Returned_at = nil
		}
		loans = append(loans, l)
	}

	context.JSON(http.StatusOK, gin.H{"data": loans})
}
