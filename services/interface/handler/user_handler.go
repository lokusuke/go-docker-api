package handler

import (
	"go-docker-api/application"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type UserResponse struct {
	Users []*User `json:"users"`
}

type User struct {
	ID int              `json:"id"`
	Name  string	`json:"name"`
	Email string     `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UserHandler struct {
	userUsecase application.UserUsecase
}

func NewUserHandler(userUsecase application.UserUsecase) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
	}
}

func(uh *UserHandler) GetUsers(c *gin.Context) {

	// コンテキスト取得
	ctx := c.Request.Context()

	// usecase層に依頼
	users, err := uh.userUsecase.FindAll(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{
			"message": err.Error(),
		})
		return
	}

	userResponse := make( []*User, 0, len(users))

	for _, user := range users {
		converted := &User{
			ID: user.ID,
			Name: user.Name,
			Email: user.Email,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		}
		userResponse = append(userResponse, converted)
	}

	c.JSON(http.StatusOK, &UserResponse{
		Users: userResponse,
	})
	
}