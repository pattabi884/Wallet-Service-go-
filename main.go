package main

import (
	"database/sql"
	"log"
	"os" // <--- Added this to read system variables

	"github.com/joho/godotenv" // <--- Added this to load the .env file
	_ "github.com/lib/pq"

	"github.com/pattabi/Wallet-Service/api"
	db "github.com/pattabi/Wallet-Service/db/sqlc"
)

func main() {
	// 1. Load the .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2. Get variables from the environment
	dbDriver := "postgres" // This usually stays static
	dbSource := os.Getenv("DB_SOURCE")
	serverAddress := os.Getenv("SERVER_ADDRESS")

	// 3. Connect to the Database
	conn, err := sql.Open(dbDriver, dbSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}

	// 4. create Store
	store := db.NewStore(conn)

	// 5. create Server
	server := api.NewServer(store)

	// 6. Start Server
	err = server.Start(serverAddress)
	if err != nil {
		log.Fatal("cannot start server:", err)
	}
}
