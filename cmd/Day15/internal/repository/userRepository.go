package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"im/cmd/Day15/internal/model"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	const query = `INSERT INTO user (
		name,
		age,
		username,
		password_hash
	) VALUES (?,?,?,?)`

	result, err := r.db.ExecContext(ctx, query, user.Name, user.Age, user.UserName, user.PasswordHash)
	if err != nil {
		return model.User{}, fmt.Errorf("execute insert statement failed : %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return model.User{}, fmt.Errorf("get inserted user id failed: %w", err)
	}
	user.ID = id
	if user.Role == "" {
		user.Role = "user"
	}

	return user, nil
}

func (r *UserRepository) GetUser(ctx context.Context, id int64) (model.User, error) {
	const query = `SELECT * FROM user
		WHERE id = ?`
	var user model.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Age,
		&user.UserName,
		&user.PasswordHash,
		&user.Role,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrUserNotFound
		}

		return model.User{}, fmt.Errorf("get user failed: %w", err)
	}

	return user, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user model.User) error {
	const query = `
		UPDATE user
		SET name = ?, age = ?, username = ?
		WHERE id = ?
	`
	result, err := r.db.ExecContext(ctx, query, user.Name, user.Age, user.UserName, user.ID)
	if err != nil {
		return fmt.Errorf("update user failed: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows failed: %w", err)
	}
	if rowsAffected > 0 {
		return nil
	}
	// MySQL 在数据值没变化时也可能返回 0 行受影响，
	// 所以再查一次，区分“用户不存在”和“数据没变化”。
	var exists bool
	err = r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM user WHERE id = ?)`, user.ID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check user existence failed: %w", err)
	}
	if !exists {
		return ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id int64) error {
	const query = `DELETE FROM user WHERE id=?`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("execute delete failed:%w\n", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows failed: %w", err)
	}

	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}
