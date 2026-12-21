import { useEffect, useState, useCallback, useMemo } from 'react';
import { TODOS_LOS_GRADOS } from '../../constants/estructuraEscolar';
import {
    IconoEscudo,
    IconoCalendario,
    IconoGraficos,
    IconoAsistencia,
    IconoInscribir,
    IconoRetirar,
    IconoAlerta,
    IconoDocumento,
    IconoImprimir,
    IconoInfo,
    IconoUsuario,
} from '../../components/Iconos';
import {
    obtenerAsistenciaEstadistica,
    obtenerIngresosEstadistica,
    obtenerRetirosEstadistica,
    obtenerNoReinscritosEstadistica,
    obtenerFormatoMensualEstadistica,
    USANDO_DATOS_EJEMPLO,
} from '../../services/estadisticasService';
import {
    NOMBRES_MESES,
    SECCIONES_DISPONIBLES,
    construirSemanasDelMes,
} from './datosEjemplo';
import FormatoAsistencia from './FormatoAsistencia';
import './Estadisticas.css';

const PESTANAS = [
    { id: 'asistencia', label: 'Asistencia', Icono: IconoAsistencia },
    { id: 'ingresos', label: 'Ingresos', Icono: IconoInscribir },
    { id: 'retiros', label: 'Retiros', Icono: IconoRetirar },
    { id: 'no-reinscritos', label: 'No reinscritos', Icono: IconoUsuario },
    { id: 'formato', label: 'Formato mensual', Icono: IconoDocumento },
];

const ANIOS_DISPONIBLES = [2025, 2026, 2027];

// Si el divisor es 0 o null, devuelve cadena vacía (regla de AGENTS.md)
function fmtDecimal(val) {
    if (val == null || Number.isNaN(val)) return '';
    return val.toLocaleString('es-VE', { minimumFractionDigits: 1, maximumFractionDigits: 2 });
}

function fmtPct(val) {
    if (val == null || Number.isNaN(val)) return '';
    return `${Math.round(val)} %`;
}

function EstadoCarga() {
    return (
        <div className="est-estado" role="status" aria-live="polite">
            <div className="est-spinner" />
            <h3 className="est-estado-titulo">Cargando estadísticas...</h3>
            <p className="est-estado-texto">Consultando los datos del periodo seleccionado.</p>
        </div>
    );
}

function EstadoVacio({ titulo, mensaje, onLimpiar }) {
    return (
        <div className="est-estado">
            <IconoInfo size={28} />
            <h3 className="est-estado-titulo">{titulo}</h3>
            <p className="est-estado-texto">{mensaje}</p>
            {onLimpiar && (
                <button type="button" className="est-btn" onClick={onLimpiar}>
                    Limpiar filtros
                </button>
            )}
        </div>
    );
}

function EstadoError({ mensaje, onReintentar }) {
    return (
        <div className="est-estado" role="alert">
            <IconoAlerta size={28} />
            <h3 className="est-estado-titulo">No se pudieron cargar los datos</h3>
            <p className="est-estado-texto">{mensaje}</p>
            <button type="button" className="est-btn est-btn--primario" onClick={onReintentar}>
                Reintentar
            </button>
        </div>
    );
}

/**
 * Gráfico de barras verticales en SVG propio (sin librerías externas)
 * para mostrar la asistencia semanal por género.
 */
function GraficoSemanalSVG({ weeks }) {
    const ancho = 560;
    const alto = 210;
    const padIzq = 38;
    const padDer = 14;
    const padSup = 18;
    const padInf = 34;
    const areaAncho = ancho - padIzq - padDer;
    const areaAlto = alto - padSup - padInf;

    const maxVal = Math.max(
        1,
        ...weeks.flatMap((w) => [w.total.males, w.total.females])
    );

    const paso = weeks.length ? areaAncho / weeks.length : areaAncho;
    const barW = Math.min(26, Math.max(10, paso * 0.28));

    return (
        <div className="est-svg-wrap">
            <svg
                className="est-svg-chart"
                viewBox={`0 0 ${ancho} ${alto}`}
                role="img"
                aria-label="Asistencia acumulada por semana y género"
            >
                {[0, 0.5, 1].map((f) => {
                    const y = padSup + areaAlto - areaAlto * f;
                    const etiqueta = Math.round(maxVal * f);
                    return (
                        <g key={f}>
                            <line
                                x1={padIzq}
                                y1={y}
                                x2={ancho - padDer}
                                y2={y}
                                stroke="var(--color-borde)"
                                strokeDasharray={f === 0 ? undefined : '4 4'}
                            />
                            <text
                                x={padIzq - 6}
                                y={y + 4}
                                textAnchor="end"
                                fontSize="10"
                                fill="var(--color-texto-mutado)"
                            >
                                {etiqueta}
                            </text>
                        </g>
                    );
                })}

                {weeks.map((w, idx) => {
                    const cx = padIzq + paso * idx + paso / 2;
                    const hM = (w.total.males / maxVal) * areaAlto;
                    const hF = (w.total.females / maxVal) * areaAlto;

                    return (
                        <g key={w.weekNumber}>
                            <rect
                                x={cx - barW - 2}
                                y={padSup + areaAlto - hM}
                                width={barW}
                                height={hM}
                                rx="4"
                                fill="var(--color-varon)"
                            >
                                <title>{`Semana ${w.weekNumber} - Varones: ${w.total.males}`}</title>
                            </rect>
                            <rect
                                x={cx + 2}
                                y={padSup + areaAlto - hF}
                                width={barW}
                                height={hF}
                                rx="4"
                                fill="var(--color-hembra)"
                            >
                                <title>{`Semana ${w.weekNumber} - Hembras: ${w.total.females}`}</title>
                            </rect>
                            <text
                                x={cx}
                                y={alto - 14}
                                textAnchor="middle"
                                fontSize="11"
                                fontWeight="700"
                                fill="var(--color-texto-secundario)"
                            >
                                {`Sem. ${w.weekNumber}`}
                            </text>
                        </g>
                    );
                })}
            </svg>
        </div>
    );
}

function Estadisticas() {
    const [pestana, setPestana] = useState('asistencia');
    const [filtros, setFiltros] = useState({
        grade: '',
        section: '',
        year: 2026,
        month: 11,
        week: 0,
        period: '2026-2027',
    });

    // Campos opcionales que el usuario puede escribir antes de imprimir el formato
    const [docentesFormato, setDocentesFormato] = useState('');
    const [fechaFormato, setFechaFormato] = useState('');

    const [cargando, setCargando] = useState(false);
    const [error, setError] = useState('');
    const [datos, setDatos] = useState({
        asistencia: null,
        ingresos: null,
        retiros: null,
        noReinscritos: null,
        formato: null,
    });

    const semanasMes = useMemo(
        () => construirSemanasDelMes(filtros.year, filtros.month),
        [filtros.year, filtros.month]
    );

    const cargarDatos = useCallback(async () => {
        setCargando(true);
        setError('');
        try {
            if (pestana === 'asistencia') {
                const res = await obtenerAsistenciaEstadistica(filtros);
                setDatos((prev) => ({ ...prev, asistencia: res }));
            } else if (pestana === 'ingresos') {
                const res = await obtenerIngresosEstadistica(filtros);
                setDatos((prev) => ({ ...prev, ingresos: res }));
            } else if (pestana === 'retiros') {
                const res = await obtenerRetirosEstadistica(filtros);
                setDatos((prev) => ({ ...prev, retiros: res }));
            } else if (pestana === 'no-reinscritos') {
                const res = await obtenerNoReinscritosEstadistica(filtros);
                setDatos((prev) => ({ ...prev, noReinscritos: res }));
            } else if (pestana === 'formato') {
                const res = await obtenerFormatoMensualEstadistica(filtros);
                setDatos((prev) => ({ ...prev, formato: res }));
            }
        } catch (err) {
            setError(err?.message || 'Error inesperado al consultar estadísticas.');
        } finally {
            setCargando(false);
        }
    }, [pestana, filtros]);

    useEffect(() => {
        cargarDatos();
    }, [cargarDatos]);

    const actualizarFiltro = (clave, valor) => {
        setFiltros((prev) => {
            const siguiente = { ...prev, [clave]: valor };
            if (clave === 'month' || clave === 'year') {
                siguiente.week = 0;
            }
            return siguiente;
        });
    };

    const limpiarFiltros = () => {
        setFiltros({
            grade: '',
            section: '',
            year: 2026,
            month: 11,
            week: 0,
            period: '2026-2027',
        });
    };

    const renderAsistencia = () => {
        const rep = datos.asistencia;
        if (!rep || rep.rows.length === 0) {
            return (
                <EstadoVacio
                    titulo="Sin registros de asistencia"
                    mensaje={`No hay datos de asistencia para ${NOMBRES_MESES[filtros.month - 1]} ${filtros.year} con los filtros actuales.`}
                    onLimpiar={limpiarFiltros}
                />
            );
        }

        const inscripcionTotal = rep.rows.reduce((s, r) => s + r.enrolled.total, 0);
        const mediaGlobal = rep.workingDays > 0 ? rep.totals.total / rep.workingDays : null;
        const pctGlobal =
            mediaGlobal != null && inscripcionTotal > 0
                ? (mediaGlobal * 100) / inscripcionTotal
                : null;
        const maxAula = Math.max(1, ...rep.rows.map((r) => r.totalAttendance.total));

        const semanasVisibles = filtros.week
            ? rep.weeks.filter((w) => w.weekNumber === Number(filtros.week))
            : rep.weeks;

        return (
            <>
                <div className="est-kpis">
                    <div className="est-kpi">
                        <span className="est-kpi-label">Inscripción filtrada</span>
                        <span className="est-kpi-valor est-kpi-valor--primario">{inscripcionTotal}</span>
                        <span className="est-kpi-sub">{rep.rows.length} aula(s)</span>
                    </div>
                    <div className="est-kpi">
                        <span className="est-kpi-label">Total asistencias</span>
                        <span className="est-kpi-valor">{rep.totals.total}</span>
                        <span className="est-kpi-sub">
                            V: {rep.totals.males} · H: {rep.totals.females}
                        </span>
                    </div>
                    <div className="est-kpi">
                        <span className="est-kpi-label">Asistencia media</span>
                        <span className="est-kpi-valor est-kpi-valor--varon">
                            {fmtDecimal(mediaGlobal) || '—'}
                        </span>
                        <span className="est-kpi-sub">
                            {rep.workingDays} día(s) hábil(es)
                        </span>
                    </div>
                    <div className="est-kpi">
                        <span className="est-kpi-label">Porcentaje asistencia</span>
                        <span className="est-kpi-valor est-kpi-valor--verde">
                            {fmtPct(pctGlobal) || '—'}
                        </span>
                        <span className="est-kpi-sub">Media × 100 / Inscripción</span>
                    </div>
                </div>

                <div className="est-grid-2">
                    <section className="est-card">
                        <div className="est-card-header">
                            <div>
                                <h2 className="est-card-titulo">Asistencia por semana (Lunes a Viernes)</h2>
                                <p className="est-card-subtitulo">
                                    {NOMBRES_MESES[rep.month - 1]} {rep.year}
                                </p>
                            </div>
                            <div className="est-leyenda">
                                <span className="est-leyenda-item">
                                    <span className="est-punto est-punto--varon" /> Varones
                                </span>
                                <span className="est-leyenda-item">
                                    <span className="est-punto est-punto--hembra" /> Hembras
                                </span>
                            </div>
                        </div>
                        <GraficoSemanalSVG weeks={semanasVisibles} />
                    </section>

                    <section className="est-card">
                        <div className="est-card-header">
                            <div>
                                <h2 className="est-card-titulo">Distribución por sala / grado</h2>
                                <p className="est-card-subtitulo">Total acumulado del periodo</p>
                            </div>
                        </div>
                        <div className="est-barras-lista">
                            {rep.rows.map((r) => {
                                const wM = (r.totalAttendance.males / maxAula) * 100;
                                const wF = (r.totalAttendance.females / maxAula) * 100;
                                return (
                                    <div key={r.classroomId} className="est-barra-fila">
                                        <span className="est-barra-label" title={`${r.grade} ${r.section}`}>
                                            {r.grade} "{r.section}"
                                        </span>
                                        <div className="est-barra-track">
                                            <div
                                                className="est-barra-seg est-barra-seg--varon"
                                                style={{ width: `${wM}%` }}
                                                title={`Varones: ${r.totalAttendance.males}`}
                                            />
                                            <div
                                                className="est-barra-seg est-barra-seg--hembra"
                                                style={{ width: `${wF}%` }}
                                                title={`Hembras: ${r.totalAttendance.females}`}
                                            />
                                        </div>
                                        <span className="est-barra-valor">{r.totalAttendance.total}</span>
                                    </div>
                                );
                            })}
                        </div>
                    </section>
                </div>

                <section className="est-card">
                    <div className="est-card-header">
                        <div>
                            <h2 className="est-card-titulo">Resumen por aula</h2>
                            <p className="est-card-subtitulo">
                                Si el divisor es 0, el promedio o porcentaje se muestra vacío.
                            </p>
                        </div>
                    </div>
                    <div className="est-tabla-wrap">
                        <table className="est-tabla">
                            <thead>
                                <tr>
                                    <th>Sala / Grado</th>
                                    <th>Sección</th>
                                    <th className="est-num">Inscritos (V/H/T)</th>
                                    <th className="est-num">Varones</th>
                                    <th className="est-num">Hembras</th>
                                    <th className="est-num">Total Asist.</th>
                                    <th className="est-num">Media</th>
                                    <th className="est-num">% Asist.</th>
                                </tr>
                            </thead>
                            <tbody>
                                {rep.rows.map((r) => (
                                    <tr key={r.classroomId}>
                                        <td><strong>{r.grade}</strong></td>
                                        <td>{r.section}</td>
                                        <td className="est-num">
                                            {r.enrolled.males} / {r.enrolled.females} / {r.enrolled.total}
                                        </td>
                                        <td className="est-num est-txt-varon">{r.totalAttendance.males}</td>
                                        <td className="est-num est-txt-hembra">{r.totalAttendance.females}</td>
                                        <td className="est-num"><strong>{r.totalAttendance.total}</strong></td>
                                        <td className="est-num">{fmtDecimal(r.average)}</td>
                                        <td className="est-num">{fmtPct(r.percentage)}</td>
                                    </tr>
                                ))}
                            </tbody>
                            <tfoot>
                                <tr>
                                    <td colSpan="3">Total general</td>
                                    <td className="est-num est-txt-varon">{rep.totals.males}</td>
                                    <td className="est-num est-txt-hembra">{rep.totals.females}</td>
                                    <td className="est-num">{rep.totals.total}</td>
                                    <td className="est-num">{fmtDecimal(mediaGlobal)}</td>
                                    <td className="est-num">{fmtPct(pctGlobal)}</td>
                                </tr>
                            </tfoot>
                        </table>
                    </div>
                </section>

                <section className="est-card">
                    <div className="est-card-header">
                        <div>
                            <h2 className="est-card-titulo">Detalle diario por semana</h2>
                            <p className="est-card-subtitulo">
                                Solo días hábiles de lunes a viernes
                            </p>
                        </div>
                    </div>
                    <div className="est-tabla-wrap">
                        <table className="est-tabla">
                            <thead>
                                <tr>
                                    <th>Semana</th>
                                    <th>Fecha</th>
                                    <th>Día</th>
                                    <th className="est-num">Presentes V</th>
                                    <th className="est-num">Presentes H</th>
                                    <th className="est-num">Total Pres.</th>
                                    <th className="est-num">Inasistentes</th>
                                </tr>
                            </thead>
                            <tbody>
                                {semanasVisibles.flatMap((w) =>
                                    w.days.map((d) => (
                                        <tr key={d.date}>
                                            <td>Semana {w.weekNumber}</td>
                                            <td>{d.date}</td>
                                            <td>{d.weekday}</td>
                                            {d.holiday ? (
                                                <td colSpan="4">
                                                    <span className="est-badge est-badge--feriado">
                                                        {d.holiday}
                                                    </span>
                                                </td>
                                            ) : (
                                                <>
                                                    <td className="est-num est-txt-varon">{d.present.males}</td>
                                                    <td className="est-num est-txt-hembra">{d.present.females}</td>
                                                    <td className="est-num"><strong>{d.present.total}</strong></td>
                                                    <td className="est-num">{d.absent.total}</td>
                                                </>
                                            )}
                                        </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </section>
            </>
        );
    };

    const renderIngresos = () => {
        const rep = datos.ingresos;
        if (!rep || rep.items.length === 0) {
            return (
                <EstadoVacio
                    titulo="Sin ingresos en este periodo"
                    mensaje={`No hay alumnos inscritos en ${NOMBRES_MESES[filtros.month - 1]} ${filtros.year} con los filtros actuales.`}
                    onLimpiar={limpiarFiltros}
                />
            );
        }

        const porGrado = Object.entries(
            rep.items.reduce((acc, it) => {
                acc[it.grade] = (acc[it.grade] || 0) + 1;
                return acc;
            }, {})
        );
        const maxG = Math.max(1, ...porGrado.map(([, c]) => c));

        return (
            <>
                <div className="est-kpis est-kpis--3">
                    <div className="est-kpi">
                        <span className="est-kpi-label">Varones ingresados</span>
                        <span className="est-kpi-valor est-kpi-valor--varon">{rep.totals.males}</span>
                    </div>
                    <div className="est-kpi">
                        <span className="est-kpi-label">Hembras ingresadas</span>
                        <span className="est-kpi-valor est-kpi-valor--hembra">{rep.totals.females}</span>
                    </div>
                    <div className="est-kpi">
                        <span className="est-kpi-label">Total ingresos</span>
                        <span className="est-kpi-valor est-kpi-valor--primario">{rep.totals.total}</span>
                        <span className="est-kpi-sub">{NOMBRES_MESES[rep.month - 1]} {rep.year}</span>
                    </div>
                </div>

                <div className="est-grid-2">
                    <section className="est-card">
                        <div className="est-card-header">
                            <div>
                                <h2 className="est-card-titulo">Listado de ingresos</h2>
                                <p className="est-card-subtitulo">Fuente prevista: students.date</p>
                            </div>
                        </div>
                        <div className="est-tabla-wrap">
                            <table className="est-tabla">
                                <thead>
                                    <tr>
                                        <th>C. Escolar</th>
                                        <th>Alumno</th>
                                        <th>Género</th>
                                        <th>Grado</th>
                                        <th>Fecha</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {rep.items.map((it) => (
                                        <tr key={it.idSchool}>
                                            <td>{it.idSchool}</td>
                                            <td><strong>{it.lastName}</strong>, {it.name}</td>
                                            <td>
                                                <span className={`est-badge ${it.gender === 'Varón' ? 'est-badge--varon' : 'est-badge--hembra'}`}>
                                                    {it.gender}
                                                </span>
                                            </td>
                                            <td>{it.grade} "{it.section}"</td>
                                            <td>{it.date}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </section>

                    <section className="est-card">
                        <div className="est-card-header">
                            <div>
                                <h2 className="est-card-titulo">Ingresos por grado</h2>
                                <p className="est-card-subtitulo">Conteo mensual</p>
                            </div>
                        </div>
                        <div className="est-barras-lista">
                            {porGrado.map(([grado, cant]) => (
                                <div key={grado} className="est-barra-fila">
                                    <span className="est-barra-label">{grado}</span>
                                    <div className="est-barra-track">
                                        <div
                                            className="est-barra-seg est-barra-seg--primario"
                                            style={{ width: `${(cant / maxG) * 100}%` }}
                                        />
                                    </div>
                                    <span className="est-barra-valor">{cant}</span>
                                </div>
                            ))}
                        </div>
                    </section>
                </div>
            </>
        );
    };

    const renderRetiros = () => {
        const rep = datos.retiros;
        if (!rep || rep.items.length === 0) {
            return (
                <EstadoVacio
                    titulo="Sin retiros en este periodo"
                    mensaje={`No hay retiros registrados en ${NOMBRES_MESES[filtros.month - 1]} ${filtros.year} con los filtros actuales.`}
                    onLimpiar={limpiarFiltros}
                />
            );
        }

        const porMotivo = Object.entries(
            rep.items.reduce((acc, it) => {
                acc[it.reason] = (acc[it.reason] || 0) + 1;
                return acc;
            }, {})
        );
        const maxM = Math.max(1, ...porMotivo.map(([, c]) => c));

        return (
            <>
                <div className="est-kpis est-kpis--3">
                    <div className="est-kpi">
                        <span className="est-kpi-label">Varones retirados</span>
                        <span className="est-kpi-valor est-kpi-valor--varon">{rep.totals.males}</span>
                    </div>
                    <div className="est-kpi">
                        <span className="est-kpi-label">Hembras retiradas</span>
                        <span className="est-kpi-valor est-kpi-valor--hembra">{rep.totals.females}</span>
                    </div>
                    <div className="est-kpi">
                        <span className="est-kpi-label">Total retiros</span>
                        <span className="est-kpi-valor est-kpi-valor--primario">{rep.totals.total}</span>
                        <span className="est-kpi-sub">{NOMBRES_MESES[rep.month - 1]} {rep.year}</span>
                    </div>
                </div>

                <div className="est-grid-2">
                    <section className="est-card">
                        <div className="est-card-header">
                            <div>
                                <h2 className="est-card-titulo">Listado de retiros</h2>
                                <p className="est-card-subtitulo">Fuente prevista: withdraw.efective_date</p>
                            </div>
                        </div>
                        <div className="est-tabla-wrap">
                            <table className="est-tabla">
                                <thead>
                                    <tr>
                                        <th>Alumno</th>
                                        <th>Género</th>
                                        <th>Grado</th>
                                        <th>Fecha efectiva</th>
                                        <th>Motivo</th>
                                        <th>Plantel receptor</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {rep.items.map((it) => (
                                        <tr key={it.withdrawId}>
                                            <td><strong>{it.lastName}</strong>, {it.name}</td>
                                            <td>
                                                <span className={`est-badge ${it.gender === 'Varón' ? 'est-badge--varon' : 'est-badge--hembra'}`}>
                                                    {it.gender}
                                                </span>
                                            </td>
                                            <td>{it.grade} "{it.section}"</td>
                                            <td>{it.effectiveDate}</td>
                                            <td>{it.reason}</td>
                                            <td>{it.receivingSchool}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </section>

                    <section className="est-card">
                        <div className="est-card-header">
                            <div>
                                <h2 className="est-card-titulo">Retiros por motivo</h2>
                                <p className="est-card-subtitulo">Conteo mensual</p>
                            </div>
                        </div>
                        <div className="est-barras-lista">
                            {porMotivo.map(([motivo, cant]) => (
                                <div key={motivo} className="est-barra-fila">
                                    <span className="est-barra-label" title={motivo}>{motivo}</span>
                                    <div className="est-barra-track">
                                        <div
                                            className="est-barra-seg est-barra-seg--hembra"
                                            style={{ width: `${(cant / maxM) * 100}%` }}
                                        />
                                    </div>
                                    <span className="est-barra-valor">{cant}</span>
                                </div>
                            ))}
                        </div>
                    </section>
                </div>
            </>
        );
    };

    const renderNoReinscritos = () => {
        const rep = datos.noReinscritos;
        return (
            <>
                <div className="est-aviso est-aviso--alerta">
                    <IconoAlerta size={18} />
                    <span>
                        <strong>Pendiente de acuerdo con el equipo:</strong> hoy la base de datos no guarda periodo escolar ni historial de inscripciones. Estos son datos de ejemplo que excluyen egresados de 6to Grado y alumnos retirados.
                    </span>
                </div>

                {!rep || rep.items.length === 0 ? (
                    <EstadoVacio
                        titulo="Sin alumnos pendientes por reinscripción"
                        mensaje="No se encontraron alumnos del periodo anterior sin reinscripción con los filtros actuales."
                        onLimpiar={limpiarFiltros}
                    />
                ) : (
                    <>
                        <div className="est-kpis est-kpis--3">
                            <div className="est-kpi">
                                <span className="est-kpi-label">Varones</span>
                                <span className="est-kpi-valor est-kpi-valor--varon">{rep.totals.males}</span>
                            </div>
                            <div className="est-kpi">
                                <span className="est-kpi-label">Hembras</span>
                                <span className="est-kpi-valor est-kpi-valor--hembra">{rep.totals.females}</span>
                            </div>
                            <div className="est-kpi">
                                <span className="est-kpi-label">Total no reinscritos</span>
                                <span className="est-kpi-valor est-kpi-valor--primario">{rep.totals.total}</span>
                                <span className="est-kpi-sub">
                                    {rep.previousPeriod} → {rep.currentPeriod}
                                </span>
                            </div>
                        </div>

                        <section className="est-card">
                            <div className="est-card-header">
                                <div>
                                    <h2 className="est-card-titulo">Alumnos no reinscritos</h2>
                                    <p className="est-card-subtitulo">
                                        Comparación entre periodo {rep.previousPeriod} y {rep.currentPeriod} (excluye 6to Grado y retirados)
                                    </p>
                                </div>
                            </div>
                            <div className="est-tabla-wrap">
                                <table className="est-tabla">
                                    <thead>
                                        <tr>
                                            <th>C. Escolar</th>
                                            <th>Alumno</th>
                                            <th>Género</th>
                                            <th>Grado anterior</th>
                                            <th>Sección</th>
                                            <th>Periodo anterior</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {rep.items.map((it) => (
                                            <tr key={it.idSchool}>
                                                <td>{it.idSchool}</td>
                                                <td><strong>{it.lastName}</strong>, {it.name}</td>
                                                <td>
                                                    <span className={`est-badge ${it.gender === 'Varón' ? 'est-badge--varon' : 'est-badge--hembra'}`}>
                                                        {it.gender}
                                                    </span>
                                                </td>
                                                <td>{it.previousGrade}</td>
                                                <td>{it.previousSection}</td>
                                                <td>{it.previousPeriod}</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        </section>
                    </>
                )}
            </>
        );
    };

    const renderFormato = () => {
        const rep = datos.formato;
        if (!rep) return null;

        return (
            <section className="est-card">
                <div className="est-card-header">
                    <div>
                        <h2 className="est-card-titulo">Formato Mensual Oficial</h2>
                        <p className="est-card-subtitulo">
                            Vista previa tamaño carta. <strong>Firma</strong> y <strong>días hábiles</strong> quedan en blanco al imprimir, pero los días hábiles se usan internamente para calcular promedios y porcentajes.
                        </p>
                    </div>
                    {!filtros.grade && (
                        <span className="est-badge est-badge--feriado">
                            Mostrando {rep.grado} "{rep.seccion}" (elige un grado arriba para cambiar)
                        </span>
                    )}
                </div>

                <div className="est-formato-barra">
                    <div className="est-campo">
                        <label htmlFor="est-docentes">Docentes (opcional)</label>
                        <input
                            id="est-docentes"
                            type="text"
                            className="est-input"
                            placeholder="Ej. Prof. Ana Pérez"
                            value={docentesFormato}
                            onChange={(e) => setDocentesFormato(e.target.value)}
                        />
                    </div>
                    <div className="est-campo">
                        <label htmlFor="est-fecha-formato">Fecha pie (opcional)</label>
                        <input
                            id="est-fecha-formato"
                            type="text"
                            className="est-input"
                            placeholder="Ej. 30/11/2026"
                            value={fechaFormato}
                            onChange={(e) => setFechaFormato(e.target.value)}
                        />
                    </div>
                    <button
                        type="button"
                        className="est-btn est-btn--primario"
                        onClick={() => window.print()}
                    >
                        <IconoImprimir size={16} />
                        <span>Imprimir formato</span>
                    </button>
                </div>

                <div className="est-formato-preview">
                    <FormatoAsistencia
                        {...rep}
                        docentes={docentesFormato}
                        fechaFirma={fechaFormato}
                    />
                </div>
            </section>
        );
    };

    return (
        <div className="estadisticas-contenedor">
            {/* Encabezado institucional siguiendo la referencia de Dashboard */}
            <header className="est-banner">
                <div className="est-banner-izq">
                    <div className="est-banner-escudo" aria-hidden="true">
                        <IconoEscudo size={22} />
                    </div>
                    <div className="est-banner-titulos">
                        <span className="est-banner-institucion">U.E.M. GREGORIO ROMERO</span>
                        <h1 className="est-banner-titulo">Estadísticas y Reportes</h1>
                    </div>
                </div>
                <div className="est-banner-der">
                    {USANDO_DATOS_EJEMPLO && (
                        <span className="est-banner-pill est-banner-pill--demo">
                            <IconoGraficos size={14} />
                            <span>Datos de ejemplo (Etapa 2)</span>
                        </span>
                    )}
                    <span className="est-banner-pill">
                        <IconoCalendario size={14} />
                        <span>{NOMBRES_MESES[filtros.month - 1]} {filtros.year}</span>
                    </span>
                </div>
            </header>

            {/* Filtros globales */}
            <section className="est-card" aria-label="Filtros de estadísticas">
                <div className="est-filtros-grid">
                    <div className="est-campo">
                        <label htmlFor="est-grado">Sala / Grado</label>
                        <select
                            id="est-grado"
                            className="est-select"
                            value={filtros.grade}
                            onChange={(e) => actualizarFiltro('grade', e.target.value)}
                        >
                            <option value="">Todos</option>
                            {TODOS_LOS_GRADOS.map((g) => (
                                <option key={g.id} value={g.nombre}>
                                    {g.nombre}
                                </option>
                            ))}
                        </select>
                    </div>

                    <div className="est-campo">
                        <label htmlFor="est-seccion">Sección</label>
                        <select
                            id="est-seccion"
                            className="est-select"
                            value={filtros.section}
                            onChange={(e) => actualizarFiltro('section', e.target.value)}
                        >
                            <option value="">Todas</option>
                            {SECCIONES_DISPONIBLES.map((s) => (
                                <option key={s} value={s}>
                                    {s}
                                </option>
                            ))}
                        </select>
                    </div>

                    <div className="est-campo">
                        <label htmlFor="est-mes">Mes</label>
                        <select
                            id="est-mes"
                            className="est-select"
                            value={filtros.month}
                            onChange={(e) => actualizarFiltro('month', Number(e.target.value))}
                        >
                            {NOMBRES_MESES.map((m, idx) => (
                                <option key={m} value={idx + 1}>
                                    {m}
                                </option>
                            ))}
                        </select>
                    </div>

                    <div className="est-campo">
                        <label htmlFor="est-anio">Año</label>
                        <select
                            id="est-anio"
                            className="est-select"
                            value={filtros.year}
                            onChange={(e) => actualizarFiltro('year', Number(e.target.value))}
                        >
                            {ANIOS_DISPONIBLES.map((a) => (
                                <option key={a} value={a}>
                                    {a}
                                </option>
                            ))}
                        </select>
                    </div>

                    <div className="est-campo">
                        <label htmlFor="est-semana">Semana</label>
                        <select
                            id="est-semana"
                            className="est-select"
                            value={filtros.week}
                            onChange={(e) => actualizarFiltro('week', Number(e.target.value))}
                            disabled={pestana !== 'asistencia'}
                        >
                            <option value={0}>Todo el mes</option>
                            {semanasMes.map((s) => (
                                <option key={s.weekNumber} value={s.weekNumber}>
                                    Semana {s.weekNumber} ({s.startDate.slice(8)}–{s.endDate.slice(8)})
                                </option>
                            ))}
                        </select>
                    </div>

                    <button type="button" className="est-btn" onClick={limpiarFiltros}>
                        Limpiar
                    </button>
                </div>
            </section>

            {/* Navegación por pestañas */}
            <nav className="est-tabs" aria-label="Secciones de estadísticas">
                {PESTANAS.map(({ id, label, Icono }) => (
                    <button
                        key={id}
                        type="button"
                        className={`est-tab ${pestana === id ? 'est-tab--activa' : ''}`}
                        onClick={() => setPestana(id)}
                    >
                        <Icono size={16} />
                        <span>{label}</span>
                    </button>
                ))}
            </nav>

            {/* Contenido de la pestaña activa */}
            {error ? (
                <EstadoError mensaje={error} onReintentar={cargarDatos} />
            ) : cargando ? (
                <EstadoCarga />
            ) : (
                <>
                    {pestana === 'asistencia' && renderAsistencia()}
                    {pestana === 'ingresos' && renderIngresos()}
                    {pestana === 'retiros' && renderRetiros()}
                    {pestana === 'no-reinscritos' && renderNoReinscritos()}
                    {pestana === 'formato' && renderFormato()}
                </>
            )}
        </div>
    );
}

export default Estadisticas;
