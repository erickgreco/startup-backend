package leadsmod

type Quality string

const (
	High   Quality = "high"
	Medium Quality = "medium"
	Low    Quality = "low"
)

type QualityAnalisis struct {
	Score         float64
	QA            Quality
	Indicators    map[string]float64
	FoundConcepts []string
}

type Status string

const (
	New       Status = "new"
	Quoted    Status = "quoted"
	Converted Status = "converted"
	Lost      Status = "lost"
	Merged    Status = "merged"
)

func (s Status) IsValid() bool {
	switch s {
	case New, Quoted, Converted, Lost, Merged:
		return true
	default:
		return false
	}
}

type Source string

const (
	LandingPage Source = "landing_page"
	Email       Source = "email"
	WsApp       Source = "whatsapp"
	Manual      Source = "manual"
)

func (s Source) IsValid() bool {
	switch s {
	case LandingPage, Email, WsApp, Manual:
		return true
	default:
		return false
	}
}
