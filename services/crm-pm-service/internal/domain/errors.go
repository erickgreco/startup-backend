package domain

// * Tipo de problema en terminos del negocio. Cada entrada (HTTP, jobs, etc)
// * lo traduce a su manera, domain no conoce ninguna
type Kind int

const (
	KindInternal Kind = iota // * Valor cero: lo que no se clasifica es interno
	KindInvalid
	KindNotFound
	KindConflict
	KindTimeout
)

/*
Error de negocio

  - Kind: que tipo de problema es, varios errores lo comparten
  - Code: que paso exactamente, unico por error y visible para el cliente

El contexto y la causa se agregan al envolverlo, este error siempre va primero:

	fmt.Errorf("%w: %w", domain.ErrInvalidUnitPrice, err)
*/
type Error struct {
	Kind Kind
	Code string
}

func (e *Error) Error() string {
	return e.Code
}

// TODO: cambiar snake case por string simple

// Generales
var (
	ErrInternal              = &Error{KindInternal, "internal_error"}
	ErrTimeout               = &Error{KindTimeout, "operation_timed_out"}
	ErrAlreadyExists         = &Error{KindConflict, "already_exists"}
	ErrInvalidData           = &Error{KindInvalid, "invalid_data"}
	ErrMissingRequiredFields = &Error{KindInvalid, "missing_required_fields"}
)

// Leads
var (
	ErrLeadNotFound      = &Error{KindNotFound, "lead_not_found"}
	ErrLeadHasQuotes     = &Error{KindConflict, "lead_has_quotes"}
	ErrInvalidLeadSource = &Error{KindInvalid, "invalid_lead_source"}
	ErrInvalidLeadStatus = &Error{KindInvalid, "invalid_lead_status"}
	ErrLeadNotQuotable   = &Error{KindConflict, "lead_not_quotable"}
)

// Quotes
var (
	ErrQuoteNotFound          = &Error{KindNotFound, "quote_not_found"}
	ErrQuoteNotDraft          = &Error{KindConflict, "quote_not_draft"}
	ErrMissingClientData      = &Error{KindInvalid, "missing_client_data"}
	ErrMissingProjectData     = &Error{KindInvalid, "missing_project_data"}
	ErrInvalidProjectDuration = &Error{KindInvalid, "invalid_project_duration"}
	ErrInvalidPaymentMethod   = &Error{KindInvalid, "invalid_payment_method"}
	ErrMissingItems           = &Error{KindInvalid, "missing_items"}
	ErrInvalidQuantity        = &Error{KindInvalid, "invalid_quantity"}
	ErrInvalidUnitPrice       = &Error{KindInvalid, "invalid_unit_price"}
	ErrAmountOutOfRange       = &Error{KindInvalid, "amount_out_of_range"}
)

// User profile
var (
	ErrInvalidName        = &Error{KindInvalid, "invalid_name"}
	ErrInvalidLastName    = &Error{KindInvalid, "invalid_last_name"}
	ErrInvalidEmail       = &Error{KindInvalid, "invalid_email"}
	ErrInvalidPhoneNumber = &Error{KindInvalid, "invalid_phone_number"}
	ErrInvalidLanguage    = &Error{KindInvalid, "invalid_language"}
	ErrInvalidCurrency    = &Error{KindInvalid, "invalid_currency"}
)

// Mail
var (
	ErrMailUnavailable = &Error{KindInternal, "mail_unavailable"}
)
