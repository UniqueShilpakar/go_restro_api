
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
}
