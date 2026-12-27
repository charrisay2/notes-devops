package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// healthHandler: GET /api/health — pipeline và monitoring dùng endpoint này.
func healthHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "degraded",
			"db":     "down",
			"time":   time.Now().Format(time.RFC3339),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"db":     "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id không hợp lệ"})
		return 0, false
	}
	return id, true
}

// listNotes: GET /api/notes?q=&tag=&pinned=
func listNotes(c *gin.Context) {
	var pinned *bool
	if p := strings.TrimSpace(c.Query("pinned")); p != "" {
		b, err := strconv.ParseBool(p)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tham số pinned phải là true/false"})
			return
		}
		pinned = &b
	}

	sql, args := BuildListQuery(c.Query("q"), c.Query("tag"), pinned)
	rows, err := pool.Query(c.Request.Context(), sql, args...)
	if err != nil {
		log.Printf("listNotes query error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "không đọc được danh sách ghi chú"})
		return
	}
	defer rows.Close()

	notes := make([]Note, 0)
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.Tags, &n.Pinned, &n.CreatedAt, &n.UpdatedAt); err != nil {
			log.Printf("listNotes scan error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "không đọc được danh sách ghi chú"})
			return
		}
		if n.Tags == nil {
			n.Tags = []string{}
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		log.Printf("listNotes rows error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "không đọc được danh sách ghi chú"})
		return
	}
	c.JSON(http.StatusOK, notes)
}

// getNote: GET /api/notes/:id
func getNote(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var n Note
	err := pool.QueryRow(c.Request.Context(),
		`SELECT id, title, content, tags, pinned, created_at, updated_at FROM notes WHERE id = $1`, id).
		Scan(&n.ID, &n.Title, &n.Content, &n.Tags, &n.Pinned, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "không tìm thấy ghi chú"})
		return
	}
	if err != nil {
		log.Printf("getNote error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "không đọc được ghi chú"})
		return
	}
	if n.Tags == nil {
		n.Tags = []string{}
	}
	c.JSON(http.StatusOK, n)
}

func bindNoteInput(c *gin.Context) (NoteInput, bool) {
	var in NoteInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dữ liệu JSON không hợp lệ"})
		return in, false
	}
	in, err := ValidateNote(in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return in, false
	}
	return in, true
}

// createNote: POST /api/notes
func createNote(c *gin.Context) {
	in, ok := bindNoteInput(c)
	if !ok {
		return
	}
	var n Note
	err := pool.QueryRow(c.Request.Context(),
		`INSERT INTO notes (title, content, tags, pinned) VALUES ($1, $2, $3, $4)
		 RETURNING id, title, content, tags, pinned, created_at, updated_at`,
		in.Title, in.Content, in.Tags, in.Pinned).
		Scan(&n.ID, &n.Title, &n.Content, &n.Tags, &n.Pinned, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		log.Printf("createNote error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "không tạo được ghi chú"})
		return
	}
	if n.Tags == nil {
		n.Tags = []string{}
	}
	notesCreated.Inc()
	notesTotal.Inc()
	c.Header("Location", "/api/notes/"+strconv.FormatInt(n.ID, 10))
	c.JSON(http.StatusCreated, n)
}

// updateNote: PUT /api/notes/:id
func updateNote(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	in, ok := bindNoteInput(c)
	if !ok {
		return
	}
	var n Note
	err := pool.QueryRow(c.Request.Context(),
		`UPDATE notes SET title = $1, content = $2, tags = $3, pinned = $4, updated_at = now()
		 WHERE id = $5
		 RETURNING id, title, content, tags, pinned, created_at, updated_at`,
		in.Title, in.Content, in.Tags, in.Pinned, id).
		Scan(&n.ID, &n.Title, &n.Content, &n.Tags, &n.Pinned, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "không tìm thấy ghi chú"})
		return
	}
	if err != nil {
		log.Printf("updateNote error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "không cập nhật được ghi chú"})
		return
	}
	if n.Tags == nil {
		n.Tags = []string{}
	}
	notesUpdated.Inc()
	c.JSON(http.StatusOK, n)
}

// deleteNote: DELETE /api/notes/:id
func deleteNote(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var deletedID int64
	err := pool.QueryRow(c.Request.Context(), `DELETE FROM notes WHERE id = $1 RETURNING id`, id).Scan(&deletedID)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "không tìm thấy ghi chú"})
		return
	}
	if err != nil {
		log.Printf("deleteNote error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "không xoá được ghi chú"})
		return
	}
	notesDeleted.Inc()
	notesTotal.Dec()
	c.Status(http.StatusNoContent)
}

type tagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// statsHandler: GET /api/stats — số liệu tổng hợp cho giao diện.
func statsHandler(c *gin.Context) {
	var total, pinned int
	if err := pool.QueryRow(c.Request.Context(),
		`SELECT count(*), count(*) FILTER (WHERE pinned) FROM notes`).Scan(&total, &pinned); err != nil {
		log.Printf("stats error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "không đọc được thống kê"})
		return
	}
	rows, err := pool.Query(c.Request.Context(),
		`SELECT tag, count(*) FROM notes, unnest(tags) AS tag GROUP BY tag ORDER BY count(*) DESC, tag`)
	if err != nil {
		log.Printf("stats tags error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "không đọc được thống kê"})
		return
	}
	defer rows.Close()
	tags := make([]tagCount, 0)
	for rows.Next() {
		var t tagCount
		if err := rows.Scan(&t.Tag, &t.Count); err != nil {
			log.Printf("stats scan error: %v", err)
			continue
		}
		tags = append(tags, t)
	}
	c.JSON(http.StatusOK, gin.H{"total": total, "pinned": pinned, "tags": tags})
}
