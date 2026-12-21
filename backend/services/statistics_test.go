package services

import (
	"atenea/backend/database"
	"atenea/backend/dto"
	"database/sql"
	"errors"
	"math"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func setupStatsTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test_stats.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("error abriendo SQLite temporal: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		t.Fatalf("error activando foreign_keys: %v", err)
	}

	if err := database.InitSchema(db); err != nil {
		t.Fatalf("error inicializando esquema: %v", err)
	}

	// Datos ficticios mínimos para pruebas (nunca datos reales de niños)
	inserts := []string{
		// Aula 1 = 1ra Sala A, Aula 13 = 1er grado A (según db_init.go)
		`INSERT INTO students (ID_school, date, name, last_name, gender, date_birth, age, address, classroom, couple_situation, institution_old, state)
		 VALUES (1000001, '2026-11-03', 'Alumno', 'Uno', 'Varón', '2022-04-01', 4, 'Dir 1', 1, 'Casados', 'Hogar', 1);`,
		`INSERT INTO students (ID_school, date, name, last_name, gender, date_birth, age, address, classroom, couple_situation, institution_old, state)
		 VALUES (1000002, '2026-11-05', 'Alumna', 'Dos', 'Hembra', '2022-07-10', 4, 'Dir 2', 1, 'Casados', 'C.E.I. Prueba', 1);`,
		`INSERT INTO students (ID_school, date, name, last_name, gender, date_birth, age, address, classroom, couple_situation, institution_old, state)
		 VALUES (1000003, '2026-10-12', 'Alumno', 'Tres', 'Varón', '2019-02-20', 7, 'Dir 3', 13, 'Unión', 'U.E. Prueba', 0);`,

		// Asistencia Noviembre 2026 (2 y 3 son lunes/martes, 7 es sábado y debe ignorarse)
		`INSERT INTO attendance (student_fk, date, status) VALUES (1000001, '2026-11-02', 'presente');`,
		`INSERT INTO attendance (student_fk, date, status) VALUES (1000002, '2026-11-02', 'presente');`,
		`INSERT INTO attendance (student_fk, date, status) VALUES (1000001, '2026-11-03', 'presente');`,
		`INSERT INTO attendance (student_fk, date, status) VALUES (1000002, '2026-11-03', 'ausente');`,
		`INSERT INTO attendance (student_fk, date, status) VALUES (1000001, '2026-11-07', 'presente');`, // sábado: ignorar

		// Retiro en Noviembre 2026 (formato ISO) y otro en Diciembre 2026 (formato DD/MM/YYYY)
		`INSERT INTO withdraw (student_fk, receiving_school, physical_letter, reason, efective_date, retention_date)
		 VALUES (1000003, 'U.E. Destino', 1, 'Mudanza', '2026-11-10', '2026-12-10');`,
		`INSERT INTO withdraw (student_fk, receiving_school, physical_letter, reason, efective_date, retention_date)
		 VALUES (1000003, 'U.E. Otra', 1, 'Traslado', '15/12/2026', '15/01/2027');`,
	}

	for _, stmt := range inserts {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("error insertando dato de prueba: %v\nSQL: %s", err, stmt)
		}
	}

	return db
}

func assertFloatNear(t *testing.T, label string, got *float64, want float64) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s: esperaba %.2f, obtuvo nil", label, want)
	}
	if math.Abs(*got-want) > 0.01 {
		t.Fatalf("%s: esperaba %.2f, obtuvo %.2f", label, want, *got)
	}
}

func TestGetAttendanceReport_CalculatesManualTotalsAndIgnoresWeekends(t *testing.T) {
	db := setupStatsTestDB(t)
	svc := NewStatisticsService(db)

	report, err := svc.GetAttendanceReport(dto.StatisticsFilter{
		Grade:   "1ra Sala",
		Section: "A",
		Year:    2026,
		Month:   11,
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	// 2 días hábiles con registros: 2026-11-02 y 2026-11-03 (sábado 07 se ignora)
	if report.WorkingDays != 2 {
		t.Fatalf("workingDays: esperaba 2, obtuvo %d", report.WorkingDays)
	}
	if report.Totals.Males != 2 || report.Totals.Females != 1 || report.Totals.Total != 3 {
		t.Fatalf("totales inesperados: %+v", report.Totals)
	}
	if len(report.Rows) != 1 {
		t.Fatalf("esperaba 1 aula, obtuvo %d", len(report.Rows))
	}

	row := report.Rows[0]
	// Asistencia media = 3 / 2 = 1.5; Porcentaje = 1.5 * 100 / 2 = 75%
	assertFloatNear(t, "average", row.Average, 1.5)
	assertFloatNear(t, "percentage", row.Percentage, 75.0)
	assertFloatNear(t, "averageMales", row.AverageMales, 1.0)
	assertFloatNear(t, "averageFemales", row.AverageFemales, 0.5)
}

func TestGetAttendanceReport_EmptyMonthReturnsNilAverages(t *testing.T) {
	db := setupStatsTestDB(t)
	svc := NewStatisticsService(db)

	report, err := svc.GetAttendanceReport(dto.StatisticsFilter{
		Grade:   "1ra Sala",
		Section: "A",
		Year:    2026,
		Month:   8,
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if report.WorkingDays != 0 {
		t.Fatalf("esperaba 0 días hábiles, obtuvo %d", report.WorkingDays)
	}
	if len(report.Rows) != 1 {
		t.Fatalf("esperaba 1 aula matriculada, obtuvo %d", len(report.Rows))
	}
	if report.Rows[0].Average != nil || report.Rows[0].Percentage != nil {
		t.Fatalf("con divisor 0 los promedios/porcentajes deben ser nil: %+v", report.Rows[0])
	}
}

func TestGetEnrollmentsAndWithdrawalsReports(t *testing.T) {
	db := setupStatsTestDB(t)
	svc := NewStatisticsService(db)

	enr, err := svc.GetEnrollmentsReport(dto.StatisticsFilter{Year: 2026, Month: 11})
	if err != nil {
		t.Fatalf("error en ingresos: %v", err)
	}
	if enr.Totals.Males != 1 || enr.Totals.Females != 1 || enr.Totals.Total != 2 {
		t.Fatalf("totales de ingresos inesperados: %+v", enr.Totals)
	}

	// Filtro insensible a mayúsculas: "1er Grado" vs "1er grado" en db_init.go
	wdNov, err := svc.GetWithdrawalsReport(dto.StatisticsFilter{Grade: "1er Grado", Section: "a", Year: 2026, Month: 11})
	if err != nil {
		t.Fatalf("error en retiros nov: %v", err)
	}
	if wdNov.Totals.Total != 1 || wdNov.Items[0].ReceivingSchool != "U.E. Destino" {
		t.Fatalf("retiros nov inesperados: %+v", wdNov)
	}

	// Verifica formato DD/MM/YYYY en withdraw.efective_date
	wdDec, err := svc.GetWithdrawalsReport(dto.StatisticsFilter{Year: 2026, Month: 12})
	if err != nil {
		t.Fatalf("error en retiros dic: %v", err)
	}
	if wdDec.Totals.Total != 1 || wdDec.Items[0].EffectiveDate != "2026-12-15" {
		t.Fatalf("retiros dic inesperados: %+v", wdDec)
	}
}

func TestGetMonthlyFormat_LeavesSignatureAndWorkingDaysBlank(t *testing.T) {
	db := setupStatsTestDB(t)
	svc := NewStatisticsService(db)

	fmtRep, err := svc.GetMonthlyFormat(dto.StatisticsFilter{
		Grade:   "1ra Sala",
		Section: "A",
		Year:    2026,
		Month:   11,
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if fmtRep.Signature != "" || fmtRep.WorkingDaysDisplay != "" {
		t.Fatalf("firma y días hábiles deben quedar vacíos: sig=%q dias=%q", fmtRep.Signature, fmtRep.WorkingDaysDisplay)
	}
	if len(fmtRep.DailyAttendance) != 2 {
		t.Fatalf("esperaba 2 días con asistencia, obtuvo %d", len(fmtRep.DailyAttendance))
	}
	assertFloatNear(t, "avgTotal", fmtRep.AverageTotal, 1.5)
	// Con enrolled.Total = 2: V = 1.0*100/2 = 50%, H = 0.5*100/2 = 25%, T = 1.5*100/2 = 75% (50 + 25 = 75)
	assertFloatNear(t, "pctMales", fmtRep.PctMales, 50.0)
	assertFloatNear(t, "pctFemales", fmtRep.PctFemales, 25.0)
	assertFloatNear(t, "pctTotal", fmtRep.PctTotal, 75.0)
}

func TestGetNonReenrolledReport_ReturnsPendingSchemaError(t *testing.T) {
	db := setupStatsTestDB(t)
	svc := NewStatisticsService(db)

	_, err := svc.GetNonReenrolledReport(dto.StatisticsFilter{Period: "2026-2027"})
	if !errors.Is(err, ErrSchoolPeriodNotDefined) {
		t.Fatalf("esperaba ErrSchoolPeriodNotDefined, obtuvo: %v", err)
	}
}
