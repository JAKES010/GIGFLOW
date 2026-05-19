package model

type Gig struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	Freelancer  string  `json:"freelancer"`
	Category    string  `json:"category"`
}
