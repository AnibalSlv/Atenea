/**
 * Capa de acceso a datos para el módulo de Estadísticas.
 *
 * - Dentro de Wails (cuando existe `window.go.services.StatisticsService`),
 *   consulta directamente los métodos Go de solo lectura sobre SQLite.
 * - Fuera de Wails (por ejemplo en la vista previa aislada de Vite),
 *   usa los datos ficticios de `modules/Estadisticas/datosEjemplo.js`.
 */
import {
    generarAsistenciaEjemplo,
    generarIngresosEjemplo,
    generarRetirosEjemplo,
    generarNoReinscritosEjemplo,
    generarFormatoMensualEjemplo,
} from '../modules/Estadisticas/datosEjemplo';

function getBackendStats() {
    if (typeof window === 'undefined') return null;
    return window.go?.services?.StatisticsService || null;
}

export function usandoDatosEjemplo() {
    return !getBackendStats();
}

export const USANDO_DATOS_EJEMPLO = usandoDatosEjemplo();

function normalizarFiltro(filtros = {}) {
    return {
        grade: filtros.grade || '',
        section: filtros.section || '',
        year: Number(filtros.year) || 2026,
        month: Number(filtros.month) || 11,
        week: Number(filtros.week) || 0,
        period: filtros.period || '',
    };
}

function mapFormatoBackendToProps(rep) {
    if (!rep) return null;

    const asistencia = {};
    for (const item of rep.dailyAttendance || []) {
        asistencia[item.day] = { v: item.males, h: item.females };
    }

    const toVHT = (gc) => ({
        v: gc?.males ?? 0,
        h: gc?.females ?? 0,
        t: gc?.total ?? 0,
    });

    return {
        mes: rep.month,
        anio: rep.year,
        grado: rep.grade || 'Todos',
        seccion: rep.section || 'Todas',
        docentes: '',
        asistencia,
        feriados: {},
        inscripcion: toVHT(rep.enrolled),
        finDeMes: toVHT(rep.endOfMonth),
        totalIngresos: toVHT(rep.totalEnrollments),
        totalEgresos: toVHT(rep.totalWithdrawals),
        edades: (rep.ageDistribution || []).map((e) => ({
            edad: e.age,
            v: e.males,
            h: e.females,
        })),
        ingresos: (rep.enrollments || []).map((i) => ({
            nombre: `${i.lastName}, ${i.name}`,
            fechaNac: i.birthDate || '',
            fechaIng: i.date || '',
            cedula: String(i.idSchool || ''),
            dependencia: i.dependency || '',
            motivo: i.reason || '',
            vueltaPatria: '',
            emigra: '',
        })),
        egresos: (rep.withdrawals || []).map((w) => ({
            nombre: `${w.lastName}, ${w.name}`,
            fechaNac: w.birthDate || '',
            fechaIng: w.effectiveDate || '',
            cedula: String(w.idSchool || ''),
            dependencia: w.receivingSchool || '',
            motivo: w.reason || '',
            vueltaPatria: '',
            emigra: '',
        })),
        fechaFirma: '',
    };
}

export async function obtenerAsistenciaEstadistica(filtros) {
    const api = getBackendStats();
    if (api?.GetAttendanceReport) {
        return await api.GetAttendanceReport(normalizarFiltro(filtros));
    }
    return generarAsistenciaEjemplo(filtros);
}

export async function obtenerIngresosEstadistica(filtros) {
    const api = getBackendStats();
    if (api?.GetEnrollmentsReport) {
        return await api.GetEnrollmentsReport(normalizarFiltro(filtros));
    }
    return generarIngresosEjemplo(filtros);
}

export async function obtenerRetirosEstadistica(filtros) {
    const api = getBackendStats();
    if (api?.GetWithdrawalsReport) {
        return await api.GetWithdrawalsReport(normalizarFiltro(filtros));
    }
    return generarRetirosEjemplo(filtros);
}

export async function obtenerNoReinscritosEstadistica(filtros) {
    const api = getBackendStats();
    if (api?.GetNonReenrolledReport) {
        return await api.GetNonReenrolledReport(normalizarFiltro(filtros));
    }
    return generarNoReinscritosEjemplo(filtros);
}

export async function obtenerFormatoMensualEstadistica(filtros) {
    const api = getBackendStats();
    if (api?.GetMonthlyFormat) {
        const rep = await api.GetMonthlyFormat(normalizarFiltro(filtros));
        return mapFormatoBackendToProps(rep);
    }
    return generarFormatoMensualEjemplo(filtros);
}
