package service

import (
	"errors"
	"fmt"
	"im/cmd/Day13/internal/auth"
	"im/cmd/Day13/internal/model"
	"im/cmd/Day13/internal/repository"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidUser         = errors.New("姓名不能为空，年龄必须在 1 到 150 之间")
	ErrInvalidID           = errors.New("用户 ID 必须是正整数")
	ErrUserNotFound        = errors.New("用户不存在")
	ErrInvalidUsername     = errors.New("用户名不能为空")
	ErrInvalidPassword     = errors.New("密码长度必须在 8 到 72 字节之间")
	ErrUsernameExists      = errors.New("用户名已存在")
	ErrInvalidCredentials  = errors.New("用户名或密码错误")
	ErrInvalidRefreshToken = errors.New("刷新凭证无效或已过期，请重新登录")
)

type UserService struct {
	userRepository         *repository.UserRepository
	jwtSecret              []byte
	refreshTokenRepository *repository.RefreshTokenRepository
}

type LoginResult struct {
	User         model.User `json:"user"`
	AccessToken  string     `json:"access_token"`
	TokenType    string     `json:"token_type"`
	RefreshToken string     `json:"refresh_token"`
	ExpiresIn    int64      `json:"expires_in"`
}

func NewUserService(userRepository *repository.UserRepository, refreshTokenRepository *repository.RefreshTokenRepository, jwtSecret []byte) *UserService {
	return &UserService{
		userRepository:         userRepository,
		refreshTokenRepository: refreshTokenRepository,
		jwtSecret:              jwtSecret,
	}
}

func (s *UserService) CreateUser(name string, age int) (model.User, error) {
	name = strings.TrimSpace(name)

	if name == "" || age <= 0 || age > 150 {
		return model.User{}, ErrInvalidUser
	}

	user := s.userRepository.CreateUser(name, age)
	return user, nil
}

func (s *UserService) Register(username, password, name string, age int) (model.User, error) {
	username = strings.TrimSpace(username)
	name = strings.TrimSpace(name)
	if username == "" {
		return model.User{}, ErrInvalidUsername
	}
	if name == "" || age <= 0 || age > 150 {
		return model.User{}, ErrInvalidUser
	}
	if len(password) < 8 || len(password) > 72 {
		return model.User{}, ErrInvalidPassword
	}
	// 生成密码哈希，保存时不保留原始密码。
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, fmt.Errorf("生成密码哈希失败: %w", err)
	}
	user := model.User{
		Name:         name,
		UserName:     username,
		PasswordHash: string(hash),
		Age:          age,
		Role:         "user",
	}
	user, err = s.userRepository.CreateAccount(user)
	if err != nil {
		if errors.Is(err, repository.ErrUsernameExists) {
			return model.User{}, ErrUsernameExists
		}
		return model.User{}, err
	}
	return user, nil
}

func (s *UserService) Login(username, password string) (model.User, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" || len(password) > 72 {
		return model.User{}, ErrInvalidCredentials
	}

	user, ok := s.userRepository.GetByUserName(username)
	if !ok {
		return model.User{}, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return model.User{}, ErrInvalidCredentials
		}
		return model.User{}, fmt.Errorf("校验密码哈希失败: %w", err)
	}

	return user, nil
}

func (s *UserService) LoginWithToken(username, password string) (LoginResult, error) {
	user, err := s.Login(username, password)
	if err != nil {
		return LoginResult{}, err
	}

	result, session, err := s.issueTokenPair(user)
	if err != nil {
		return LoginResult{}, err
	}
	if err = s.refreshTokenRepository.Save(session); err != nil {
		return LoginResult{}, fmt.Errorf("保存刷新记录失败: %w", err)
	}
	return result, nil
}

func (s *UserService) RefreshToken(tokenString string) (LoginResult, error) {
	claims, err := auth.ParseRefreshToken(tokenString, s.jwtSecret)
	if err != nil {
		return LoginResult{}, ErrInvalidRefreshToken
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return LoginResult{}, ErrInvalidRefreshToken
	}
	user, exists := s.userRepository.GetByID(userID)
	if !exists {
		return LoginResult{}, ErrInvalidRefreshToken
	}
	result, newSession, err := s.issueTokenPair(user)
	if err != nil {
		return LoginResult{}, err
	}

	err = s.refreshTokenRepository.Rotate(claims.ID, newSession)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidRefreshSession) {
			return LoginResult{}, ErrInvalidRefreshToken
		}
		return LoginResult{}, fmt.Errorf("更新刷新记录失败: %w", err)
	}
	return result, nil
}

func (s *UserService) GetUser(id int64) (model.User, error) {
	if id <= 0 {
		return model.User{}, ErrInvalidID
	}
	user, exists := s.userRepository.GetByID(id)
	if !exists {
		return model.User{}, ErrUserNotFound
	}

	return user, nil
}

func (s *UserService) GetUserByUserName(username string) (model.User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return model.User{}, ErrInvalidUsername
	}
	user, ok := s.userRepository.GetByUserName(username)
	if ok {
		return user, nil
	}

	return model.User{}, ErrUserNotFound
}

func (s *UserService) DeleteUser(id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}
	deleted := s.userRepository.DeleteUser(id)
	if deleted {
		return nil
	}
	return ErrUserNotFound
}

func (s *UserService) issueTokenPair(user model.User) (LoginResult, model.RefreshSession, error) {
	accessToekn, err := auth.GenerateAccessToken(user, s.jwtSecret)
	if err != nil {
		return LoginResult{}, model.RefreshSession{}, fmt.Errorf("签发访问令牌失败: %w", err)
	}
	refreshToken, claims, err := auth.GenerateRefreshToken(user.ID, s.jwtSecret)
	if err != nil {
		return LoginResult{}, model.RefreshSession{}, fmt.Errorf("签发刷新令牌失败: %w", err)
	}
	// result返回给客户端
	result := LoginResult{
		User:         user,
		AccessToken:  accessToekn,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(auth.AccessTokenTTL / time.Second),
	}
	// session保存到服务端
	session := model.RefreshSession{
		ID:        claims.ID,
		UserID:    user.ID,
		ExpiresAt: claims.ExpiresAt.Time,
	}
	return result, session, nil
}
