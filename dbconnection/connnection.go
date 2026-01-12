package dbconnection

import (
	"context"
	"fmt"
	"time"
"os"
	"github.com/jackc/pgx/v5"
	
)
func Datebaseconnectionfunc() (*pgx.Conn, error) {
	// context is a standard package (context) that helps manage deadlines, cancellation signals, and request-scoped values across API boundaries and between goroutines. It is widely used in server applications, especially for handling incoming requests, database operations, and distributed systems.

	// context.background ==>It is the starting point for creating new contexts in Go.
// Think of it as a blank, empty context with no timeout, no cancellation, and no extra data.
// It’s like a default or root context that you use when you don’t have any other context to start from.


	ctx,cancel := context.WithTimeout(context.Background(),5*time.Second)
// defer make that relese  close that function and dont forget to leak memory if not conected as this time
	defer cancel()

	// just import Database connectionString from envfile For connection
Databaseconnectionstring := os.Getenv("DB_URL")
if Databaseconnectionstring == "" {
	fmt.Println("Something error in Import from Env file")
}
fmt.Println(os.Getenv("DB_URL"))
// now connect that string 
 
conn,err := pgx.Connect(ctx,Databaseconnectionstring)
if err != nil {
return  nil,err
}
//If ctx is canceled (e.g., due to a timeout), conn.Close(ctx) will forcefully close the connection.
	// verify connection
	if err := conn.Ping(ctx); err != nil {
		conn.Close(context.Background())
		return nil, err
	}

fmt.Println("Database connected succesfully...")
return  conn,nil
}