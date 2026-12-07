package quotesmod

type PayMethod string

const (
	Upfront      PayMethod = "upfront"
	Milestone    PayMethod = "milestone"
	UponDelivery PayMethod = "upon_delivery"
	Split        PayMethod = "split"
)

func (p PayMethod) IsValid() bool {
	switch p {
	case Upfront, Milestone, UponDelivery, Split:
		return true
	default:
		return false
	}
}

func (p PayMethod) Translate(lang string) string {
	if lang == "es" {
		switch p {
		case Upfront:
			return "Pago anticipado"
		case Milestone:
			return "Por entregable"
		case UponDelivery:
			return "Contra entrega"
		case Split:
			return "Pago dividido"
		}
	}

	return string(p)
}

type Status string

const (
	Draft     Status = "draft"
	Sent      Status = "sent"
	Accepted  Status = "accepted"
	Rejected  Status = "rejected"
	Expired   Status = "expired"
	Converted Status = "converted"
)

func (s Status) IsValid() bool {
	switch s {
	case Draft, Sent, Accepted, Rejected, Expired, Converted:
		return true
	default:
		return false
	}
}
