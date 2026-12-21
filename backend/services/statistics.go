package services

import (
	"atenea/backend/dto"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ErrSchoolPeriodNotDefined se devuelve mientras no exista tabla/columna de periodo escolar.
var ErrSchoolPeriodNotDefined = errors.New("[Err_School_Period_Not_Defined]: falta acordar e implementar la tabla de periodo escolar e historial de inscripciones en la base de datos")

// StatisticsService expone consultas de SOLO LECTURA para el módulo de Estadísticas.
type StatisticsService struct {
	db *sql.DB
}

func NewStatisticsService(db *sql.DB) *StatisticsService {
	return &StatisticsService{db: db}
}

// ------------------------------ Helpers puros ---------------------------------

var spanishMonths = [12]string{
	"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
	"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
}

var spanishWeekdays = map[time.Weekday]string{
	time.Monday:    "Lunes",
	time.Tuesday:   "Martes",
	time.Wednesday: "Miércoles",
	time.Thursday:  "Jueves",
	time.Friday:    "Viernes",
}

func validateYearMonth(year, month int) error {
	if year < 2000 || year > 2100 {
		return fmt.Errorf("[Err_Invalid_Year]: año no válido (%d)", year)
	}
	if month < 1 || month > 12 {
		return fmt.Errorf("[Err_Invalid_Month]: mes no válido (%d)", month)
	}
	return nil
}

func classifyGender(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "varón", "varon", "m", "masculino", "niño", "nino":
		return "M"
	case "hembra", "f", "femenino", "niña", "nina":
		return "F"
	default:
		return ""
	}
}

func isPresentStatus(raw string) (present bool, recognized bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "presente", "p", "asistio", "asistió", "asistencia", "1", "true":
		return true, true
	case "ausente", "a", "inasistente", "inasistencia", "falta", "0", "false":
		return false, true
	default:
		return false, false
	}
}

func parseStatDate(raw string) (time.Time, bool) {
	val := strings.TrimSpace(raw)
	if val == "" {
		return time.Time{}, false
	}

	layouts := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		time.RFC3339,
		"02/01/2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, val); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func calcAverage(total int, workingDays int) *float64 {
	if workingDays <= 0 {
		return nil
	}
	v := float64(total) / float64(workingDays)
	return &v
}

func calcPercentage(avg *float64, enrolled int) *float64 {
	if avg == nil || enrolled <= 0 {
		return nil
	}
	v := (*avg * 100.0) / float64(enrolled)
	return &v
}

type monthWeek struct {
	number    int
	startDate string
	endDate   string
	days      []time.Time
}

func buildMonthWeeks(year, month int) []monthWeek {
	lastDay := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	var weeks []monthWeek
	var current *monthWeek

	for day := 1; day <= lastDay; day++ {
		t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		wd := t.Weekday()
		if wd == time.Saturday || wd == time.Sunday {
			continue
		}
		if current == nil || wd == time.Monday {
			weeks = append(weeks, monthWeek{
				number:    len(weeks) + 1,
				startDate: t.Format("2006-01-02"),
				endDate:   t.Format("2006-01-02"),
			})
			current = &weeks[len(weeks)-1]
		}
		current.endDate = t.Format("2006-01-02")
		current.days = append(current.days, t)
	}

	return weeks
}

func addClassroomFilter(where []string, args []any, grade, section string) ([]string, []any) {
	if g := strings.TrimSpace(grade); g != "" {
		where = append(where, `LOWER(c."grade") = LOWER(?)`)
		args = append(args, g)
	}
	if s := strings.TrimSpace(section); s != "" {
		where = append(where, `UPPER(c."section") = UPPER(?)`)
		args = append(args, s)
	}
	return where, args
}

func addGender(gc *dto.GenderCount, gender string) {
	switch classifyGender(gender) {
	case "M":
		gc.Males++
		gc.Total++
	case "F":
		gc.Females++
		gc.Total++
	}
}

// ------------------------------ Operaciones SQL (SOLO LECTURA) ----------------

func (s *StatisticsService) queryFilteredClassrooms(ctx context.Context, grade, section string) ([]dto.Classroom, error) {
	var where []string
	var args []any
	where, args = addClassroomFilter(where, args, grade, section)

	query := `SELECT c."ID", c."grade", c."section", c."quotas" FROM "classroom" c`
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, ` AND `)
	}
	query += ` ORDER BY c."ID" ASC;`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("[Err_Query_Classrooms_Stats]: %w", err)
	}
	defer rows.Close()

	var result []dto.Classroom
	for rows.Next() {
		var c dto.Classroom
		if err := rows.Scan(&c.ID, &c.Grade, &c.Section, &c.Quotas); err != nil {
			return nil, fmt.Errorf("[Err_Scan_Classroom_Stats]: %w", err)
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func (s *StatisticsService) queryActiveEnrollmentByClassroom(ctx context.Context, grade, section string) (map[int]dto.GenderCount, error) {
	where := []string{`COALESCE(st."state", 1) != 0`}
	var args []any
	where, args = addClassroomFilter(where, args, grade, section)

	query := `
		SELECT st."classroom", st."gender"
		FROM "students" st
		INNER JOIN "classroom" c ON c."ID" = st."classroom"
		WHERE ` + strings.Join(where, ` AND `) + `;`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("[Err_Query_Enrollment_Stats]: %w", err)
	}
	defer rows.Close()

	counts := make(map[int]dto.GenderCount)
	for rows.Next() {
		var classroomID int
		var gender string
		if err := rows.Scan(&classroomID, &gender); err != nil {
			return nil, fmt.Errorf("[Err_Scan_Enrollment_Stats]: %w", err)
		}
		gc := counts[classroomID]
		addGender(&gc, gender)
		counts[classroomID] = gc
	}
	return counts, rows.Err()
}

type attendanceRow struct {
	classroomID int
	gender      string
	date        string
	status      string
}

func (s *StatisticsService) queryAttendanceRows(ctx context.Context, startDate, endDate, grade, section string) ([]attendanceRow, error) {
	where := []string{`a."date" >= ?`, `a."date" <= ?`}
	args := []any{startDate, endDate}
	where, args = addClassroomFilter(where, args, grade, section)

	query := `
		SELECT st."classroom", st."gender", a."date", a."status"
		FROM "attendance" a
		INNER JOIN "students" st ON st."ID_school" = a."student_fk"
		INNER JOIN "classroom" c ON c."ID" = st."classroom"
		WHERE ` + strings.Join(where, ` AND `) + `
		ORDER BY a."date" ASC;`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("[Err_Query_Attendance_Stats]: %w", err)
	}
	defer rows.Close()

	var result []attendanceRow
	for rows.Next() {
		var r attendanceRow
		if err := rows.Scan(&r.classroomID, &r.gender, &r.date, &r.status); err != nil {
			return nil, fmt.Errorf("[Err_Scan_Attendance_Stats]: %w", err)
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (s *StatisticsService) queryAgeDistribution(ctx context.Context, grade, section string) ([]dto.AgeCount, error) {
	where := []string{`COALESCE(st."state", 1) != 0`}
	var args []any
	where, args = addClassroomFilter(where, args, grade, section)

	query := `
		SELECT st."age", st."gender"
		FROM "students" st
		INNER JOIN "classroom" c ON c."ID" = st."classroom"
		WHERE ` + strings.Join(where, ` AND `) + `;`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("[Err_Query_Age_Stats]: %w", err)
	}
	defer rows.Close()

	byAge := make(map[int]*dto.AgeCount)
	for rows.Next() {
		var age int
		var gender string
		if err := rows.Scan(&age, &gender); err != nil {
			return nil, fmt.Errorf("[Err_Scan_Age_Stats]: %w", err)
		}
		ac, ok := byAge[age]
		if !ok {
			ac = &dto.AgeCount{Age: age}
			byAge[age] = ac
		}
		switch classifyGender(gender) {
		case "M":
			ac.Males++
		case "F":
			ac.Females++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	ages := make([]int, 0, len(byAge))
	for age := range byAge {
		ages = append(ages, age)
	}
	sort.Ints(ages)

	result := make([]dto.AgeCount, 0, len(ages))
	for _, age := range ages {
		result = append(result, *byAge[age])
	}
	return result, nil
}

// ------------------------------ Métodos públicos ------------------------------

// GetAttendanceReport calcula la asistencia por aula/grado, por mes y por semana (lunes a viernes).
func (s *StatisticsService) GetAttendanceReport(filter dto.StatisticsFilter) (dto.MonthlyAttendanceReport, error) {
	if err := validateYearMonth(filter.Year, filter.Month); err != nil {
		return dto.MonthlyAttendanceReport{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	classrooms, err := s.queryFilteredClassrooms(ctx, filter.Grade, filter.Section)
	if err != nil {
		return dto.MonthlyAttendanceReport{}, err
	}

	enrolledMap, err := s.queryActiveEnrollmentByClassroom(ctx, filter.Grade, filter.Section)
	if err != nil {
		return dto.MonthlyAttendanceReport{}, err
	}

	allWeeks := buildMonthWeeks(filter.Year, filter.Month)
	if filter.Week < 0 || filter.Week > len(allWeeks) {
		return dto.MonthlyAttendanceReport{}, fmt.Errorf("[Err_Invalid_Week]: semana no válida (%d)", filter.Week)
	}

	firstDay := fmt.Sprintf("%04d-%02d-01", filter.Year, filter.Month)
	lastDayNum := time.Date(filter.Year, time.Month(filter.Month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	lastDay := fmt.Sprintf("%04d-%02d-%02d", filter.Year, filter.Month, lastDayNum)

	attRows, err := s.queryAttendanceRows(ctx, firstDay, lastDay, filter.Grade, filter.Section)
	if err != nil {
		return dto.MonthlyAttendanceReport{}, err
	}

	// Mapa de fechas hábiles permitidas según filtro de semana (0 = todo el mes)
	activeWeekDates := make(map[string]bool)
	for _, w := range allWeeks {
		if filter.Week != 0 && w.number != filter.Week {
			continue
		}
		for _, d := range w.days {
			activeWeekDates[d.Format("2006-01-02")] = true
		}
	}

	// Fechas que realmente tuvieron registros dentro del mes (lunes a viernes)
	dailyPresent := make(map[string]dto.GenderCount)
	dailyAbsent := make(map[string]dto.GenderCount)
	byClassroom := make(map[int]dto.GenderCount)
	activeDatesWithData := make(map[string]bool)

	for _, r := range attRows {
		parsed, ok := parseStatDate(r.date)
		if !ok {
			continue
		}
		wd := parsed.Weekday()
		if wd == time.Saturday || wd == time.Sunday {
			continue
		}
		dateKey := parsed.Format("2006-01-02")

		present, recognized := isPresentStatus(r.status)
		if !recognized {
			continue
		}

		if present {
			dp := dailyPresent[dateKey]
			addGender(&dp, r.gender)
			dailyPresent[dateKey] = dp
		} else {
			da := dailyAbsent[dateKey]
			addGender(&da, r.gender)
			dailyAbsent[dateKey] = da
		}

		if activeWeekDates[dateKey] {
			activeDatesWithData[dateKey] = true
			if present {
				bc := byClassroom[r.classroomID]
				addGender(&bc, r.gender)
				byClassroom[r.classroomID] = bc
			}
		}
	}

	workingDays := len(activeDatesWithData)

	rows := make([]dto.ClassroomAttendanceRow, 0, len(classrooms))
	var totals dto.GenderCount
	for _, c := range classrooms {
		enrolled := enrolledMap[c.ID]
		totalAtt := byClassroom[c.ID]
		// Solo incluir aulas con matrícula o registros si no hay filtro específico
		if enrolled.Total == 0 && totalAtt.Total == 0 {
			continue
		}
		avgM := calcAverage(totalAtt.Males, workingDays)
		avgF := calcAverage(totalAtt.Females, workingDays)
		avgT := calcAverage(totalAtt.Total, workingDays)

		rows = append(rows, dto.ClassroomAttendanceRow{
			ClassroomID:    c.ID,
			Grade:          c.Grade,
			Section:        c.Section,
			Enrolled:       enrolled,
			TotalAttend:    totalAtt,
			Average:        avgT,
			Percentage:     calcPercentage(avgT, enrolled.Total),
			AverageMales:   avgM,
			AverageFemales: avgF,
			PctMales:       calcPercentage(avgM, enrolled.Males),
			PctFemales:     calcPercentage(avgF, enrolled.Females),
		})

		totals.Males += totalAtt.Males
		totals.Females += totalAtt.Females
		totals.Total += totalAtt.Total
	}

	weeks := make([]dto.WeeklyAttendance, 0, len(allWeeks))
	for _, w := range allWeeks {
		var wTotal dto.GenderCount
		days := make([]dto.DailyAttendance, 0, len(w.days))
		for _, d := range w.days {
			key := d.Format("2006-01-02")
			pres := dailyPresent[key]
			abs := dailyAbsent[key]
			days = append(days, dto.DailyAttendance{
				Date:    key,
				Weekday: spanishWeekdays[d.Weekday()],
				Present: pres,
				Absent:  abs,
			})
			wTotal.Males += pres.Males
			wTotal.Females += pres.Females
			wTotal.Total += pres.Total
		}
		weeks = append(weeks, dto.WeeklyAttendance{
			WeekNumber: w.number,
			StartDate:  w.startDate,
			EndDate:    w.endDate,
			Days:       days,
			Total:      wTotal,
		})
	}

	return dto.MonthlyAttendanceReport{
		Year:        filter.Year,
		Month:       filter.Month,
		WorkingDays: workingDays,
		Rows:        rows,
		Weeks:       weeks,
		Totals:      totals,
	}, nil
}

// GetEnrollmentsReport devuelve la lista y totales de ingresos (students.date) por mes y sección.
func (s *StatisticsService) GetEnrollmentsReport(filter dto.StatisticsFilter) (dto.EnrollmentsReport, error) {
	if err := validateYearMonth(filter.Year, filter.Month); err != nil {
		return dto.EnrollmentsReport{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var where []string
	var args []any
	where, args = addClassroomFilter(where, args, filter.Grade, filter.Section)

	query := `
		SELECT
			st."ID_school",
			st."name",
			st."last_name",
			st."gender",
			st."date",
			COALESCE(st."date_birth", ''),
			COALESCE(st."institution_old", ''),
			c."grade",
			c."section"
		FROM "students" st
		INNER JOIN "classroom" c ON c."ID" = st."classroom"`
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, ` AND `)
	}
	query += ` ORDER BY st."date" ASC, st."last_name" ASC, st."name" ASC;`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return dto.EnrollmentsReport{}, fmt.Errorf("[Err_Query_Enrollments_Stats]: %w", err)
	}
	defer rows.Close()

	items := make([]dto.EnrollmentItem, 0)
	var totals dto.GenderCount

	for rows.Next() {
		var item dto.EnrollmentItem
		if err := rows.Scan(
			&item.IDSchool,
			&item.Name,
			&item.LastName,
			&item.Gender,
			&item.Date,
			&item.BirthDate,
			&item.Dependency,
			&item.Grade,
			&item.Section,
		); err != nil {
			return dto.EnrollmentsReport{}, fmt.Errorf("[Err_Scan_Enrollment_Item]: %w", err)
		}

		parsed, ok := parseStatDate(item.Date)
		if !ok || parsed.Year() != filter.Year || int(parsed.Month()) != filter.Month {
			continue
		}
		item.Date = parsed.Format("2006-01-02")
		items = append(items, item)
		addGender(&totals, item.Gender)
	}
	if err := rows.Err(); err != nil {
		return dto.EnrollmentsReport{}, fmt.Errorf("[Err_Rows_Enrollments_Stats]: %w", err)
	}

	return dto.EnrollmentsReport{
		Year:   filter.Year,
		Month:  filter.Month,
		Items:  items,
		Totals: totals,
	}, nil
}

// GetWithdrawalsReport devuelve la lista y totales de retiros (withdraw.efective_date) por mes y sección.
func (s *StatisticsService) GetWithdrawalsReport(filter dto.StatisticsFilter) (dto.WithdrawalsReport, error) {
	if err := validateYearMonth(filter.Year, filter.Month); err != nil {
		return dto.WithdrawalsReport{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var where []string
	var args []any
	where, args = addClassroomFilter(where, args, filter.Grade, filter.Section)

	query := `
		SELECT
			w."ID",
			st."ID_school",
			st."name",
			st."last_name",
			st."gender",
			COALESCE(st."date_birth", ''),
			c."grade",
			c."section",
			w."efective_date",
			w."reason",
			w."receiving_school"
		FROM "withdraw" w
		INNER JOIN "students" st ON st."ID_school" = w."student_fk"
		INNER JOIN "classroom" c ON c."ID" = st."classroom"`
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, ` AND `)
	}
	query += ` ORDER BY w."efective_date" ASC, st."last_name" ASC, st."name" ASC;`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return dto.WithdrawalsReport{}, fmt.Errorf("[Err_Query_Withdrawals_Stats]: %w", err)
	}
	defer rows.Close()

	items := make([]dto.WithdrawalItem, 0)
	var totals dto.GenderCount

	for rows.Next() {
		var item dto.WithdrawalItem
		if err := rows.Scan(
			&item.WithdrawID,
			&item.IDSchool,
			&item.Name,
			&item.LastName,
			&item.Gender,
			&item.BirthDate,
			&item.Grade,
			&item.Section,
			&item.EffectiveDate,
			&item.Reason,
			&item.ReceivingSchool,
		); err != nil {
			return dto.WithdrawalsReport{}, fmt.Errorf("[Err_Scan_Withdrawal_Item]: %w", err)
		}

		parsed, ok := parseStatDate(item.EffectiveDate)
		if !ok || parsed.Year() != filter.Year || int(parsed.Month()) != filter.Month {
			continue
		}
		item.EffectiveDate = parsed.Format("2006-01-02")
		items = append(items, item)
		addGender(&totals, item.Gender)
	}
	if err := rows.Err(); err != nil {
		return dto.WithdrawalsReport{}, fmt.Errorf("[Err_Rows_Withdrawals_Stats]: %w", err)
	}

	return dto.WithdrawalsReport{
		Year:   filter.Year,
		Month:  filter.Month,
		Items:  items,
		Totals: totals,
	}, nil
}

// GetNonReenrolledReport se implementará en Etapa 5 cuando se acuerde la estructura de periodo escolar.
func (s *StatisticsService) GetNonReenrolledReport(filter dto.StatisticsFilter) (dto.NonReenrolledReport, error) {
	_ = filter
	return dto.NonReenrolledReport{}, ErrSchoolPeriodNotDefined
}

// GetMonthlyFormat arma todos los datos del formato mensual oficial.
// Signature y WorkingDaysDisplay quedan siempre vacíos ("") aunque workingDays se use internamente.
func (s *StatisticsService) GetMonthlyFormat(filter dto.StatisticsFilter) (dto.MonthlyFormatReport, error) {
	if err := validateYearMonth(filter.Year, filter.Month); err != nil {
		return dto.MonthlyFormatReport{}, err
	}

	monthFilter := filter
	monthFilter.Week = 0

	attReport, err := s.GetAttendanceReport(monthFilter)
	if err != nil {
		return dto.MonthlyFormatReport{}, err
	}

	enrReport, err := s.GetEnrollmentsReport(monthFilter)
	if err != nil {
		return dto.MonthlyFormatReport{}, err
	}

	wdReport, err := s.GetWithdrawalsReport(monthFilter)
	if err != nil {
		return dto.MonthlyFormatReport{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ages, err := s.queryAgeDistribution(ctx, monthFilter.Grade, monthFilter.Section)
	if err != nil {
		return dto.MonthlyFormatReport{}, err
	}

	var enrolled dto.GenderCount
	for _, r := range attReport.Rows {
		enrolled.Males += r.Enrolled.Males
		enrolled.Females += r.Enrolled.Females
		enrolled.Total += r.Enrolled.Total
	}

	// Agrupa asistencia diaria por número de día (1..31) para FormatoAsistencia.jsx
	daily := make([]dto.MonthlyFormatDailyItem, 0)
	for _, w := range attReport.Weeks {
		for _, d := range w.Days {
			if d.Present.Total == 0 && d.Absent.Total == 0 {
				continue
			}
			parsed, ok := parseStatDate(d.Date)
			if !ok {
				continue
			}
			daily = append(daily, dto.MonthlyFormatDailyItem{
				Day:     parsed.Day(),
				Males:   d.Present.Males,
				Females: d.Present.Females,
			})
		}
	}

	avgM := calcAverage(attReport.Totals.Males, attReport.WorkingDays)
	avgF := calcAverage(attReport.Totals.Females, attReport.WorkingDays)
	avgT := calcAverage(attReport.Totals.Total, attReport.WorkingDays)

	endM := enrolled.Males
	endF := enrolled.Females
	endOfMonth := dto.GenderCount{
		Males:   endM,
		Females: endF,
		Total:   endM + endF,
	}

	return dto.MonthlyFormatReport{
		Year:               filter.Year,
		Month:              filter.Month,
		MonthName:          spanishMonths[filter.Month-1],
		Grade:              strings.TrimSpace(filter.Grade),
		Section:            strings.ToUpper(strings.TrimSpace(filter.Section)),
		WorkingDaysDisplay: "",
		Signature:          "",
		Enrolled:           enrolled,
		EndOfMonth:         endOfMonth,
		TotalEnrollments:   enrReport.Totals,
		TotalWithdrawals:   wdReport.Totals,
		DailyAttendance:    daily,
		AgeDistribution:    ages,
		Enrollments:        enrReport.Items,
		Withdrawals:        wdReport.Items,
		AverageMales:       avgM,
		AverageFemales:     avgF,
		AverageTotal:       avgT,
		// Según el formato oficial de la escuela: V% + H% = T% sobre inscripción total
		PctMales:           calcPercentage(avgM, enrolled.Total),
		PctFemales:         calcPercentage(avgF, enrolled.Total),
		PctTotal:           calcPercentage(avgT, enrolled.Total),
	}, nil
}
