package domain

type Recommendation struct {
	Username        string     `json:"username"`
	Name            string     `json:"name"`
	Surname         string     `json:"surname"`
	Age             int        `json:"age"`
	Interests       []Interest `json:"interests"`
	CommonInterests int        `json:"commonInterests"`
	SharedInterests []Interest `json:"sharedInterests"`
}
