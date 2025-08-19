package controller

import (
	"html/template"
	"log"
	"net/http"
)

type Employee struct {
	ID     int
	Name   string
	Salary int
}

type EmployeePage struct {
	Title     string
	Employees []Employee
}

func HomePageHandler(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("Welcome to the Home Page!"))

}

func CodePageHandler(w http.ResponseWriter, r *http.Request) {
	data := EmployeePage{
		Title: "Code Employees Page",
		Employees: []Employee{
			{ID: 1, Name: "Moatz", Salary: 5000},
			{ID: 2, Name: "Nage", Salary: 4000},
			{ID: 3, Name: "Abdalla", Salary: 3000},
		},
	}
	temp, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		log.Fatal("Error parsing template:", err)
	}
	temp.Execute(w, data)
}
