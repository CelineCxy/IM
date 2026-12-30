package main

import (
	"context"
	"fmt"
	"im/cmd/Day15/internal/database"
	"im/cmd/Day15/internal/repository"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}
	if err := godotenv.Load(); err != nil {
		log.Fatalf("load .env failed: %v", err)
	}

	userName := os.Getenv("USER_NAME")
	password := os.Getenv("PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	if userName == "" || password == "" || host == "" ||
		port == "" || dbName == "" {
		log.Fatal("database environment variables are incomplete")
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		userName,
		password,
		host,
		port,
		dbName,
	)
	db, err := database.NewMySQL(context.Background(), database.MySQLConfig{
		DSN:             dsn,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 30 * time.Minute,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Println("MySQL connected successfully")
	// userRepository := repository.NewUserRepository(db)

	// ctx := context.Background()

	// createdUser, err := userRepository.CreateUser(ctx, model.User{
	// 	Name:         "Walt",
	// 	Age:          29,
	// 	UserName:     "Walt",
	// 	PasswordHash: "demo-password-hash",
	// })
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Printf("created user: %+v\n", createdUser)
	// foundUser, err := userRepository.GetUser(ctx, createdUser.ID)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Printf("found user: %+v\n", foundUser)
	// err = userRepository.UpdateUser(ctx, model.User{
	// 	ID:       createdUser.ID,
	// 	Name:     "Walt Updated",
	// 	Age:      18,
	// 	UserName: createdUser.UserName,
	// })
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// updatedUser, err := userRepository.GetUser(ctx, createdUser.ID)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Printf("updated user :%+v\n", updatedUser)
	// err = userRepository.DeleteUser(ctx, 10)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Printf("deleted user id: %d\n", 10)

	// _, err = userRepository.GetUser(ctx, 10)
	// if errors.Is(err, repository.ErrUserNotFound) {
	// 	fmt.Println("user no longer exists")
	// } else if err != nil {
	// 	log.Fatal(err)
	// } else {
	// 	log.Fatal("user was not deleted")
	// }
	orderRepository := repository.NewOrderRepository(db)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	userID := int64(3)
	productID := int64(1)
	quantity := int64(4)
	orderID, err := orderRepository.CreateOrder(ctx, userID, productID, quantity)
	if err != nil {
		log.Printf("create order failed: %v", err)
		return
	}

	fmt.Printf("created order successfully, order ID: %d\n", orderID)
}
