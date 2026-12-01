package authors

type Author struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Input struct {
	Name string `json:"name"`
}
