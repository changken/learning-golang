package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

type User struct {
	ID    int
	Name  string
	Email string
}

// TODO 1: 實作 connectDB，回傳 (*pgx.Conn, error)
// 提示：pgx.Connect(context.Background(), connStr)
func connectDB(connStr string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

// TODO 2: 實作 insertUser，插入一筆 User 資料
// 提示：conn.Exec(ctx, "INSERT INTO users(name,email) VALUES($1,$2)", name, email)
func insertUser(conn *pgx.Conn, name, email string) error {
	_, err := conn.Exec(
		context.Background(),
		"INSERT INTO users(name, email) VALUES($1, $2)",
		name, email,
	)
	return err
}

// TODO 3: 實作 listUsers，查詢所有 User 回傳 []User
// 提示：conn.Query → rows.Next() → rows.Scan(&u.ID, &u.Name, &u.Email)
func listUsers(conn *pgx.Conn) ([]User, error) {
	rows, err := conn.Query(context.Background(), "SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Name, &u.Email)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	// TODO 4: 檢查 rows.Err()（類似 DataReader 讀取後的錯誤檢查）
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func main() {
	connStr := "postgres://postgres:password@localhost:5432/testdb"
	if envConn := os.Getenv("DATABASE_URL"); envConn != "" {
		connStr = envConn
	}

	// TODO 5: 呼叫 connectDB，處理 error，defer conn.Close(ctx)
	conn, err := connectDB(connStr)
	if err != nil {
		fmt.Println("Connection failed:", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	fmt.Println("Connected to PostgreSQL!")

	// 建立 table（lab 環境用，production 請用 migration 工具）
	conn.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS users (
			id    SERIAL PRIMARY KEY,
			name  TEXT NOT NULL,
			email TEXT NOT NULL
		)
	`)

	// TODO 6: 插入兩筆資料
	insertUser(conn, "Ken", "ken@example.com")
	insertUser(conn, "Gary", "gary@example.com")

	// TODO 7: 列出所有 user 並印出
	users, err := listUsers(conn)
	if err != nil {
		fmt.Println("Query failed:", err)
		os.Exit(1)
	}

	for _, u := range users {
		fmt.Printf("ID: %d | Name: %s | Email: %s\n", u.ID, u.Name, u.Email)
	}
}
