package database

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func ConnectDB() {
	var err error

	DB, err = sql.Open("sqlite", "restaurant.db")
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Database is not responding:", err)
	}

	log.Println("SQLite database connected successfully!")

	query := `
    CREATE TABLE IF NOT EXISTS foods (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        price REAL NOT NULL,
        category TEXT NOT NULL
    );
    `

	_, err = DB.Exec(query)
	if err != nil {
		log.Fatal("Failed to create foods table:", err)
	}

	log.Println("Foods table ready!")
	//====================================================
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

	//=============================================================================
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

	//Resturant tables(id, table num, capacity, status)
	//==================================================================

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

}
