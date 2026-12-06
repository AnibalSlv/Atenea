package dto

type Withdraw struct {
	ID               int
	StudentFK        Student
	reveiningSchool  string
	AcceptanceLetter byte
	PhysicalLetter   bool
	Reason           string
	EfectiveDate     string
	RetentionDate    string
}
