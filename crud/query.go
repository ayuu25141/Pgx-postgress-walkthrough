package crud

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"net/http"

	"github.com/jackc/pgx/v5"
)

// make struct to send response in json encode
type Student struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Valid bool   `json:"valid"`
}

func GetStudent(conn *pgx.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
//  use query for  Fetch multiple rows 
		rows, err := conn.Query(
			context.Background(),
			"SELECT id, name, age, valid FROM student",
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()
// var for store value in struct
		var students []Student

		// run loop for all records
		for rows.Next() {
			var s Student
			err := rows.Scan(&s.ID, &s.Name, &s.Age, &s.Valid)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			// store in Map of students
			students = append(students, s)
		}
// send as response in header of recoreds data
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(students)
	}
}
func Getonestudent(conn *pgx.Conn) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
      
     
var studentID = 1;
        // Check database connection
        err := conn.Ping(context.Background())
        if err != nil {
            log.Printf("Database connection failed: %v", err)
            http.Error(w, "Database connection error", http.StatusInternalServerError)
            return
        }
fmt.Println("id is: ",studentID)
        // Query the database
        var singlestudent Student
		// use queryROw for fetch single row they return whole fields need to store them
        err = conn.QueryRow(
            context.Background(),
            "SELECT  id,name,age,valid FROM student WHERE id = $1", studentID,
        ).Scan(
            &singlestudent.ID,
            &singlestudent.Name,
            &singlestudent.Age,
            &singlestudent.Valid,
        )

        // Handle errors
        if err != nil {
            log.Printf("Error fetching student: %v", err)
            http.Error(w, "student not found", http.StatusNotFound)
            return
        }

        // Return the student as JSON
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(singlestudent)
    }
}

func Addstudent(conn *pgx.Conn)http.HandlerFunc{
	return  func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w,"Method not allow",401)
			return 
		}
		var studentinsert Student
// need json to struct body

err := json.NewDecoder(r.Body).Decode(&studentinsert)
if err != nil {
	http.Error(w,"invalid json body",401)
	return 
}
defer r.Body.Close()



commandTag,err := conn.Exec(context.Background(),"insert into student(name,age,valid)values($1,$2,$3)",studentinsert.Name,studentinsert.Age,studentinsert.Valid)

if err != nil {
	http.Error(w,"error in insert",401)
	return 
}

// as per choice make reponse body
reponse := map[string]any{
	"Message" : "student create successfully",
	"rows" : commandTag.RowsAffected(),
}

// return josn info

w.Header().Set("Content-Type","application/json")
w.WriteHeader(http.StatusCreated)
json.NewEncoder(w).Encode(reponse)


	}

}