package handlers

import (
	"context"
	"net/http"
	"time"

	"agnos/internal/models"
	"agnos/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type CreateStaffRequest struct {
	Username   string `json:"username" binding:"required,alphanum"`
	Password   string `json:"password" binding:"required,min=6"`
	HospitalID int64  `json:"hospital_id" binding:"required"`
}

func RegisterStaffRoutes(rg *gin.RouterGroup, db *pgxpool.Pool) {
	s := rg.Group("/staff")
	s.POST("/create", func(c *gin.Context) { createStaff(c, db) })
	s.POST("/login", func(c *gin.Context) { loginStaff(c, db) })
}

func createStaff(c *gin.Context, db *pgxpool.Pool) {
	var req CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var id int64
	err = db.QueryRow(ctx, "INSERT INTO staff (username, password_hash, hospital_id) VALUES ($1,$2,$3) RETURNING id", req.Username, string(hash), req.HospitalID).Scan(&id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create staff"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func loginStaff(c *gin.Context, db *pgxpool.Pool) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var staff models.Staff
	err := db.QueryRow(ctx, "SELECT id, username, password_hash, hospital_id FROM staff WHERE username=$1", req.Username).Scan(&staff.ID, &staff.Username, &staff.PasswordHash, &staff.HospitalID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(staff.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// create token
	token, err := utils.GenerateJWT(staff.ID, staff.HospitalID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
