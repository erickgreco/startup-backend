package response

import (
	"net/http"

	"github.com/erickgreco/startup-backend/shared/contracts"
	"github.com/gin-gonic/gin"
)

type Response = contracts.APIResponse
type APIError = contracts.APIError

// ! No recibe error para evitar filtrar detalles internos
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, Response{Error: &APIError{
		Code:    code,
		Message: message,
	}})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Response{Data: data})
}

func Ok(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{Data: data})
}

// ** La especificacion HTTP indica que un servidor que responde 204
// ** no debe incluir un body en absoluto
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
