package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type User struct {
	ID      int     `db:"id"`
	Name    string  `db:"name"`
	Email   string  `db:"email"`
	Balance float64 `db:"balance"`
}

func main() {
	dsn := "host=localhost port=5432 user=pguser password=pgpass dbname=practice4 sslmode=disable"

	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("db not responding: %v", err)
	}
	fmt.Println("Connected to database")

	users, err := GetAllUsers(db)
	if err != nil {
		log.Fatalf("GetAllUsers: %v", err)
	}

	fmt.Println("Users in DB:")
	for _, u := range users {
		fmt.Printf("%+v\n", u)
	}
	if err := TransferBalance(db, 1, 2, 20.0); err != nil {
		log.Println("Transfer failed:", err)
	} else {
		fmt.Println("Transfer success!")
	}
}

func InsertUser(db *sqlx.DB, user User) error {
	query := `INSERT INTO users (name, email, balance) VALUES (:name, :email, :balance)`
	_, err := db.NamedExec(query, user)
	return err
}

func GetAllUsers(db *sqlx.DB) ([]User, error) {
	var users []User
	err := db.Select(&users, "SELECT * FROM users")
	return users, err
}

func GetUserByID(db *sqlx.DB, id int) (User, error) {
	var user User
	err := db.Get(&user, "SELECT * FROM users WHERE id=$1", id)
	return user, err
}

func TransferBalance(db *sqlx.DB, fromID int, toID int, amount float64) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	var fromBalance float64
	err = tx.Get(&fromBalance, "SELECT balance FROM users WHERE id=$1 FOR UPDATE", fromID)
	if err != nil {
		return fmt.Errorf("sender not found")
	}

	if fromBalance < amount {
		return fmt.Errorf("insufficient funds")
	}

	var toExists bool
	err = tx.Get(&toExists, "SELECT true FROM users WHERE id=$1 FOR UPDATE", toID)
	if err != nil {
		return fmt.Errorf("receiver not found")
	}
	_, err = tx.Exec("UPDATE users SET balance = balance - $1 WHERE id=$2", amount, fromID)
	if err != nil {
		return err
	}

	_, err = tx.Exec("UPDATE users SET balance = balance + $1 WHERE id=$2", amount, toID)
	if err != nil {
		return err
	}
	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}
