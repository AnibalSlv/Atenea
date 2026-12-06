package dto

type Parent struct {
	Name             string `json:"name"`
	ID               int64  `json:"Id"`
	LevelInstruction string `json:"levelInstruction"`
	Occupation       string `json:"occupation"`
	Workplace        string `json:"workplace"`
	AddressWork      string `json:"addressWork"`
	Telf             string `json:"telf"`
	Email            string `json:"email"`
	StreetLeader     string `json:"streetLeader"`
	AddressHome      string `json:"addressHome"`
	AddressVote      string `json:"addressVote"`
}
