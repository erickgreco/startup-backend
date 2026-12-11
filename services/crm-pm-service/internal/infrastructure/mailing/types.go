package mailing

// * Tipos propios: El SDK no sale de este archivo
type attachment struct {
	filename string
	content  []byte
}

type mailData struct {
	to             string
	replyTo        string
	subject        string
	templateID     string
	variables      map[string]any
	attachments    []attachment
	idempotencyKey string
}
