package models

// The answers below are built as maps in their handlers; these types only describe them in the Swagger docs.

// ProductRows is the answer of the buyer's personal product lists (recently viewed, buy again, for you, bought
// together).
type ProductRows struct {
	// the page's rows
	Rows []*Product `json:"rows"`
}

// SearchHistoryRows is the answer of the buyer's search history.
type SearchHistoryRows struct {
	// the page's rows
	Rows []*SearchHistory `json:"rows"`
}

// GeocodeResult is the answer of GET /v1/buyer/geocode.
type GeocodeResult struct {
	// the street address at the pin; "" when Google knows none
	Address string `json:"address" example:"Jl. Gatot Subroto No. 1, Medan"`
}

// ReadCount is the answer of PUT .../notifications/read.
type ReadCount struct {
	// how many notifications were marked read
	Read int64 `json:"read" example:"3"`
}
