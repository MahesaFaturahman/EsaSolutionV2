package config

import (
    "database/sql"
    "fmt"
    "log"

    _ "github.com/lib/pq" // PostgreSQL driver
)

var db *sql.DB

func ConnectDatabase() {
    var err error
    connStr := "user=username dbname=mydb sslmode=disable" // Update with your database credentials
    db, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }

    err = db.Ping()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Database connection established")
}

func GetDB() *sql.DB {
    return db
}