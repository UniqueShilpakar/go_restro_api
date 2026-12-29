package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func ConnectDB() {
	var err error

	// Connect to SQLite database
	DB, err = sql.Open("sqlite", "restaurant.db")
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Database is not responding:", err)
	}

	log.Println("SQLite database connected successfully!")

	// Create foods table
	foodQuery := `
	CREATE TABLE IF NOT EXISTS foods (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL,
		category TEXT NOT NULL
	);
	`

	_, err = DB.Exec(foodQuery)
	if err != nil {
		log.Fatal("Failed to create foods table:", err)
	}

	log.Println("Foods table ready!")

	// Create categories table
	categoryQuery := `
	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		description TEXT
	);
	`

	_, err = DB.Exec(categoryQuery)
	if err != nil {
		log.Fatal("Failed to create categories table:", err)
	}

	log.Println("Categories table ready!")

	// Create orders table
	orderQuery := `
	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		total_amount REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = DB.Exec(orderQuery)
	if err != nil {
		log.Fatal("Failed to create orders table:", err)
	}

	log.Println("Orders table ready!")

	// Create order_items table
	orderItemQuery := `
	CREATE TABLE IF NOT EXISTS order_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER NOT NULL,
		food_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL,
		price REAL NOT NULL,
		FOREIGN KEY (order_id) REFERENCES orders(id),
		FOREIGN KEY (food_id) REFERENCES foods(id)
	);
	`

	_, err = DB.Exec(orderItemQuery)
	if err != nil {
		log.Fatal("Failed to create order_items table:", err)
	}

	log.Println("Order items table ready!")

	// Create restaurant_tables table
	tableQuery := `
	CREATE TABLE IF NOT EXISTS restaurant_tables (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		table_number INTEGER NOT NULL UNIQUE,
		capacity INTEGER NOT NULL,
		status TEXT NOT NULL DEFAULT 'available'
	);
	`

	_, err = DB.Exec(tableQuery)
	if err != nil {
		log.Fatal("Failed to create restaurant tables:", err)
	}

	log.Println("Restaurant tables ready!")

	// Migration: Add table_id to existing orders table
	rows, err := DB.Query("PRAGMA table_info(orders)")
	if err != nil {
		log.Fatal("Failed to check orders table:", err)
	}

	hasTableID := false

	for rows.Next() {
		var cid int
		var name, columnType string
		var notNull, primaryKey int
		var defaultValue sql.NullString

		err := rows.Scan(
			&cid,
			&name,
			&columnType,
			&notNull,
			&defaultValue,
			&primaryKey,
		)

		if err != nil {
			rows.Close()
			log.Fatal("Failed to read orders columns:", err)
		}

		if name == "table_id" {
			hasTableID = true
		}
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		log.Fatal("Failed to inspect orders columns:", err)
	}

	rows.Close()

	if !hasTableID {
		_, err = DB.Exec(`
			ALTER TABLE orders
			ADD COLUMN table_id INTEGER REFERENCES restaurant_tables(id)
		`)

		if err != nil {
			log.Fatal("Failed to add table_id column:", err)
		}

		log.Println("Orders table updated with table_id!")
	} else {
		log.Println("Orders table already has table_id!")
	}

	//create users table
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,  
			role TEXT NOT NULL DEFAULT 'admin',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		fmt.Println("Failed to create users table: ", err)
		return
	}
	fmt.Println("Users table ready!")
}

//Securely hashed password
