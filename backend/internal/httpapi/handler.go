package httpapi

import (
	"fmt"
	"net/http"
	"password-generator/internal/password"
	"password-generator/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

type passwordResponse struct {
	Password string `json:"password"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewRouter() http.Handler {
	router := gin.Default()
	router.GET("/generate", func(ctx *gin.Context) {
		ctx.Header("Cache-Control", "no-store")

		rawLength := ctx.Query("length")
		if rawLength == "" {
			ctx.PureJSON(http.StatusBadRequest, errorResponse{Error: "o comprimento da senha é obrigatório"})
			return
		}

		length, err := strconv.Atoi(rawLength)
		if err != nil {
			ctx.PureJSON(http.StatusBadRequest, errorResponse{Error: "o comprimento da senha deve ser um número inteiro"})
			return
		}

		opts := models.Options{Length: length}

		params := []struct {
			name   string
			target *bool
		}{
			{"uppercase", &opts.Uppercase},
			{"lowercase", &opts.Lowercase},
			{"digits", &opts.Digits},
			{"symbols", &opts.Symbols},
		}

		for _, param := range params {
			raw, present := ctx.GetQuery(param.name)
			if !present {
				continue
			}

			value, err := strconv.ParseBool(raw)
			if err != nil {
				ctx.PureJSON(http.StatusBadRequest, errorResponse{
					Error: fmt.Sprintf("o parâmetro '%s' deve ser true ou false, recebido %q", param.name, raw),
				})
				return
			}

			*param.target = value
		}

		password, err := password.Generate(opts)
		if err != nil {
			ctx.PureJSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		ctx.PureJSON(http.StatusOK, passwordResponse{Password: password})
	})

	return router
}
