package dto

type Withdraw struct {
	ID               int
	StudentFK        Student
	ReveiningSchool  string
	AcceptanceLetter []byte
	PhysicalLetter   bool
	Reason           string
	EfectiveDate     string
	RetentionDate    int
}
