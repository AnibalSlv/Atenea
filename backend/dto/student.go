package dto

type ParentData struct {
	Name             string `json:"name"`
	ID               int    `json:"Id"`
	LevelInstruction string `json:"levelInstruction"`
	Occupation       string `json:"occupation"`
	Workplace        string `json:"workplace"`
	AddressWork      string `json:"addressWork"`
	Telf             string `json:"telf"`
	Email            string `json:"email"`
}

type Student struct {
	IDSchool       int    `json:"id"`
	Date           string `json:"date"`
	IdSchool       int    `json:"idSchool"`
	Name           string `json:"name"`
	LastName       string `json:"lastName"`
	BirthPlace     string `json:"birthplace"`
	DateBirth      string `json:"dateBirth"`
	Age            int    `json:"age"`
	Nationality    string `json:"nationality"`
	Address        string `json:"address"`
	Grade          string `json:"grade"`
	Section        string `json:"section"`
	Note           string `json:"note"`
	Right          bool   `json:"right"`
	Left           bool   `json:"left"`
	InstitutionOld string `json:"institutionOld"`
	Assistance     int    `json:"assistance"`
	Absence        int    `json:"absence"`

	Fever       string `json:"fever"`
	Allergy     string `json:"allergy"`
	Diagnosis   string `json:"diagnosis"`
	Doctor      string `json:"doctor"`
	DoctorTelf  string `json:"doctorTelf"`
	SupportTeam string `json:"supportTeam"`

	MotherFK         ParentData `json:"mother"`
	FatherFK         ParentData `json:"father"`
	RepresentativeFK ParentData `json:"representative"`

	StreetLeader    string `json:"streetLeader"`
	AddressHome     string `json:"addressHome"`
	AddressVote     string `json:"addressVote"`
	CoupleSituation string `json:"coupleSituation"`

	HomeSituation string `json:"situation"` // Alquilada, Rentada, Otro
	Rooms         int    `json:"rooms"`
	WallsMaterial string `json:"wallsMaterial"`
	RoofMaterial  string `json:"roofMaterial"`

	InhabitantNumber int `json:"inhabitantNumber"`
	InhabitantFamily int `json:"inhabitantFamily"`
	BrothersNumber   int `json:"brothersNumber"`

	Water      bool   `json:"water"`
	Light      bool   `json:"light"`
	Drain      bool   `json:"drain"`
	Telf       bool   `json:"telf"`
	Wifi       bool   `json:"wifi"`
	Cleaning   bool   `json:"cleaning"`
	WaterDrink string `json:"waterDrink"`
	Gas        bool   `json:"gas"`

	Bathrooms    bool `json:"bathrooms"`
	Toilet       bool `json:"toilet"`
	Shower       bool `json:"shower"`
	Sink         bool `json:"sink"`
	CommunityAct bool `json:"communityActv"`
	SchoolAct    bool `json:"schoolAct"`

	PhotoBreastID          bool `json:"photoBreastID"`
	PhotoDadID             bool `json:"photoDadID"`
	PhotoChildren          bool `json:"photoChildren"`
	PhotoMom               bool `json:"photoMom"`
	BirthCertificate       bool `json:"birthCertificate"`
	ProofHealthyChild      bool `json:"proofHealthyChild"`
	InformSpecialCondition bool `json:"informSpecialCondition"`
	Uniform                bool `json:"uniform"`
	ProofVaccine           bool `json:"proofVaccine"`
	SchoolSuplies          bool `json:"schoolSuplies"`
}
