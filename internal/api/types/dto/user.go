package dto

type User struct {
	Name     string `json:"name" binding:"required" example:"Adarsh"`
	Email    string `json:"email" binding:"required,safe_email" example:"adarsh@example.com"`
	Password string `json:"password" binding:"required" example:"securepassword1234"`
}

type Login struct {
	Email    string `json:"email" binding:"required,safe_email" example:"aj@example.com"`
	Password string `json:"password" binding:"required" example:"securepassword123"`
}
