package money

import "errors"

// * Errores propios del paquete, no conoce los errores de ningun servicio
// * Quien lo usa los traduce a sus errores de dominio con errors.Is
var (
	ErrInvalidFormat   = errors.New("invalid_money_format")
	ErrTooManyDecimals = errors.New("too_many_decimals")
	ErrOutOfRange      = errors.New("money_out_of_range")
	ErrInvalidCurrency = errors.New("invalid_currency_type")
)
