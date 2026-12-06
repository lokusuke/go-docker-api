package postgres

import (
	"context"
	"go-docker-api/domain"
	"time"

	"database/sql"

	"github.com/pkg/errors"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{
		db: db,
	}
}

type User struct {
	ID int
	Name  string
	Email string
	CreatedAt time.Time
	UpdatedAt time.Time
}


func (ur *userRepository) FindAll(ctx context.Context) ([]*domain.User, error) {

	// Usersスライスを生成
	users := []*User{}

	// クエリ文の生成
	query := `SELECT id, name, email, created_at, updated_at FROM users ORDER BY id`

	rows, err := ur.db.QueryContext(ctx, query)
	if err != nil {
		return nil, errors.Wrap(err, "userRepository.FindAll.QueryContext")
	}

	defer rows.Close()

	// 最終レコードまで繰り返す
	for rows.Next() {
		var (
			userID int 
			userName string
			email string
			createdAt, updatedAt time.Time
		)

		if err := rows.Scan(&userID, &userName, &email, &createdAt, &updatedAt); err != nil {
			return nil, errors.Wrap(err, "userRepository.FindAll.Next.Scan")
		}

		users = append(users, &User{
			ID: userID,
			Name: userName,
			Email: email,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "userRepository.FindAll.Next.Scan")
	}


	// ドメイン層Usersスライスを生成
	adaptedUsers := []*domain.User{}

	for _, user := range users {
		adaptedUser := ur.adapt(user)
		adaptedUsers = append(adaptedUsers, adaptedUser)
	}

	return adaptedUsers, nil
}

// DB出力フォーマットからドメイン層エンティティへの変換
func (ur *userRepository) adapt(user *User) *domain.User {
	return &domain.User{
		ID: user.ID,
		Name: user.Name,
		Email: user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
