package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type Course struct {
	CourseId    string  `json:"name"`
	CourseName  string  `json:"coursename"`
	CoursePrice int     `json:"-"`
	Author      *Author `json:"author"`
}

type Author struct {
	FullName string `json:"fullname"`
	Website  string `json:"website"`
}

// fake db
var DbCourses []Course

// middleware - helpers
func (c *Course) IsEmpty() bool {
	// return c.CourseId == "" && c.CourseName == ""
	return c.CourseName == ""
}

func main() {
	fmt.Println("Hi")
	r := mux.NewRouter()

	//seeding
	DbCourses = append(DbCourses, Course{CourseId: "1", CourseName: "ReactJS", CoursePrice: 299, Author: &Author{FullName: "John Doe", Website: "john.com"}})
	DbCourses = append(DbCourses, Course{CourseId: "2", CourseName: "MERN Stack", CoursePrice: 199, Author: &Author{FullName: "Jane Doe", Website: "jane.com"}})

	//routing
	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/courses", getAllCourses).Methods("GET")
	r.HandleFunc("/courses/{id}",getOneCourse).Methods("GET")
	r.HandleFunc("/course", createOneCourse).Methods("POST")
	r.HandleFunc("/course/{id}", updateOneCourse).Methods("PUT")
	r.HandleFunc("/course/{id}", deleteOneCourse).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":4000",r))
}

//controllers - handlers

//serve home route

func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Welcome to the API</h1>"))
}

func getAllCourses(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all Course")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(DbCourses)
}

func getOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get one Course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for _, course := range DbCourses {
		if course.CourseId == params["id"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("No Course found with given id")
	return
}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("Create one data")
	w.Header().Set("Content-Type", "application/json")
	//what if: body is empty
	if r.Body == nil {
		json.NewEncoder(w).Encode("Please send some data")
		return
	}
	//what if: {}
	var course Course
	_ = json.NewDecoder(r.Body).Decode(&course)
	if course.IsEmpty() {
		json.NewEncoder(w).Encode("No data found in the request")
		return
	}
	//generate unique id, string
	rand.Seed(time.Now().UnixNano())
	course.CourseId = strconv.Itoa(rand.Intn(100))
	DbCourses = append(DbCourses, course)
	json.NewEncoder(w).Encode(course)
	return
}

func updateOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Update one Course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	// Find the course by ID
	for index, course := range DbCourses {
		if course.CourseId == params["id"] {
			// Remove the existing course
			DbCourses = append(DbCourses[:index], DbCourses[index+1:]...)

			// Decode the updated course from the request body
			var updatedCourse Course
			err := json.NewDecoder(r.Body).Decode(&updatedCourse)
			if err != nil {
				http.Error(w, "Invalid request body", http.StatusBadRequest)
				return
			}

			// Set the same CourseId and add the updated course back to the database
			updatedCourse.CourseId = params["id"]
			DbCourses = append(DbCourses, updatedCourse)

			// Respond with the updated course
			json.NewEncoder(w).Encode(updatedCourse)
			return
		}
	}

	// If course not found, send a response
	json.NewEncoder(w).Encode(map[string]string{"error": "Course not found with given id"})
}

func deleteOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Delete one Course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	// Find the course by ID
	for index, course := range DbCourses {
		if course.CourseId == params["id"] {
			// Remove the course from the database
			DbCourses = append(DbCourses[:index], DbCourses[index+1:]...)

			// Respond with a success message
			json.NewEncoder(w).Encode(map[string]string{"message": "Course deleted successfully"})
			return
		}
	}

	// If course not found, send a response
	json.NewEncoder(w).Encode(map[string]string{"error": "Course not found with given id"})
}
