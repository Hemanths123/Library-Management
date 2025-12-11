package libhttp

import "github.com/gin-gonic/gin"

func RegisterRoutes(server *gin.Engine) {
	server.POST("/register-user", RegisterUser)
	server.POST("/login", Login)

	auth := server.Group("/")
	auth.Use(AuthMiddlewear())

	auth.GET("/categories", ListCategories)
	auth.POST("/categories", CreateCategory)
	auth.PUT("/categories/:id", UpdateCategory)
	auth.DELETE("/categories/:id", DeleteCategory)
	auth.GET("/categories/:id", RetrieveCategory)
	auth.GET("/books", ListBooks)
	auth.POST("/book", CreateBook)
	auth.GET("/book/:id", GetBook)
	auth.PUT("/book/:id", UpdateBook)
	auth.DELETE("/book/:id", DeleteBook)
	auth.POST("borrower", CreateBorrower)
	auth.GET("borrowers", ListBorrower)
	auth.PUT("borrower/:id", UpdateBorrower)
	auth.DELETE("borrower/:id", DeleteBorrower)
	auth.GET("/borrowers/:id/loans", GetBorrowerLoans)
	auth.POST("loans/borrow", BorrowBook)
	auth.POST("loans/return", ReturnBook)
	// server.POST("/loan/borrow", BorrowBook)

}
