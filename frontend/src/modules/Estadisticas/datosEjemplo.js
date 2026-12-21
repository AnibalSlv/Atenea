/**
 * Datos de ejemplo AISLADOS para la vista previa de la Etapa 2.
 * Todos los nombres y cédulas escolares son 100% ficticios.
 * Este archivo se eliminará al conectar las consultas reales en Go (Etapas 3-5).
 */

export const NOMBRES_MESES = [
    'Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio',
    'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre',
];

export const SECCIONES_DISPONIBLES = ['A', 'B', 'C', 'D'];

export const AULAS_EJEMPLO = [
    { id: 1, grade: '1ra Sala', section: 'A', enrolledM: 12, enrolledF: 14 },
    { id: 2, grade: '1ra Sala', section: 'B', enrolledM: 11, enrolledF: 12 },
    { id: 5, grade: '2da Sala', section: 'A', enrolledM: 13, enrolledF: 13 },
    { id: 9, grade: '3ra Sala', section: 'A', enrolledM: 14, enrolledF: 11 },
    { id: 13, grade: '1er Grado', section: 'A', enrolledM: 15, enrolledF: 13 },
    { id: 14, grade: '1er Grado', section: 'B', enrolledM: 12, enrolledF: 15 },
    { id: 17, grade: '2do Grado', section: 'A', enrolledM: 14, enrolledF: 14 },
    { id: 21, grade: '3er Grado', section: 'A', enrolledM: 13, enrolledF: 12 },
    { id: 25, grade: '4to Grado', section: 'A', enrolledM: 11, enrolledF: 14 },
    { id: 29, grade: '5to Grado', section: 'A', enrolledM: 12, enrolledF: 11 },
    { id: 33, grade: '6to Grado', section: 'A', enrolledM: 13, enrolledF: 15 },
];

// Feriados de ejemplo por mes (clave: "anio-mes-dia")
const FERIADOS_EJEMPLO = {
    '2026-10-12': 'FERIADO',
    '2026-12-24': 'VACACIONES',
    '2026-12-25': 'NAVIDAD',
    '2026-12-28': 'VACACIONES',
    '2026-12-29': 'VACACIONES',
    '2026-12-30': 'VACACIONES',
    '2026-12-31': 'VACACIONES',
};

// Meses con datos de ejemplo activos (Agosto y Julio quedan vacíos para probar el estado vacío)
const MESES_CON_DATOS = new Set([9, 10, 11, 12]);

const DIAS_SEMANA_NOMBRE = ['Domingo', 'Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábado'];

function hashDeterminista(semilla) {
    let h = 2166136261;
    for (let i = 0; i < semilla.length; i++) {
        h ^= semilla.charCodeAt(i);
        h = Math.imul(h, 16777619);
    }
    return Math.abs(h);
}

function pad2(n) {
    return String(n).padStart(2, '0');
}

function formatoISO(anio, mes, dia) {
    return `${anio}-${pad2(mes)}-${pad2(dia)}`;
}

/**
 * Genera semanas (lunes a viernes) del mes indicado (1-5).
 */
export function construirSemanasDelMes(anio, mes) {
    const diasDelMes = new Date(anio, mes, 0).getDate();
    const semanas = [];
    let actual = null;

    for (let dia = 1; dia <= diasDelMes; dia++) {
        const fecha = new Date(anio, mes - 1, dia);
        const dow = fecha.getDay(); // 0=D .. 6=S
        if (dow === 0 || dow === 6) continue;

        if (!actual || dow === 1) {
            actual = {
                weekNumber: semanas.length + 1,
                startDate: formatoISO(anio, mes, dia),
                endDate: formatoISO(anio, mes, dia),
                days: [],
            };
            semanas.push(actual);
        }

        actual.endDate = formatoISO(anio, mes, dia);
        actual.days.push({
            dayNumber: dia,
            date: formatoISO(anio, mes, dia),
            weekday: DIAS_SEMANA_NOMBRE[dow],
        });
    }

    return semanas;
}

function obtenerAsistenciaDiariaAula(aula, anio, mes, dia) {
    const claveFeriado = `${anio}-${pad2(mes)}-${pad2(dia)}`;
    if (FERIADOS_EJEMPLO[claveFeriado]) return null;
    if (!MESES_CON_DATOS.has(mes)) return null;

    const h = hashDeterminista(`${aula.id}-${anio}-${mes}-${dia}`);
    const ausM = h % 4 === 0 ? 2 : h % 3 === 0 ? 1 : 0;
    const ausF = (h >> 3) % 5 === 0 ? 2 : (h >> 2) % 3 === 0 ? 1 : 0;

    return {
        v: Math.max(0, aula.enrolledM - ausM),
        h: Math.max(0, aula.enrolledF - ausF),
        absM: Math.min(aula.enrolledM, ausM),
        absF: Math.min(aula.enrolledF, ausF),
    };
}

function calcularPromedio(total, divisor) {
    if (!divisor || divisor <= 0) return null;
    return total / divisor;
}

function calcularPorcentaje(media, inscripcion) {
    if (media == null || !inscripcion || inscripcion <= 0) return null;
    return (media * 100) / inscripcion;
}

function filtrarAulas({ grade, section }) {
    return AULAS_EJEMPLO.filter((a) => {
        if (grade && a.grade !== grade) return false;
        if (section && a.section !== section) return false;
        return true;
    });
}

export function generarAsistenciaEjemplo(filtros = {}) {
    const anio = Number(filtros.year) || 2026;
    const mes = Number(filtros.month) || 11;
    const semanaFiltro = Number(filtros.week) || 0;
    const aulas = filtrarAulas(filtros);

    if (!aulas.length || !MESES_CON_DATOS.has(mes)) {
        return {
            year: anio,
            month: mes,
            workingDays: 0,
            rows: [],
            weeks: [],
            totals: { males: 0, females: 0, total: 0 },
        };
    }

    const todasLasSemanas = construirSemanasDelMes(anio, mes);
    const semanasActivas = semanaFiltro
        ? todasLasSemanas.filter((s) => s.weekNumber === semanaFiltro)
        : todasLasSemanas;

    const diasActivos = semanasActivas.flatMap((s) => s.days);
    const workingDays = diasActivos.filter(
        (d) => !FERIADOS_EJEMPLO[`${anio}-${pad2(mes)}-${pad2(d.dayNumber)}`]
    ).length;

    const rows = aulas.map((aula) => {
        let sumM = 0;
        let sumF = 0;

        for (const d of diasActivos) {
            const reg = obtenerAsistenciaDiariaAula(aula, anio, mes, d.dayNumber);
            if (!reg) continue;
            sumM += reg.v;
            sumF += reg.h;
        }

        const totalT = sumM + sumF;
        const enrolledT = aula.enrolledM + aula.enrolledF;
        const avgM = calcularPromedio(sumM, workingDays);
        const avgF = calcularPromedio(sumF, workingDays);
        const avgT = calcularPromedio(totalT, workingDays);

        return {
            classroomId: aula.id,
            grade: aula.grade,
            section: aula.section,
            enrolled: { males: aula.enrolledM, females: aula.enrolledF, total: enrolledT },
            totalAttendance: { males: sumM, females: sumF, total: totalT },
            average: avgT,
            percentage: calcularPorcentaje(avgT, enrolledT),
            averageMales: avgM,
            averageFemales: avgF,
            percentageMales: calcularPorcentaje(avgM, aula.enrolledM),
            percentageFemales: calcularPorcentaje(avgF, aula.enrolledF),
        };
    });

    const weeks = todasLasSemanas.map((s) => {
        let wM = 0;
        let wF = 0;
        const days = s.days.map((d) => {
            let dM = 0;
            let dF = 0;
            let dAbsM = 0;
            let dAbsF = 0;
            const esFeriado = Boolean(FERIADOS_EJEMPLO[`${anio}-${pad2(mes)}-${pad2(d.dayNumber)}`]);

            if (!esFeriado) {
                for (const aula of aulas) {
                    const reg = obtenerAsistenciaDiariaAula(aula, anio, mes, d.dayNumber);
                    if (!reg) continue;
                    dM += reg.v;
                    dF += reg.h;
                    dAbsM += reg.absM;
                    dAbsF += reg.absF;
                }
            }

            wM += dM;
            wF += dF;

            return {
                date: d.date,
                weekday: d.weekday,
                holiday: FERIADOS_EJEMPLO[`${anio}-${pad2(mes)}-${pad2(d.dayNumber)}`] || '',
                present: { males: dM, females: dF, total: dM + dF },
                absent: { males: dAbsM, females: dAbsF, total: dAbsM + dAbsF },
            };
        });

        return {
            weekNumber: s.weekNumber,
            startDate: s.startDate,
            endDate: s.endDate,
            days,
            total: { males: wM, females: wF, total: wM + wF },
        };
    });

    const totals = rows.reduce(
        (acc, r) => ({
            males: acc.males + r.totalAttendance.males,
            females: acc.females + r.totalAttendance.females,
            total: acc.total + r.totalAttendance.total,
        }),
        { males: 0, females: 0, total: 0 }
    );

    return { year: anio, month: mes, workingDays, rows, weeks, totals };
}

const INGRESOS_BASE = [
    { idSchool: 118200101, name: 'Mateo Alejandro', lastName: 'Salazar Rivas', gender: 'Varón', month: 11, year: 2026, day: 3, birthDate: '2022-04-12', grade: '1ra Sala', section: 'A', dependency: 'Hogar', reason: 'Nuevo ingreso' },
    { idSchool: 118200102, name: 'Camila Sofía', lastName: 'Mendoza López', gender: 'Hembra', month: 11, year: 2026, day: 5, birthDate: '2020-08-21', grade: '3ra Sala', section: 'A', dependency: 'C.E.I. Los Robles', reason: 'Traslado' },
    { idSchool: 118200103, name: 'Sebastián José', lastName: 'Gómez Herrera', gender: 'Varón', month: 11, year: 2026, day: 11, birthDate: '2019-01-30', grade: '1er Grado', section: 'A', dependency: 'U.E. Bolívar', reason: 'Cambio de residencia' },
    { idSchool: 118200104, name: 'Valeria Isabel', lastName: 'Paredes Navarro', gender: 'Hembra', month: 11, year: 2026, day: 14, birthDate: '2018-06-09', grade: '2do Grado', section: 'A', dependency: 'Hogar', reason: 'Nuevo ingreso' },
    { idSchool: 118200105, name: 'Santiago Luis', lastName: 'Rojas Medina', gender: 'Varón', month: 11, year: 2026, day: 19, birthDate: '2017-10-03', grade: '3er Grado', section: 'A', dependency: 'U.E. Sucre', reason: 'Traslado' },
    { idSchool: 118200106, name: 'Antonella María', lastName: 'Castillo Díaz', gender: 'Hembra', month: 12, year: 2026, day: 2, birthDate: '2022-02-17', grade: '1ra Sala', section: 'A', dependency: 'Hogar', reason: 'Nuevo ingreso' },
    { idSchool: 118200107, name: 'Diego Andrés', lastName: 'Fermín Marcano', gender: 'Varón', month: 12, year: 2026, day: 4, birthDate: '2019-07-11', grade: '1er Grado', section: 'B', dependency: 'U.E. Nueva Esparta', reason: 'Traslado' },
    { idSchool: 118200108, name: 'Lucía Valentina', lastName: 'Cova Suárez', gender: 'Hembra', month: 12, year: 2026, day: 9, birthDate: '2016-05-24', grade: '4to Grado', section: 'A', dependency: 'U.E. Miranda', reason: 'Cambio de residencia' },
    { idSchool: 118200109, name: 'Emiliano Rafael', lastName: 'Tovar Briceño', gender: 'Varón', month: 10, year: 2026, day: 8, birthDate: '2015-03-19', grade: '5to Grado', section: 'A', dependency: 'U.E. Libertador', reason: 'Traslado' },
    { idSchool: 118200110, name: 'Isabella Victoria', lastName: 'Brito León', gender: 'Hembra', month: 9, year: 2026, day: 16, birthDate: '2021-11-28', grade: '2da Sala', section: 'A', dependency: 'Hogar', reason: 'Nuevo ingreso' },
    { idSchool: 118200111, name: 'Gabriel Eduardo', lastName: 'Morales Pino', gender: 'Varón', month: 9, year: 2026, day: 22, birthDate: '2019-09-05', grade: '1er Grado', section: 'A', dependency: 'C.E.I. El Sol', reason: 'Proyección escolar' },
];

export function generarIngresosEjemplo(filtros = {}) {
    const anio = Number(filtros.year) || 2026;
    const mes = Number(filtros.month) || 11;

    const items = INGRESOS_BASE
        .filter((i) => i.year === anio && i.month === mes)
        .filter((i) => !filtros.grade || i.grade === filtros.grade)
        .filter((i) => !filtros.section || i.section === filtros.section)
        .map((i) => ({
            idSchool: i.idSchool,
            name: i.name,
            lastName: i.lastName,
            gender: i.gender,
            date: formatoISO(i.year, i.month, i.day),
            birthDate: i.birthDate,
            grade: i.grade,
            section: i.section,
            dependency: i.dependency,
            reason: i.reason,
        }));

    const males = items.filter((i) => i.gender === 'Varón').length;
    const females = items.filter((i) => i.gender === 'Hembra').length;

    return {
        year: anio,
        month: mes,
        items,
        totals: { males, females, total: males + females },
    };
}

const RETIROS_BASE = [
    { withdrawId: 1, idSchool: 117100201, name: 'Lucas Daniel', lastName: 'Quijada Vera', gender: 'Varón', month: 11, year: 2026, day: 6, birthDate: '2021-02-14', grade: '2da Sala', section: 'A', reason: 'Cambio de Residencia / Mudanza', receivingSchool: 'U.E. Valle Verde' },
    { withdrawId: 2, idSchool: 117100202, name: 'Sofía Alejandra', lastName: 'Villarroel Cruz', gender: 'Hembra', month: 11, year: 2026, day: 13, birthDate: '2018-12-01', grade: '2do Grado', section: 'A', reason: 'Traslado a otra Institución', receivingSchool: 'U.E. Mariño' },
    { withdrawId: 3, idSchool: 117100203, name: 'Thiago Nicolás', lastName: 'Alfonzo Peña', gender: 'Varón', month: 11, year: 2026, day: 20, birthDate: '2016-07-18', grade: '4to Grado', section: 'A', reason: 'Motivos Familiares / Custodia', receivingSchool: 'U.E. San José' },
    { withdrawId: 4, idSchool: 117100204, name: 'Mia Carolina', lastName: 'Marcano Ortega', gender: 'Hembra', month: 12, year: 2026, day: 3, birthDate: '2019-05-22', grade: '1er Grado', section: 'A', reason: 'Traslado a otra Institución', receivingSchool: 'U.E. La Asunción' },
    { withdrawId: 5, idSchool: 117100205, name: 'Samuel David', lastName: 'Bellorín Gil', gender: 'Varón', month: 12, year: 2026, day: 10, birthDate: '2015-08-30', grade: '5to Grado', section: 'A', reason: 'Dificultad de Acceso / Transporte', receivingSchool: 'U.E. Pampatar' },
    { withdrawId: 6, idSchool: 117100206, name: 'Victoria Elena', lastName: 'Ramos Brito', gender: 'Hembra', month: 10, year: 2026, day: 15, birthDate: '2022-03-04', grade: '1ra Sala', section: 'B', reason: 'Cambio de Residencia / Mudanza', receivingSchool: 'C.E.I. Porlamar' },
];

export function generarRetirosEjemplo(filtros = {}) {
    const anio = Number(filtros.year) || 2026;
    const mes = Number(filtros.month) || 11;

    const items = RETIROS_BASE
        .filter((r) => r.year === anio && r.month === mes)
        .filter((r) => !filtros.grade || r.grade === filtros.grade)
        .filter((r) => !filtros.section || r.section === filtros.section)
        .map((r) => ({
            withdrawId: r.withdrawId,
            idSchool: r.idSchool,
            name: r.name,
            lastName: r.lastName,
            gender: r.gender,
            birthDate: r.birthDate,
            grade: r.grade,
            section: r.section,
            effectiveDate: formatoISO(r.year, r.month, r.day),
            reason: r.reason,
            receivingSchool: r.receivingSchool,
        }));

    const males = items.filter((r) => r.gender === 'Varón').length;
    const females = items.filter((r) => r.gender === 'Hembra').length;

    return {
        year: anio,
        month: mes,
        items,
        totals: { males, females, total: males + females },
    };
}

// Excluye egresados de 6to Grado y alumnos ya retirados.
const NO_REINSCRITOS_BASE = [
    { idSchool: 116100301, name: 'Ángel Gabriel', lastName: 'Núñez Serrano', gender: 'Varón', previousPeriod: '2025-2026', previousGrade: '1ra Sala', previousSection: 'A' },
    { idSchool: 116100302, name: 'Daniela Paola', lastName: 'Silva Romero', gender: 'Hembra', previousPeriod: '2025-2026', previousGrade: '2da Sala', previousSection: 'A' },
    { idSchool: 116100303, name: 'Adrián Josué', lastName: 'Vargas Acosta', gender: 'Varón', previousPeriod: '2025-2026', previousGrade: '1er Grado', previousSection: 'B' },
    { idSchool: 116100304, name: 'Paula Andrea', lastName: 'Lugo Méndez', gender: 'Hembra', previousPeriod: '2025-2026', previousGrade: '2do Grado', previousSection: 'A' },
    { idSchool: 116100305, name: 'Leonardo Jesús', lastName: 'Bello Mata', gender: 'Varón', previousPeriod: '2025-2026', previousGrade: '3er Grado', previousSection: 'A' },
    { idSchool: 116100306, name: 'Mariana Gabriela', lastName: 'Pacheco Ruiz', gender: 'Hembra', previousPeriod: '2025-2026', previousGrade: '4to Grado', previousSection: 'A' },
    { idSchool: 116100307, name: 'Carlos Enrique', lastName: 'Lárez Campos', gender: 'Varón', previousPeriod: '2025-2026', previousGrade: '5to Grado', previousSection: 'A' },
];

export function generarNoReinscritosEjemplo(filtros = {}) {
    const items = NO_REINSCRITOS_BASE
        .filter((n) => !filtros.grade || n.previousGrade === filtros.grade)
        .filter((n) => !filtros.section || n.previousSection === filtros.section);

    const males = items.filter((n) => n.gender === 'Varón').length;
    const females = items.filter((n) => n.gender === 'Hembra').length;

    return {
        previousPeriod: '2025-2026',
        currentPeriod: filtros.period || '2026-2027',
        items,
        totals: { males, females, total: males + females },
    };
}

function distribucionEdadesEjemplo(aula) {
    const edadBaseMap = {
        '1ra Sala': 3,
        '2da Sala': 4,
        '3ra Sala': 5,
        '1er Grado': 6,
        '2do Grado': 7,
        '3er Grado': 8,
        '4to Grado': 9,
        '5to Grado': 10,
        '6to Grado': 11,
    };
    const base = edadBaseMap[aula.grade] ?? 6;
    const m1 = Math.floor(aula.enrolledM * 0.6);
    const m2 = aula.enrolledM - m1;
    const h1 = Math.floor(aula.enrolledF * 0.55);
    const h2 = aula.enrolledF - h1;

    return [
        { edad: base, v: m1, h: h1 },
        { edad: base + 1, v: m2, h: h2 },
    ];
}

/**
 * Arma las props exactas que espera <FormatoAsistencia /> para un aula y mes.
 */
export function generarFormatoMensualEjemplo(filtros = {}) {
    const anio = Number(filtros.year) || 2026;
    const mes = Number(filtros.month) || 11;
    const aulas = filtrarAulas(filtros);
    const aula = aulas[0] || AULAS_EJEMPLO[0];

    const semanas = construirSemanasDelMes(anio, mes);
    const asistencia = {};
    const feriados = {};

    if (MESES_CON_DATOS.has(mes)) {
        for (const s of semanas) {
            for (const d of s.days) {
                const claveFeriado = `${anio}-${pad2(mes)}-${pad2(d.dayNumber)}`;
                if (FERIADOS_EJEMPLO[claveFeriado]) {
                    feriados[d.dayNumber] = FERIADOS_EJEMPLO[claveFeriado];
                    continue;
                }
                const reg = obtenerAsistenciaDiariaAula(aula, anio, mes, d.dayNumber);
                if (reg) {
                    asistencia[d.dayNumber] = { v: reg.v, h: reg.h };
                }
            }
        }
    }

    const ingresosRep = generarIngresosEjemplo({ year: anio, month: mes, grade: aula.grade, section: aula.section });
    const retirosRep = generarRetirosEjemplo({ year: anio, month: mes, grade: aula.grade, section: aula.section });

    const totalIngresos = {
        v: ingresosRep.totals.males,
        h: ingresosRep.totals.females,
        t: ingresosRep.totals.total,
    };
    const totalEgresos = {
        v: retirosRep.totals.males,
        h: retirosRep.totals.females,
        t: retirosRep.totals.total,
    };

    const finV = Math.max(0, aula.enrolledM + totalIngresos.v - totalEgresos.v);
    const finH = Math.max(0, aula.enrolledF + totalIngresos.h - totalEgresos.h);

    return {
        mes,
        anio,
        grado: aula.grade,
        seccion: aula.section,
        docentes: '',
        asistencia,
        feriados,
        inscripcion: { v: aula.enrolledM, h: aula.enrolledF, t: aula.enrolledM + aula.enrolledF },
        totalIngresos,
        totalEgresos,
        finDeMes: { v: finV, h: finH, t: finV + finH },
        edades: MESES_CON_DATOS.has(mes) ? distribucionEdadesEjemplo(aula) : [],
        ingresos: ingresosRep.items.map((i) => ({
            nombre: `${i.lastName}, ${i.name}`,
            fechaNac: i.birthDate,
            fechaIng: i.date,
            cedula: String(i.idSchool),
            dependencia: i.dependency,
            motivo: i.reason,
            vueltaPatria: '',
            emigra: '',
        })),
        egresos: retirosRep.items.map((r) => ({
            nombre: `${r.lastName}, ${r.name}`,
            fechaNac: r.birthDate,
            fechaIng: r.effectiveDate,
            cedula: String(r.idSchool),
            dependencia: r.receivingSchool,
            motivo: r.reason,
            vueltaPatria: '',
            emigra: '',
        })),
        fechaFirma: '',
    };
}
