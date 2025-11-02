package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/cartman720/stickermind/internal/models"
	"github.com/cartman720/stickermind/pkg/response"

	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type createUserDTO struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name"  validate:"required,min=2,max=120"`
}

func CreateUser(col *mongo.Collection, v *validator.Validate) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in createUserDTO
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "invalid json")
			return
		}
		if err := v.Struct(in); err != nil {
			response.Error(c, http.StatusUnprocessableEntity, err.Error())
			return
		}

		now := time.Now().UTC()
		u := models.User{
			ID:        primitive.NewObjectID(),
			Email:     in.Email,
			Name:      in.Name,
			CreatedAt: now,
			UpdatedAt: now,
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		_, err := col.InsertOne(ctx, u, &options.InsertOneOptions{})
		if err != nil {
			// Duplicate email?
			if we, ok := err.(mongo.WriteException); ok {
				for _, e := range we.WriteErrors {
					if e.Code == 11000 { // duplicate key
						response.Error(c, http.StatusConflict, "email already exists")
						return
					}
				}
			}
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}

		// Normalize response id as hex string
		out := gin.H{
			"id":         u.ID.Hex(),
			"email":      u.Email,
			"name":       u.Name,
			"created_at": u.CreatedAt,
			"updated_at": u.UpdatedAt,
		}
		response.JSON(c, http.StatusCreated, out)
	}
}

// (Optional) simple GET by id for later:
func GetUser(col *mongo.Collection) gin.HandlerFunc {
	return func(c *gin.Context) {
		idHex := c.Param("id")
		id, err := primitive.ObjectIDFromHex(idHex)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid id")
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		var u models.User
		if err := col.FindOne(ctx, bson.M{"_id": id}).Decode(&u); err != nil {
			if err == mongo.ErrNoDocuments {
				response.Error(c, http.StatusNotFound, "not found")
				return
			}
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		response.JSON(c, http.StatusOK, gin.H{
			"id":         u.ID.Hex(),
			"email":      u.Email,
			"name":       u.Name,
			"created_at": u.CreatedAt,
			"updated_at": u.UpdatedAt,
		})
	}
}
