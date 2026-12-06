package handler

import (
	"errors"
	"im/cmd/Day13/internal/service"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserReq struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserRegister struct {
	Name     string `json:"name"`
	Age      int    `json:"age"`
	UserName string `json:"username"`
	Password string `json:"password"`
}

type UserLogin struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req UserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("数据解析失败：%v", err)
		writeError(c, http.StatusBadRequest, "JSON 数据格式错误")
		return
	}
	user, err := h.userService.CreateUser(req.Name, req.Age)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	writeSuccess(c, http.StatusCreated, "用户创建成功", user)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	user, err := h.userService.GetUser(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	writeSuccess(c, http.StatusOK, "用户查询成功", user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		return
	}
	err := h.userService.DeleteUser(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	writeSuccess(c, http.StatusOK, "用户删除成功", nil)
}

func (h *UserHandler) Register(c *gin.Context) {
	var req UserRegister
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("数据解析失败：%v", err)
		writeError(c, http.StatusBadRequest, "JSON 数据格式错误")
		return
	}
	user, err := h.userService.Register(req.UserName, req.Password, req.Name, req.Age)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	writeSuccess(c, http.StatusCreated, "用户注册成功", user)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req UserLogin
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Login数据解析失败: %v", err)
		writeError(c, http.StatusBadRequest, "Login-JSON 数据格式错误")
		return
	}
	user, err := h.userService.LoginWithToken(req.UserName, req.Password)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	writeSuccess(c, http.StatusOK, "用户登录成功", user)
}

type UserRefresh struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *UserHandler) Refresh(c *gin.Context) {
	var req UserRefresh
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "JSON 格式错误或 refresh_token 为空")
		return
	}
	result, err := h.userService.RefreshToken(req.RefreshToken)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	writeSuccess(c, http.StatusOK, "刷新成功", result)
}

func (h *UserHandler) Profile(c *gin.Context) {
	userID := c.GetInt64("user_id")
	if userID <= 0 {
		writeError(c, http.StatusUnauthorized, "请先登录")
		return
	}

	user, err := h.userService.GetUser(userID)
	if errors.Is(err, service.ErrUserNotFound) {
		writeError(c, http.StatusUnauthorized, "当前账号不存在")
		return
	}
	if err != nil {
		writeServiceError(c, err)
		return
	}

	writeSuccess(c, http.StatusOK, "查询当前用户成功", user)
}

func parseUserID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "用户 ID 必须是正整数")
		return 0, false
	}

	return id, true
}

// 将业务错误转换为 HTTP 响应。
func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidUser):
		writeError(c, http.StatusBadRequest, err.Error())

	case errors.Is(err, service.ErrInvalidID):
		writeError(c, http.StatusBadRequest, err.Error())

	case errors.Is(err, service.ErrUserNotFound):
		writeError(c, http.StatusNotFound, err.Error())

	case errors.Is(err, service.ErrInvalidUsername),
		errors.Is(err, service.ErrInvalidPassword):
		writeError(c, http.StatusBadRequest, err.Error())

	case errors.Is(err, service.ErrUsernameExists):
		writeError(c, http.StatusConflict, err.Error())

	case errors.Is(err, service.ErrInvalidCredentials):
		writeError(c, http.StatusUnauthorized, err.Error())

	case errors.Is(err, service.ErrInvalidRefreshToken):
		writeError(c, http.StatusUnauthorized, err.Error())

	default:
		log.Printf(
			"request_id=%s service error=%v",
			c.GetString("request_id"),
			err,
		)
		writeError(
			c,
			http.StatusInternalServerError,
			"internal server error",
		)
	}
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"message": message,
		"data":    nil,
	})
}

func writeSuccess(c *gin.Context, status int, message string, data any) {
	c.JSON(status, gin.H{
		"message": message,
		"data":    data,
	})
}
