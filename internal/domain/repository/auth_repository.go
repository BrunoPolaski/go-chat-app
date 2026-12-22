package repository

import (
	"database/sql"
	"errors"

	"github.com/BrunoPolaski/go-chat-app/internal/domain/entity"
	"github.com/BrunoPolaski/go-chat-app/internal/domain/entity/dto"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/thirdparty_contract"
	"github.com/BrunoPolaski/go-chat-app/pkg/utility"
)

type authRepository struct {
	database thirdparty_contract.DatabaseContract
}

func NewAuthRepository(database thirdparty_contract.DatabaseContract) *authRepository {
	return &authRepository{
		database: database,
	}
}

func (ar *authRepository) FindUser(email string) (entity.User, *utility.RestErr) {
	conn, err := ar.database.Connect()
	if err != nil {
		return nil, utility.NewInternalServerError("error when trying to connect to database")
	}

	var userDto dto.UserDTO
	row := conn.QueryRow("SELECT id, name, email, password FROM users WHERE email = ?", email)
	if err := row.Scan(&userDto.ID, &userDto.Name, &userDto.Email, &userDto.Password); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utility.NewNotFoundError("User not found")
		}
		return nil, utility.NewInternalServerError("error when trying to find user")
	}

	return userDto.ToDomain(), nil
}
