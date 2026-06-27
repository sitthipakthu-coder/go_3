package crud

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

const (
	host     = "localhost"  // or the Docker service name if running in another container
	port     = 5432         // default PostgreSQL port
	user     = "myuser"     // as defined in docker-compose.yml
	password = "mypassword" // as defined in docker-compose.yml
	dbname   = "postgres"   // as defined in docker-compose.yml
)

var db *sql.DB

func PsqlInfo() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	fmt.Println("Connecting to:", psqlInfo) // เพิ่มเพื่อดู connection string

	sdb, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("sql.Open error:", err)
	}

	db = sdb

	err = db.Ping()
	if err != nil {
		log.Fatal("db.Ping error:", err) // จะเห็น error ตรงนี้
	}

	fmt.Println("connection Database Successful")
}
