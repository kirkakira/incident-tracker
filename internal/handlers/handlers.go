package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"incident-tracker/internal/db"
	"incident-tracker/internal/models"
)

// getUserFromHeader - приватная вспомогательная функция (остаётся с маленькой буквы)
func getUserFromHeader(r *http.Request) (*models.User, error) {
	userIDStr := r.Header.Get("X-User-Id")
	if userIDStr == "" {
		return nil, &models.APIError{Status: http.StatusUnauthorized, Message: "Missing X-User-Id header"}
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return nil, &models.APIError{Status: http.StatusBadRequest, Message: "Invalid user ID"}
	}

	var user models.User
	err = db.DB.Get(&user, "SELECT id, name, role FROM users WHERE id = $1", userID)
	if err != nil {
		return nil, &models.APIError{Status: http.StatusUnauthorized, Message: "User not found"}
	}

	return &user, nil
}

// checkRole - приватная вспомогательная функция
func checkRole(user *models.User, allowedRoles ...string) bool {
	for _, role := range allowedRoles {
		if user.Role == role {
			return true
		}
	}
	return false
}

// 👇 ПУБЛИЧНЫЕ ФУНКЦИИ (с заглавной буквы) - ДОСТУПНЫ ИЗ main.go

func GetUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, name, role FROM users")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Role); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(users)
}

func CreateIncident(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	if !checkRole(user, "admin", "operator", "employee") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var req models.CreateIncidentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.Title == "" || req.Description == "" {
		http.Error(w, "Title and description are required", http.StatusBadRequest)
		return
	}

	if req.Priority != "low" && req.Priority != "medium" && req.Priority != "high" {
		http.Error(w, "Priority must be low, medium or high", http.StatusBadRequest)
		return
	}

	var incidentID int
	err = db.DB.QueryRow(`
		INSERT INTO incidents (title, description, status, priority, created_by, created_at, updated_at)
		VALUES ($1, $2, 'new', $3, $4, NOW(), NOW())
		RETURNING id
	`, req.Title, req.Description, req.Priority, user.ID).Scan(&incidentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var incident models.Incident
	err = db.DB.Get(&incident, "SELECT * FROM incidents WHERE id = $1", incidentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(incident)
}

func GetIncidents(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	_ = user

	status := r.URL.Query().Get("status")
	priority := r.URL.Query().Get("priority")
	assigneeIDStr := r.URL.Query().Get("assignee_id")
	title := r.URL.Query().Get("title")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	offset := 0
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	query := `
		SELECT i.id, i.title, i.description, i.status, i.priority, i.created_by, i.assignee_id, i.created_at, i.updated_at,
		       u1.name as creator_name, u2.name as assignee_name
		FROM incidents i
		LEFT JOIN users u1 ON i.created_by = u1.id
		LEFT JOIN users u2 ON i.assignee_id = u2.id
		WHERE 1=1
	`
	countQuery := "SELECT COUNT(*) FROM incidents i WHERE 1=1"
	args := []interface{}{}
	argCounter := 1

	if status != "" {
		query += " AND i.status = $" + strconv.Itoa(argCounter)
		countQuery += " AND status = $" + strconv.Itoa(argCounter)
		args = append(args, status)
		argCounter++
	}
	if priority != "" {
		query += " AND i.priority = $" + strconv.Itoa(argCounter)
		countQuery += " AND priority = $" + strconv.Itoa(argCounter)
		args = append(args, priority)
		argCounter++
	}
	if assigneeIDStr != "" {
		assigneeID, err := strconv.Atoi(assigneeIDStr)
		if err == nil {
			query += " AND i.assignee_id = $" + strconv.Itoa(argCounter)
			countQuery += " AND assignee_id = $" + strconv.Itoa(argCounter)
			args = append(args, assigneeID)
			argCounter++
		}
	}
	if title != "" {
		query += " AND i.title ILIKE $" + strconv.Itoa(argCounter)
		countQuery += " AND title ILIKE $" + strconv.Itoa(argCounter)
		args = append(args, "%"+title+"%")
		argCounter++
	}

	query += " ORDER BY i.created_at DESC LIMIT $" + strconv.Itoa(argCounter) + " OFFSET $" + strconv.Itoa(argCounter+1)
	args = append(args, limit, offset)

	var incidents []struct {
		models.Incident
		CreatorName  *string `db:"creator_name"`
		AssigneeName *string `db:"assignee_name"`
	}

	err = db.DB.Select(&incidents, query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var total int
	err = db.DB.Get(&total, countQuery, args[:argCounter-1]...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type IncidentResponse struct {
		models.Incident
		CreatorName  *string `json:"creator_name"`
		AssigneeName *string `json:"assignee_name"`
	}

	respIncidents := make([]IncidentResponse, len(incidents))
	for i, inc := range incidents {
		respIncidents[i] = IncidentResponse{
			Incident:     inc.Incident,
			CreatorName:  inc.CreatorName,
			AssigneeName: inc.AssigneeName,
		}
	}

	response := map[string]interface{}{
		"incidents": respIncidents,
		"total":     total,
	}

	json.NewEncoder(w).Encode(response)
}

func GetIncident(w http.ResponseWriter, r *http.Request) {
	_, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid incident ID", http.StatusBadRequest)
		return
	}

	var incident struct {
		models.Incident
		CreatorName  *string `db:"creator_name"`
		AssigneeName *string `db:"assignee_name"`
	}

	err = db.DB.Get(&incident, `SELECT i.*, u1.name as creator_name, u2.name as assignee_name FROM incidents i LEFT JOIN users u1 ON i.created_by = u1.id LEFT JOIN users u2 ON i.assignee_id = u2.id WHERE i.id = $1`, id)
	if err != nil {
		http.Error(w, "Incident not found", http.StatusNotFound)
		return
	}

	type IncidentResponse struct {
		models.Incident
		CreatorName  *string `json:"creator_name"`
		AssigneeName *string `json:"assignee_name"`
	}

	resp := IncidentResponse{
		Incident:     incident.Incident,
		CreatorName:  incident.CreatorName,
		AssigneeName: incident.AssigneeName,
	}

	json.NewEncoder(w).Encode(resp)
}

func UpdateIncident(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid incident ID", http.StatusBadRequest)
		return
	}

	var incident models.Incident
	err = db.DB.Get(&incident, "SELECT * FROM incidents WHERE id = $1", id)
	if err != nil {
		http.Error(w, "Incident not found", http.StatusNotFound)
		return
	}

	var req models.UpdateIncidentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.Status != "" {
		if !checkRole(user, "admin", "operator") {
			http.Error(w, "Only operator or admin can change status", http.StatusForbidden)
			return
		}
		if !validateStatusTransition(incident.Status, req.Status) {
			http.Error(w, "Invalid status transition", http.StatusBadRequest)
			return
		}
		incident.Status = req.Status
	}

	if req.Title != nil || req.Description != nil {
		if incident.Status != "new" {
			http.Error(w, "Incident can be edited only in 'new' status", http.StatusBadRequest)
			return
		}
		if !checkRole(user, "admin", "operator", "employee") || (user.Role != "admin" && user.ID != *incident.CreatedBy) {
			http.Error(w, "Not authorized to edit this incident", http.StatusForbidden)
			return
		}
		if req.Title != nil && *req.Title != "" {
			incident.Title = *req.Title
		}
		if req.Description != nil && *req.Description != "" {
			incident.Description = *req.Description
		}
	}

	incident.UpdatedAt = time.Now()

	_, err = db.DB.Exec(`
		UPDATE incidents SET title=$1, description=$2, status=$3, priority=$4, assignee_id=$5, updated_at=$6
		WHERE id=$7
	`, incident.Title, incident.Description, incident.Status, incident.Priority, incident.AssigneeID, incident.UpdatedAt, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(incident)
}

func DeleteIncident(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	if user.Role != "admin" {
		http.Error(w, "Only admin can delete incidents", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid incident ID", http.StatusBadRequest)
		return
	}

	_, err = db.DB.Exec("DELETE FROM incidents WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func AssignIncident(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	if !checkRole(user, "admin", "operator") {
		http.Error(w, "Only operator or admin can assign", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid incident ID", http.StatusBadRequest)
		return
	}

	var req models.AssignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var exists bool
	err = db.DB.Get(&exists, "SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)", req.AssigneeID)
	if err != nil || !exists {
		http.Error(w, "User not found", http.StatusBadRequest)
		return
	}

	_, err = db.DB.Exec("UPDATE incidents SET assignee_id=$1, updated_at=NOW() WHERE id=$2", req.AssigneeID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func AddComment(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	incidentID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid incident ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.Text == "" {
		http.Error(w, "Comment text is required", http.StatusBadRequest)
		return
	}

	var commentID int
	err = db.DB.QueryRow(`
		INSERT INTO incident_comments (incident_id, user_id, text, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id
	`, incidentID, user.ID, req.Text).Scan(&commentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var comment models.IncidentComment
	err = db.DB.Get(&comment, "SELECT * FROM incident_comments WHERE id = $1", commentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(comment)
}

func GetComments(w http.ResponseWriter, r *http.Request) {
	_, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	incidentID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid incident ID", http.StatusBadRequest)
		return
	}

	var comments []struct {
		models.IncidentComment
		UserName *string `db:"user_name"`
	}

	err = db.DB.Select(&comments, `SELECT c.*, u.name as user_name FROM incident_comments c LEFT JOIN users u ON c.user_id = u.id WHERE c.incident_id = $1 ORDER BY c.created_at ASC`, incidentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type CommentResponse struct {
		models.IncidentComment
		UserName *string `json:"user_name"`
	}

	resp := make([]CommentResponse, len(comments))
	for i, c := range comments {
		resp[i] = CommentResponse{
			IncidentComment: c.IncidentComment,
			UserName:        c.UserName,
		}
	}

	json.NewEncoder(w).Encode(resp)
}

func DeleteComment(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	commentID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	var comment models.IncidentComment
	err = db.DB.Get(&comment, "SELECT * FROM incident_comments WHERE id = $1", commentID)
	if err != nil {
		http.Error(w, "Comment not found", http.StatusNotFound)
		return
	}

	if comment.UserID == nil || (*comment.UserID != user.ID && user.Role != "admin") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	_, err = db.DB.Exec("DELETE FROM incident_comments WHERE id = $1", commentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// validateStatusTransition - приватная вспомогательная функция
func validateStatusTransition(current, new string) bool {
	transitions := map[string][]string{
		"new":         {"in_progress"},
		"in_progress": {"new", "resolved"},
		"resolved":    {"in_progress", "closed"},
		"closed":      {"resolved"},
	}

	allowed, ok := transitions[current]
	if !ok {
		return false
	}

	for _, s := range allowed {
		if s == new {
			return true
		}
	}
	return false
}