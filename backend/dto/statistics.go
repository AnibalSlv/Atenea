package dto

// StatisticsFilter agrupa los filtros comunes del módulo de Estadísticas.
// Campos vacíos o en 0 significan "sin filtro" (todos).
type StatisticsFilter struct {
	Grade   string `json:"grade"`   // ej. "1ra Sala", "1er Grado"
	Section string `json:"section"` // ej. "A", "B", "C", "D"
	Year    int    `json:"year"`
	Month   int    `json:"month"`  // 1-12
	Week    int    `json:"week"`   // 1-5 dentro del mes (0 = todo el mes)
	Period  string `json:"period"` // ej. "2026-2027" (para no reinscritos)
}

// GenderCount reutiliza el desglose Varones / Hembras / Total.
type GenderCount struct {
	Males   int `json:"males"`
	Females int `json:"females"`
	Total   int `json:"total"`
}

// DailyAttendance representa un día hábil (lunes a viernes).
type DailyAttendance struct {
	Date    string      `json:"date"`    // YYYY-MM-DD
	Weekday string      `json:"weekday"` // "Lunes" .. "Viernes"
	Present GenderCount `json:"present"`
	Absent  GenderCount `json:"absent"`
}

// WeeklyAttendance resume una semana de lunes a viernes.
type WeeklyAttendance struct {
	WeekNumber int               `json:"weekNumber"` // 1-5
	StartDate  string            `json:"startDate"`  // YYYY-MM-DD
	EndDate    string            `json:"endDate"`    // YYYY-MM-DD
	Days       []DailyAttendance `json:"days"`
	Total      GenderCount       `json:"total"`
}

// ClassroomAttendanceRow muestra el resumen de un aula en el periodo filtrado.
// Los punteros *float64 devuelven null (casilla vacía) cuando el divisor es 0.
type ClassroomAttendanceRow struct {
	ClassroomID    int         `json:"classroomId"`
	Grade          string      `json:"grade"`
	Section        string      `json:"section"`
	Enrolled       GenderCount `json:"enrolled"`
	TotalAttend    GenderCount `json:"totalAttendance"`
	Average        *float64    `json:"average"`    // total asistencias / días hábiles
	Percentage     *float64    `json:"percentage"` // asistencia media * 100 / inscripción
	AverageMales   *float64    `json:"averageMales"`
	AverageFemales *float64    `json:"averageFemales"`
	PctMales       *float64    `json:"percentageMales"`
	PctFemales     *float64    `json:"percentageFemales"`
}

// MonthlyAttendanceReport es la respuesta completa de la pestaña Asistencia.
type MonthlyAttendanceReport struct {
	Year        int                      `json:"year"`
	Month       int                      `json:"month"`
	WorkingDays int                      `json:"workingDays"`
	Rows        []ClassroomAttendanceRow `json:"rows"`
	Weeks       []WeeklyAttendance       `json:"weeks"`
	Totals      GenderCount              `json:"totals"`
}

// EnrollmentItem representa un ingreso en un mes y sección (students.date).
type EnrollmentItem struct {
	IDSchool   int    `json:"idSchool"`
	Name       string `json:"name"`
	LastName   string `json:"lastName"`
	Gender     string `json:"gender"`
	Date       string `json:"date"`
	BirthDate  string `json:"birthDate"`
	Grade      string `json:"grade"`
	Section    string `json:"section"`
	Dependency string `json:"dependency"` // students.institution_old
	Reason     string `json:"reason"`
}

// EnrollmentsReport agrupa la lista y totales de ingresos del mes.
type EnrollmentsReport struct {
	Year   int              `json:"year"`
	Month  int              `json:"month"`
	Items  []EnrollmentItem `json:"items"`
	Totals GenderCount      `json:"totals"`
}

// WithdrawalItem representa un retiro registrado en withdraw (withdraw.efective_date).
type WithdrawalItem struct {
	WithdrawID      int    `json:"withdrawId"`
	IDSchool        int    `json:"idSchool"`
	Name            string `json:"name"`
	LastName        string `json:"lastName"`
	Gender          string `json:"gender"`
	BirthDate       string `json:"birthDate"`
	Grade           string `json:"grade"`
	Section         string `json:"section"`
	EffectiveDate   string `json:"effectiveDate"`
	Reason          string `json:"reason"`
	ReceivingSchool string `json:"receivingSchool"`
}

// WithdrawalsReport agrupa la lista y totales de retiros del mes.
type WithdrawalsReport struct {
	Year   int              `json:"year"`
	Month  int              `json:"month"`
	Items  []WithdrawalItem `json:"items"`
	Totals GenderCount      `json:"totals"`
}

// NonReenrolledItem representa un alumno del periodo anterior sin inscripción en el actual.
type NonReenrolledItem struct {
	IDSchool        int    `json:"idSchool"`
	Name            string `json:"name"`
	LastName        string `json:"lastName"`
	Gender          string `json:"gender"`
	PreviousPeriod  string `json:"previousPeriod"`
	PreviousGrade   string `json:"previousGrade"`
	PreviousSection string `json:"previousSection"`
}

// NonReenrolledReport agrupa la lista y totales de no reinscritos.
type NonReenrolledReport struct {
	PreviousPeriod string              `json:"previousPeriod"`
	CurrentPeriod  string              `json:"currentPeriod"`
	Items          []NonReenrolledItem `json:"items"`
	Totals         GenderCount         `json:"totals"`
}

// AgeCount agrupa la matrícula por edad y género para el cuadro de edades del formato.
type AgeCount struct {
	Age     int `json:"age"`
	Males   int `json:"males"`
	Females int `json:"females"`
}

// MonthlyFormatDailyItem resume la asistencia de un día del mes para FormatoAsistencia.
type MonthlyFormatDailyItem struct {
	Day     int `json:"day"`
	Males   int `json:"males"`
	Females int `json:"females"`
}

// MonthlyFormatReport contiene los datos del formato mensual imprimible.
// WorkingDaysDisplay y Signature quedan siempre vacíos ("") al imprimirse.
type MonthlyFormatReport struct {
	Year               int                      `json:"year"`
	Month              int                      `json:"month"`
	MonthName          string                   `json:"monthName"`
	Grade              string                   `json:"grade"`
	Section            string                   `json:"section"`
	WorkingDaysDisplay string                   `json:"workingDaysDisplay"` // siempre ""
	Signature          string                   `json:"signature"`          // siempre ""
	Enrolled           GenderCount              `json:"enrolled"`
	EndOfMonth         GenderCount              `json:"endOfMonth"`
	TotalEnrollments   GenderCount              `json:"totalEnrollments"`
	TotalWithdrawals   GenderCount              `json:"totalWithdrawals"`
	DailyAttendance    []MonthlyFormatDailyItem `json:"dailyAttendance"`
	AgeDistribution    []AgeCount               `json:"ageDistribution"`
	Enrollments        []EnrollmentItem         `json:"enrollments"`
	Withdrawals        []WithdrawalItem         `json:"withdrawals"`
	AverageMales       *float64                 `json:"averageMales"`
	AverageFemales     *float64                 `json:"averageFemales"`
	AverageTotal       *float64                 `json:"averageTotal"`
	PctMales           *float64                 `json:"percentageMales"`
	PctFemales         *float64                 `json:"percentageFemales"`
	PctTotal           *float64                 `json:"percentageTotal"`
}
