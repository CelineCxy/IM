package main

import (
	"encoding/base64"
	"im/cmd/Day13/internal/handler"
	"im/cmd/Day13/internal/model"
	"im/cmd/Day13/internal/repository"
	"im/cmd/Day13/internal/router"
	"im/cmd/Day13/internal/service"
	"log"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := godotenv.Load("D:\\IM\\.env"); err != nil {
		log.Fatal("环境变量打开失败")
	}
	encodedSecret := os.Getenv("JWT_SECRET")
	if encodedSecret == "" {
		log.Fatal("JWT_SECRET 未设置或为空：请检查 cmd/Day13/.env 或环境变量")
	}
	jwtSecret, err := base64.StdEncoding.DecodeString(encodedSecret)
	if err != nil {
		log.Fatal("JWT_SECRET 不是有效的标准 Base64 编码")
	}
	if len(jwtSecret) < 32 {
		log.Fatalf("JWT_SECRET 解码后只有 %d 字节，需要至少 32 字节随机密钥", len(jwtSecret))
	}
	userRepository := repository.NewUserRepository()
	if adminPassword := os.Getenv("ADMIN_PASSWORD"); adminPassword != "" {
		if len(adminPassword) < 8 || len(adminPassword) > 72 {
			log.Fatal("ADMIN_PASSWORD 必须在 8 到 72 字节之间")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal("生成管理员密码哈希失败")
		}
		_, err = userRepository.CreateAccount(model.User{
			Name:         "管理员",
			UserName:     "admin",
			PasswordHash: string(hash),
			Role:         "admin",
			Age:          35,
		})
		if err != nil {
			log.Fatal("初始化管理员失败")
		}
		log.Println("本地测试管理员已初始化，用户名：admin")

	}
	refreshRepository := repository.NewRefreshTokenRepository()
	userService := service.NewUserService(userRepository, refreshRepository, jwtSecret)
	userHandler := handler.NewUserHandler(userService)
	r := router.SetupRouter(userHandler, jwtSecret)
	log.Println("server is running at http://127.0.0.1:8080")
	if err := r.Run("127.0.0.1:8080"); err != nil {
		log.Fatal("服务启动失败：", err)
	}
}
