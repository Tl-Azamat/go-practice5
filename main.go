package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "github.com/lib/pq"
)

type Job struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Company   string    `json:"company"`
	Salary    int       `json:"salary"`
	CreatedAt time.Time `json:"created_at"`
}

type JobsResponse struct {
	Items       []Job `json:"items"`
	NextAfterID *int  `json:"next_after_id,omitempty"`
}

var db *sql.DB

func main() {
	var err error
	connStr := "user=postgres password=5432 dbname=jobsdb sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/jobs", getJobsHandler)
	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func getJobsHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	company := r.URL.Query().Get("company")
	limitStr := r.URL.Query().Get("limit")
	afterIDStr := r.URL.Query().Get("after_id")

	limit := 10 // default
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	query := `
        SELECT id, title, company, salary, created_at
        FROM jobs
    `
	var args []interface{}
	conditions := []string{}

	if company != "" {
		args = append(args, company)
		conditions = append(conditions, fmt.Sprintf("company = $%d", len(args)))
	}

	if afterIDStr != "" {
		afterID, err := strconv.Atoi(afterIDStr)
		if err == nil {
			// Get the created_at of after_id to apply keyset pagination
			var afterCreatedAt time.Time
			err := db.QueryRow("SELECT created_at FROM jobs WHERE id = $1", afterID).Scan(&afterCreatedAt)
			if err == nil {
				args = append(args, afterCreatedAt, afterID)
				conditions = append(conditions, fmt.Sprintf("(created_at < $%d OR (created_at = $%d AND id < $%d))", len(args)-1, len(args)-1, len(args)))
			}
		}
	}

	if len(conditions) > 0 {
		query += " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " AND " + conditions[i]
		}
	}

	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))

	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		var job Job
		if err := rows.Scan(&job.ID, &job.Title, &job.Company, &job.Salary, &job.CreatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jobs = append(jobs, job)
	}

	var nextAfterID *int
	if len(jobs) > 0 {
		lastID := jobs[len(jobs)-1].ID
		nextAfterID = &lastID
	}

	// Calculate query time
	duration := time.Since(start)
	w.Header().Set("X-Query-Time", duration.String())
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(JobsResponse{
		Items:       jobs,
		NextAfterID: nextAfterID,
	})
}
