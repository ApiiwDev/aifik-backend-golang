package config

import (
	"database/sql"
	"log"
	"time"
	"os"

	"github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() error {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	db := os.Getenv("DB_NAME")

	cfg := mysql.Config{
		User:                 user,
		Passwd:               pass,
		Net:                  "tcp",
		Addr:                 host,
		DBName:               db,
		ParseTime:            true,
		AllowNativePasswords: true,
	}

	var err error
	DB, err = sql.Open("mysql", cfg.FormatDSN())

	if err != nil {
		log.Fatal("Error config db:", err)
	}

	if err := DB.Ping(); err != nil {
		log.Fatal("Gagal koneksi ke MySQL:", err)
	}

	DB.SetMaxOpenConns(50)
	DB.SetMaxIdleConns(10)
	DB.SetConnMaxLifetime(time.Minute * 3)

	log.Printf("✅ Database Connected Successfully")

	return nil
}