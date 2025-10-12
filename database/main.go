package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB
var EncKey = os.Getenv("ENCKEY")

// InitDB connects to MySQL and creates tables if needed
func InitDB() {
	// Replace these values with your MySQL credentials
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DBUSER"),
		os.Getenv("DBPASS"),
		os.Getenv("DBHOST"),
		os.Getenv("DBPORT"),
		os.Getenv("DBNAME"),
	)

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to MySQL:", err)
	}

	// Verify connection
	if err = DB.Ping(); err != nil {
		log.Fatal("Cannot reach MySQL database:", err)
	}
	log.Println("Connected to MySQL database successfully.")

	// Create clusters table if not exists
	createClusterTable := `
	CREATE TABLE IF NOT EXISTS clusters (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL UNIQUE,
		secrets BLOB NOT NULL UNIQUE
	);`
	_, err = DB.Exec(createClusterTable)
	if err != nil {
		log.Fatal("Failed to create clusters table:", err)
	}
}

// ClusterExists checks if a cluster exists by name
func ClusterExists(name string) (bool, error) {
	row := DB.QueryRow("SELECT COUNT(*) FROM clusters WHERE name = ?", name)
	var count int
	err := row.Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// AddCluster inserts a new cluster
func CreateCluster(name string, secrets string) error {
	_, err := DB.Exec("INSERT INTO clusters (name, secrets) VALUES (?, AES_ENCRYPT(?, ? ))", name, secrets, EncKey)
	return err
}
