package main

import (
	"net/http"
	"password-generator/internal/password"
	"password-generator/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	server.GET("/generate", func(ctx *gin.Context) {
		length := ctx.Query("length")

		if length == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": ""})
			return
		}

		len, err := strconv.Atoi(length)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": ""})
			return
		}

		options := models.Password{
			Length:    len,
			Uppercase: ctx.DefaultQuery("uppercase", "false") == "true",
			Lowercase: ctx.DefaultQuery("lowercase", "false") == "true",
			Digits:    ctx.DefaultQuery("digits", "false") == "true",
			Symbols:   ctx.DefaultQuery("symbols", "false") == "true",
		}

		generated, err := password.Generate(options)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"password": generated})
	})

	server.Run(":8000")
}
