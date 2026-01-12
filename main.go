package main

import (
	"Postgres/dbconnection"
	"context"
	"fmt"
	"log"
	"net/http"
	"github.com/joho/godotenv"
	"Postgres/crud"
)
func main()  {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/",func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w,"server running..")
	})

// now use that connection func in main file
conn,err := dbconnection.Datebaseconnectionfunc()
if err != nil {
	log.Fatal(err)
}
defer conn.Close(context.Background())

http.HandleFunc("/getall",crud.GetStudent(conn))
http.HandleFunc("/getonestudent",crud.Getonestudent(conn))
http.HandleFunc("/add",crud.Addstudent(conn))
	http.ListenAndServe(":8080",nil)
}