import './FormatoAsistencia.css';

const MESES = [
    'Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio',
    'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre',
];
const DIAS = ['D', 'L', 'M', 'M', 'J', 'V', 'S'];

const num = (n) => (n == null || Number.isNaN(n) ? '' : n.toLocaleString('es-VE', { maximumFractionDigits: 2 }));
const Linea = ({ v, w }) => (
    <span className="linea" style={w ? { flex: 'none', width: w } : null}>
        {v}
    </span>
);
const VHT = ({ d = {} }) => (
    <>
        V.<Linea v={d.v} />H.<Linea v={d.h} />T.<Linea v={d.t} />
    </>
);

function Movimientos({ titulo, filas = [] }) {
    const cols = [
        ['nombre', 'NOMBRES Y APELLIDOS'],
        ['fechaNac', 'FEC. NAC.'],
        ['fechaIng', 'FEC. ING.'],
        ['cedula', 'C/ESCOLAR'],
        ['dependencia', 'DEPENDENCIA'],
        ['motivo', 'MOTIVO'],
        ['vueltaPatria', 'VUELTA A LA PATRIA'],
        ['emigra', 'EMIGRA DEL MISMO PAÍS'],
    ];
    const total = Math.max(4, filas.length);
    return (
        <>
            <b>{titulo}</b>
            <table className="mov">
                <thead>
                    <tr>
                        {cols.map(([k, t]) => (
                            <th key={k}>{t}</th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {Array.from({ length: total }, (_, i) => (
                        <tr key={i}>
                            {cols.map(([k]) => (
                                <td key={k}>{filas[i]?.[k]}</td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </>
    );
}

/**
 * Formato oficial mensual de estadística (tamaño carta).
 * Regla institucional: FIRMA y DÍAS HÁBILES quedan siempre en blanco en el documento,
 * pero `habiles` se sigue usando internamente para calcular promedios y porcentajes.
 *
 * mes: 1-12
 * asistencia: { [día]: { v, h } }   feriados: { [día]: "texto" }
 * inscripcion / finDeMes / totalIngresos / totalEgresos: { v, h, t }
 * edades: [{ edad, v, h }]  (máximo 3 columnas)
 */
export default function FormatoAsistencia({
    mes, anio, grado, seccion, docentes, asistencia = {}, feriados = {},
    inscripcion, finDeMes, totalIngresos, totalEgresos, edades = [],
    ingresos, egresos, fechaFirma, logoEscuela, logoAlcaldia,
}) {
    const diasDelMes = mes && anio ? new Date(anio, mes, 0).getDate() : 0;
    const registros = Object.values(asistencia);
    const hayDatos = registros.length > 0;
    const habiles = registros.length;
    const sumV = registros.reduce((s, r) => s + (r?.v ?? 0), 0);
    const sumH = registros.reduce((s, r) => s + (r?.h ?? 0), 0);

    // Divisor 0 -> null (casilla vacía)
    const media = (x) => (hayDatos && habiles > 0 ? x / habiles : null);
    // Según el formato oficial de la escuela: V% + H% = T% usando inscripción total
    const pct = (x) => (hayDatos && habiles > 0 && inscripcion?.t > 0
        ? (media(x) * 100) / inscripcion.t
        : null);
    const fmtPct = (v) => (v == null || Number.isNaN(v) ? '' : `${Math.round(v)} %`);

    const sumEdad = (k) => (edades.length ? edades.reduce((s, e) => s + (e?.[k] ?? 0), 0) : null);
    const columnas = [0, 1, 2].map((i) => edades[i]);

    return (
        <div className="hoja">
            <header>
                <div className="logo">{logoEscuela && <img src={logoEscuela} alt="" />}</div>
                <div>
                    REPÚBLICA BOLIVARIANA DE VENEZUELA<br />
                    MINISTERIO DEL PODER POPULAR PARA LA EDUCACIÓN<br />
                    U.E.M. MAESTRO GREGORIO ROMERO<br />
                    LA ARBOLEDA – EDO. NVA. ESPARTA<br />
                    ESTADÍSTICA MENSUAL
                </div>
                <div className="logo">{logoAlcaldia && <img src={logoAlcaldia} alt="" />}</div>
            </header>
            <b>ASISTENCIA MEDIA</b>

            <div className="cuerpo">
                <div>
                    <table className="dias">
                        <thead>
                            <tr>
                                <th>FECHA</th>
                                <th>DÍA</th>
                                <th>VARONES</th>
                                <th>HEMBRAS</th>
                                <th>TOTAL</th>
                            </tr>
                        </thead>
                        <tbody>
                            {Array.from({ length: 31 }, (_, i) => {
                                const d = i + 1;
                                const existe = d <= diasDelMes;
                                const r = asistencia[d];
                                return (
                                    <tr key={d}>
                                        <th>{d}</th>
                                        <td>{existe && DIAS[new Date(anio, mes - 1, d).getDay()]}</td>
                                        {feriados[d] ? (
                                            <td colSpan="3">{feriados[d]}</td>
                                        ) : (
                                            <>
                                                <td>{r?.v}</td>
                                                <td>{r?.h}</td>
                                                <td>{r && (r.v ?? 0) + (r.h ?? 0)}</td>
                                            </>
                                        )}
                                    </tr>
                                );
                            })}
                            <tr>
                                <th colSpan="2">TOTAL</th>
                                <td>{hayDatos ? sumV : ''}</td>
                                <td>{hayDatos ? sumH : ''}</td>
                                <td>{hayDatos ? sumV + sumH : ''}</td>
                            </tr>
                        </tbody>
                    </table>
                    {/* Firma siempre en blanco */}
                    <div className="fila">FIRMA:<Linea /></div>
                    <div className="fila">FECHA:<Linea v={fechaFirma} /></div>
                </div>

                <div className="datos">
                    <div className="fila">MES:<Linea v={MESES[mes - 1]} />DE<Linea v={anio} /></div>
                    <div className="fila">SALA/GRADO:<Linea v={grado} />SECCIÓN:<Linea v={seccion} /></div>
                    <div className="fila">DOCENTES:<Linea v={docentes} /></div>
                    <div>INSCRIPCIÓN PARA EL PRIMERO DEL PRESENTE</div>
                    <div className="fila">MES:<Linea v={MESES[mes - 1]} /><VHT d={inscripcion} /></div>
                    <table>
                        <thead>
                            <tr>
                                <th>INGRESOS</th>
                                <th>EGRESOS</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><div className="fila"><VHT d={totalIngresos} /></div></td>
                                <td><div className="fila"><VHT d={totalEgresos} /></div></td>
                            </tr>
                        </tbody>
                    </table>
                    <div className="fila">TOTAL DE ALUMNOS INSCRITOS AL FIN DE MES.<Linea v={finDeMes?.t} /></div>
                    <div className="fila"><VHT d={finDeMes} /></div>
                    <table className="edad">
                        <tbody>
                            <tr>
                                <th>EDAD</th>
                                {columnas.map((e, i) => <td key={i}>{e?.edad}</td>)}
                                <td>T</td>
                            </tr>
                            {[['VARONES', 'v'], ['HEMBRAS', 'h']].map(([t, k]) => (
                                <tr key={k}>
                                    <th>{t}</th>
                                    {columnas.map((e, i) => <td key={i}>{e?.[k]}</td>)}
                                    <td>{sumEdad(k)}</td>
                                </tr>
                            ))}
                            <tr>
                                <th>TOTAL</th>
                                {columnas.map((e, i) => <td key={i}>{e ? (e.v ?? 0) + (e.h ?? 0) : ''}</td>)}
                                <td>{edades.length ? sumEdad('v') + sumEdad('h') : ''}</td>
                            </tr>
                        </tbody>
                    </table>
                    <div>OBTÉNGASE ESTA FÓRMULA</div>
                    <div>
                        ASISTENCIA MEDIA:{' '}
                        <span className="frac">
                            <span>TOTAL ASISTENCIA MENSUAL</span>
                            <span>DÍAS HÁBILES EN EL MES</span>
                        </span>
                    </div>
                    <div>
                        PORCENTAJE ASISTENCIA:{' '}
                        <span className="frac">
                            <span>ASISTENCIA MEDIA X 100</span>
                            <span>INSCRIPCIÓN</span>
                        </span>
                    </div>
                    <div>
                        {/* Días hábiles siempre en blanco (solo se usa internamente para promedios) */}
                        <div className="fila">DÍAS HÁBILES EN EL MES.<Linea /></div>
                        <div className="fila">
                            ASISTENCIA PROMEDIO,{' '}
                            <VHT d={{ v: num(media(sumV)), h: num(media(sumH)), t: num(media(sumV + sumH)) }} />
                        </div>
                        <div className="fila">
                            PORCENTAJE ASISTENCIA,{' '}
                            <VHT d={{ v: fmtPct(pct(sumV)), h: fmtPct(pct(sumH)), t: fmtPct(pct(sumV + sumH)) }} />
                        </div>
                    </div>
                </div>
            </div>

            <Movimientos titulo="INGRESOS." filas={ingresos} />
            <Movimientos titulo="EGRESOS." filas={egresos} />
        </div>
    );
}
