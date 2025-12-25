package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

var db *sql.DB

/* ---------- Models ---------- */

type Employee struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Salary   int     `json:"salary"`
	DeptID   *int    `json:"dept_id"`
	DeptName *string `json:"dept_name"`
}

type Department struct {
	ID       int    `json:"id"`
	DeptName string `json:"dept_name"`
}

/* ---------- CORS Middleware ---------- */

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

/* ---------- Employee Handlers ---------- */

func getEmployees(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT e.id, e.name, e.email, e.salary, e.dept_id, d.dept_name
		FROM employees e
		LEFT JOIN departments d ON e.dept_id = d.id
	`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var employees []Employee

	for rows.Next() {
		var e Employee
		rows.Scan(&e.ID, &e.Name, &e.Email, &e.Salary, &e.DeptID, &e.DeptName)
		employees = append(employees, e)
	}

	json.NewEncoder(w).Encode(employees)
}

func createEmployee(w http.ResponseWriter, r *http.Request) {
	var e Employee
	json.NewDecoder(r.Body).Decode(&e)

	_, err := db.Exec(
		`INSERT INTO employees (name, email, salary, dept_id)
		 VALUES ($1,$2,$3,$4)`,
		e.Name, e.Email, e.Salary, e.DeptID,
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func updateEmployee(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	var e Employee
	json.NewDecoder(r.Body).Decode(&e)

	_, err := db.Exec(
		`UPDATE employees
		 SET name=$1, email=$2, salary=$3, dept_id=$4
		 WHERE id=$5`,
		e.Name, e.Email, e.Salary, e.DeptID, id,
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func deleteEmployee(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	db.Exec("DELETE FROM employees WHERE id=$1", id)
}

/* ---------- Department Handlers ---------- */

func getDepartments(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT id, dept_name FROM departments")
	defer rows.Close()

	var depts []Department
	for rows.Next() {
		var d Department
		rows.Scan(&d.ID, &d.DeptName)
		depts = append(depts, d)
	}

	json.NewEncoder(w).Encode(depts)
}

func createDepartment(w http.ResponseWriter, r *http.Request) {
	var d Department
	json.NewDecoder(r.Body).Decode(&d)

	if d.DeptName == "" {
		http.Error(w, "Department name required", 400)
		return
	}

	_, err := db.Exec(
		"INSERT INTO departments (dept_name) VALUES ($1)",
		d.DeptName,
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

/* ---------- Dashboard & Report ---------- */

func getDashboard(w http.ResponseWriter, r *http.Request) {
	type Dashboard struct {
		TotalEmployees    int            `json:"total_employees"`
		TotalDepartments  int            `json:"total_departments"`
		AverageSalary     float64        `json:"average_salary"`
		EmployeesPerDept  map[string]int `json:"employees_per_dept"`
	}

	d := Dashboard{
		EmployeesPerDept: make(map[string]int),
	}

	db.QueryRow("SELECT COUNT(*) FROM employees").Scan(&d.TotalEmployees)
	db.QueryRow("SELECT COUNT(*) FROM departments").Scan(&d.TotalDepartments)
	db.QueryRow("SELECT COALESCE(AVG(salary),0) FROM employees").Scan(&d.AverageSalary)

	rows, _ := db.Query(`
		SELECT d.dept_name, COUNT(e.id)
		FROM departments d
		LEFT JOIN employees e ON e.dept_id = d.id
		GROUP BY d.dept_name
	`)
	defer rows.Close()

	for rows.Next() {
		var name string
		var count int
		rows.Scan(&name, &count)
		d.EmployeesPerDept[name] = count
	}

	json.NewEncoder(w).Encode(d)
}

func getReport(w http.ResponseWriter, r *http.Request) {
	deptID := r.URL.Query().Get("dept_id")

	query := `
		SELECT e.id, e.name, e.email, e.salary, e.dept_id, d.dept_name
		FROM employees e
		LEFT JOIN departments d ON e.dept_id = d.id
	`
	args := []interface{}{}
	if deptID != "" {
		query += " WHERE e.dept_id=$1"
		args = append(args, deptID)
	}

	rows, _ := db.Query(query, args...)
	defer rows.Close()

	var employees []Employee
	for rows.Next() {
		var e Employee
		rows.Scan(&e.ID, &e.Name, &e.Email, &e.Salary, &e.DeptID, &e.DeptName)
		employees = append(employees, e)
	}

	json.NewEncoder(w).Encode(employees)
}

/* ---------- Main ---------- */

func main() {
	var err error

	db, err = sql.Open("postgres",
		"user=postgres password=postgres dbname=employee_db sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	// Create tables
	db.Exec(`
		CREATE TABLE IF NOT EXISTS departments (
			id SERIAL PRIMARY KEY,
			dept_name TEXT UNIQUE NOT NULL
		)`)
	db.Exec(`
		CREATE TABLE IF NOT EXISTS employees (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT,
			salary INT,
			dept_id INT REFERENCES departments(id) ON DELETE SET NULL
		)`)

	r := mux.NewRouter()

	// Employee APIs
	r.HandleFunc("/employees", getEmployees).Methods("GET")
	r.HandleFunc("/employees", createEmployee).Methods("POST")
	r.HandleFunc("/employees/{id}", updateEmployee).Methods("PUT")
	r.HandleFunc("/employees/{id}", deleteEmployee).Methods("DELETE")

	// Department APIs
	r.HandleFunc("/departments", getDepartments).Methods("GET")
	r.HandleFunc("/departments", createDepartment).Methods("POST")

	// Dashboard & Report APIs
	r.HandleFunc("/dashboard", getDashboard).Methods("GET")
	r.HandleFunc("/report", getReport).Methods("GET")

	log.Println("🚀 Server running on :8080")
	http.ListenAndServe(":8080", corsMiddleware(r))
}
