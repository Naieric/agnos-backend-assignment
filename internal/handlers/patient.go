package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"agnos/internal/models"
	"agnos/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterPatientRoutes(rg *gin.RouterGroup, db *pgxpool.Pool) {
	p := rg.Group("/patient")
	p.Use(middleware.JWTMiddleware())
	p.GET("/search", func(c *gin.Context) { searchPatient(c, db) })
}

func searchPatient(c *gin.Context, db *pgxpool.Pool) {
	q := c.Request.URL.Query()
	national := strings.TrimSpace(q.Get("national_id"))
	passport := strings.TrimSpace(q.Get("passport_id"))
	first := strings.TrimSpace(q.Get("first_name"))
	last := strings.TrimSpace(q.Get("last_name"))

	if national == "" && passport == "" && first == "" && last == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one search parameter required"})
		return
	}

	staffHospitalID, ok := c.Get("hospital_id")
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get staff context"})
		return
	}

	hospitalID := staffHospitalID.(int64)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := "SELECT id, first_name, last_name, national_id, passport_id, date_of_birth, phone_number, email, hospital_id FROM patient WHERE hospital_id=$1"
	args := []interface{}{hospitalID}
	idx := 2

	if national != "" {
		query += " AND national_id=$" + strconv.Itoa(idx)
		args = append(args, national)
		idx++
	}
	if passport != "" {
		query += " AND passport_id=$" + strconv.Itoa(idx)
		args = append(args, passport)
		idx++
	}
	if first != "" {
		query += " AND LOWER(first_name) LIKE LOWER($" + strconv.Itoa(idx) + ")"
		args = append(args, "%"+first+"%")
		idx++
	}
	if last != "" {
		query += " AND LOWER(last_name) LIKE LOWER($" + strconv.Itoa(idx) + ")"
		args = append(args, "%"+last+"%")
		idx++
	}

	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	defer rows.Close()

	// response type with plain strings to keep API shape consistent
	type patientResp struct {
		ID          int64     `json:"id"`
		FirstName   string    `json:"first_name"`
		LastName    string    `json:"last_name"`
		NationalID  string    `json:"national_id"`
		PassportID  string    `json:"passport_id"`
		DateOfBirth time.Time `json:"date_of_birth"`
		PhoneNumber string    `json:"phone_number"`
		Email       string    `json:"email"`
		HospitalID  int64     `json:"hospital_id"`
	}

	patients := []patientResp{}
	for rows.Next() {
		var p models.Patient
		var dob time.Time
		if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.NationalID, &p.PassportID, &dob, &p.PhoneNumber, &p.Email, &p.HospitalID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "scan failed"})
			return
		}
		p.DateOfBirth = dob

		// convert nullable fields to plain strings (empty string when NULL)
		nationalStr := ""
		if p.NationalID.Valid {
			nationalStr = p.NationalID.String
		}
		passportStr := ""
		if p.PassportID.Valid {
			passportStr = p.PassportID.String
		}
		phoneStr := ""
		if p.PhoneNumber.Valid {
			phoneStr = p.PhoneNumber.String
		}
		emailStr := ""
		if p.Email.Valid {
			emailStr = p.Email.String
		}

		patients = append(patients, patientResp{
			ID:          p.ID,
			FirstName:   p.FirstName,
			LastName:    p.LastName,
			NationalID:  nationalStr,
			PassportID:  passportStr,
			DateOfBirth: p.DateOfBirth,
			PhoneNumber: phoneStr,
			Email:       emailStr,
			HospitalID:  p.HospitalID,
		})
	}

	c.JSON(http.StatusOK, gin.H{"patients": patients})
}
