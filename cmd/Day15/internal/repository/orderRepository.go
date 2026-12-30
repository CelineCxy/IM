package repository

import (
	"context"
	"database/sql"
	"fmt"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) OrderRepository {
	return OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) lockProductPrice(ctx context.Context, tx *sql.Tx, productID int64) (int64, error) {
	const query = `SELECT price_cents FROM products
		WHERE id = ?
		FOR UPDATE	
	`
	var priceCents int64
	err := tx.QueryRowContext(ctx, query, productID).Scan(&priceCents)
	if err != nil {
		return 0, fmt.Errorf("lock product and get price failed: %w", err)
	}
	return priceCents, nil
}

func (r *OrderRepository) CreateOrder(ctx context.Context, userID, productID, quantity int64) (int64, error) {
	if userID <= 0 || productID <= 0 || quantity <= 0 {
		return 0, fmt.Errorf("userID, productID and quantity must be greater than 0")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction failed: %w", err)
	}
	defer tx.Rollback()

	priceCents, err := r.lockProductPrice(ctx, tx, productID)
	if err != nil {
		return 0, err
	}

	amountCents := priceCents * quantity

	const updateStockQuery = `
		UPDATE products
		SET stock = stock - ?
		WHERE id = ? AND stock >= ?
	`
	result, err := tx.ExecContext(ctx, updateStockQuery, quantity, productID, quantity)
	if err != nil {
		return 0, fmt.Errorf("deduct stock failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("get affected rows failed: %w", err)
	}
	if rowsAffected != 1 {
		return 0, fmt.Errorf("product not found or insufficient stock")
	}

	const insertOrderQuery = `
		INSERT INTO orders (user_id, product_id, quantity, amount_cents)
		VALUES (?, ?, ?, ?)
	`
	orderResult, err := tx.ExecContext(
		ctx,
		insertOrderQuery,
		userID,
		productID,
		quantity,
		amountCents,
	)
	if err != nil {
		return 0, fmt.Errorf("create order failed: %w", err)
	}

	orderID, err := orderResult.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get order ID failed: %w", err)
	}

	const insertPaymentQuery = `
		INSERT INTO payments (order_id, amount_cents)
		VALUES (?, ?)
	`
	_, err = tx.ExecContext(ctx, insertPaymentQuery, orderID, amountCents)
	if err != nil {
		return 0, fmt.Errorf("create payment record failed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit transaction failed: %w", err)
	}

	return orderID, nil
}
