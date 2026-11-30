package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/shared/logger"
	"github.com/erickgreco/startup-backend/shared/response"
	"github.com/gin-gonic/gin"
)

// * Convencion de nginx: el cliente cerro la conexion, nadie recibe la respuesta
const statusClientClosedRequest = 499

// * Errores del request HTTP, no llegan al service
var (
	errInvalidReqBody     = &domain.Error{Kind: domain.KindInvalid, Code: "invalid_request_body"}
	errInvalidLeadID      = &domain.Error{Kind: domain.KindInvalid, Code: "invalid_lead_id"}
	errInvalidQuoteID     = &domain.Error{Kind: domain.KindInvalid, Code: "invalid_quote_id"}
	errMissingFilterParam = &domain.Error{Kind: domain.KindInvalid, Code: "missing_filter_param"}
)

type publicError struct {
	status  int
	message string
}

var internalError = publicError{http.StatusInternalServerError, "Ocurrió un error, intenta más tarde"}

// * Unico lugar donde un Kind se convierte en status y mensaje
var publicErrors = map[domain.Kind]publicError{
	domain.KindInternal: internalError,
	domain.KindInvalid:  {http.StatusBadRequest, "Los datos enviados no son válidos"},
	domain.KindNotFound: {http.StatusNotFound, "No se encontró el recurso solicitado"},
	domain.KindConflict: {http.StatusConflict, "La operación no es posible por un conflicto con los datos actuales"},
	domain.KindTimeout:  {http.StatusGatewayTimeout, "La operación tardó demasiado, intenta de nuevo"},
}

/*
Responde cualquier error del handler

  - Log: la cadena completa con su causa
  - Cliente: solo el code y un mensaje generico

! Nunca enviar err.Error() al cliente
*/
func respondError(c *gin.Context, logMsg string, err error) {
	if errors.Is(c.Request.Context().Err(), context.Canceled) {
		logger.Info(logMsg, "reason", "client_closed_request", "err", err)
		c.AbortWithStatus(statusClientClosedRequest)
		return
	}

	// * Lo que no es de dominio se responde como interno
	domainErr, ok := errors.AsType[*domain.Error](err)
	if !ok {
		domainErr = domain.ErrInternal
	}

	public, ok := publicErrors[domainErr.Kind]
	if !ok || domainErr.Kind == domain.KindInternal {
		public, domainErr = internalError, domain.ErrInternal
	}

	if public.status >= http.StatusInternalServerError {
		logger.Error(logMsg, err, "code", domainErr.Code)
	} else {
		logger.Warn(logMsg, "err", err, "code", domainErr.Code)
	}

	response.Error(c, public.status, domainErr.Code, public.message)
}
