import { useState, useEffect, useRef } from 'react';
import {
    NIVELES,
    TURNOS,
    TODOS_LOS_GRADOS,
    GENEROS,
} from '../../constants/estructuraEscolar';
import { getAlumnos } from '../../data/mockAlumnos';
import { useNotificaciones } from '../../context/NotificacionesContext';
import {
    IconoCandado,
    IconoEditar,
    IconoGuardar,
    IconoBuscar,
    IconoCheck,
    IconoAlerta,
    IconoSol,
    IconoLuna,
    IconoRestaurar,
} from '../../components/Iconos';
import './Cupos.css';

const CLAVE_STORAGE_CUPOS = 'atenea_config_cupos_v1';
const CAPACIDAD_POR_DEFECTO = 30;
const CAPACIDAD_MAXIMA_PERMITIDA = 60;
const UMBRAL_ALERTA_PORCENTAJE = 80;

const VALORES_SIN_CONDICION = new Set([
    '',
    'no',
    'n/a',
    'na',
    'ninguno',
    'ninguna',
    'ninguna conocida',
    'ninguno conocido',
    'no aplica',
    'sin diagnostico',
    'sin diagnóstico',
    '-',
]);

function obtenerClaveCurso(turno, gradoId) {
    return `${turno}__${gradoId}`;
}

function construirConfiguracionInicial() {
    const config = {};
    [TURNOS.MANANA, TURNOS.TARDE].forEach((turno) => {
        TODOS_LOS_GRADOS.forEach((grado) => {
            config[obtenerClaveCurso(turno, grado.id)] = {
                capacidad: CAPACIDAD_POR_DEFECTO,
                bloqueoManual: false,
                actualizadoEn: null,
            };
        });
    });
    return config;
}

function cargarConfiguracionCupos() {
    const base = construirConfiguracionInicial();
    try {
        const guardado = localStorage.getItem(CLAVE_STORAGE_CUPOS);
        if (!guardado) return base;
        return { ...base, ...JSON.parse(guardado) };
    } catch {
        return base;
    }
}

function guardarConfiguracionCupos(nuevaConfig) {
    try {
        localStorage.setItem(CLAVE_STORAGE_CUPOS, JSON.stringify(nuevaConfig));
    } catch {
        // Tolerante a entorno offline sin almacenamiento disponible
    }
}

function limpiarTextoCondicion(valor) {
    if (!valor || typeof valor !== 'string') return '';
    const limpio = valor.trim();
    if (VALORES_SIN_CONDICION.has(limpio.toLowerCase())) return '';
    return limpio;
}

/**
 * Determina si el alumno registra diagnóstico o atención de necesidades especiales.
 * Compatible con los campos de planilla local y DTO del backend.
 */
function obtenerCondicionEspecial(alumno) {
    if (!alumno) return null;
    const diagnostico = limpiarTextoCondicion(
        alumno.diagnosticoEspecial || alumno.diagnostico || alumno.diagnosis || ''
    );
    const apoyo = limpiarTextoCondicion(
        alumno.equipoApoyo || alumno.supportTeam || ''
    );
    const tieneInforme = Boolean(alumno.informSpecialCondition);

    if (!diagnostico && !apoyo && !tieneInforme) {
        return null;
    }

    const partes = [];
    if (diagnostico) partes.push(diagnostico);
    if (apoyo) partes.push(`Apoyo: ${apoyo}`);
    if (partes.length === 0 && tieneInforme) partes.push('Condición especial registrada');

    return {
        diagnostico,
        apoyo,
        descripcion: partes.join(' · '),
    };
}

function contarMatriculaGrado(listaAlumnos) {
    let varones = 0;
    let hembras = 0;
    let especiales = 0;

    listaAlumnos.forEach((alumno) => {
        if (alumno.genero === GENEROS.HEMBRA) {
            hembras += 1;
        } else {
            varones += 1;
        }
        if (obtenerCondicionEspecial(alumno)) {
            especiales += 1;
        }
    });

    return {
        varones,
        hembras,
        total: varones + hembras,
        especiales,
    };
}

function determinarEstadoCupo(ocupados, capacidad, bloqueoManual) {
    if (ocupados >= capacidad) return 'lleno';
    if (bloqueoManual) return 'bloqueado';
    const porcentaje = capacidad > 0 ? Math.round((ocupados / capacidad) * 100) : 0;
    if (porcentaje >= UMBRAL_ALERTA_PORCENTAJE) return 'alerta';
    return 'disponible';
}

const TEXTO_ESTADO = {
    disponible: 'Disponible',
    alerta: 'Por agotarse',
    lleno: 'Cupo lleno',
    bloqueado: 'Cerrado',
};

function FilaGradoCupo({
    curso,
    onEditar,
    onAlternarBloqueo,
    onVerNomina,
    deshabilitado,
}) {
    const {
        nombre,
        capacidad,
        ocupados,
        disponibles,
        porcentaje,
        varones,
        hembras,
        especiales,
        estadoCupo,
        bloqueoManual,
    } = curso;

    const vacantesEfectivas = bloqueoManual ? 0 : disponibles;

    return (
        <tr className={`cupos-fila ${estadoCupo === 'lleno' ? 'cupos-fila--lleno' : ''}`}>
            <td className="cupos-celda cupos-celda--grado">
                <span className="cupos-grado-nombre">{nombre}</span>
            </td>

            <td className="cupos-celda">
                <div className="cupos-vht-inline">
                    <span className="cupos-vht-dato cupos-vht-dato--varon" title="Varones">
                        V: {varones}
                    </span>
                    <span className="cupos-vht-sep">/</span>
                    <span className="cupos-vht-dato cupos-vht-dato--hembra" title="Hembras">
                        H: {hembras}
                    </span>
                    <span className="cupos-vht-total">({ocupados})</span>
                </div>
            </td>

            <td className="cupos-celda cupos-celda--centrada">
                {especiales > 0 ? (
                    <button
                        type="button"
                        className="cupos-tag-especial"
                        onClick={() => onVerNomina(curso)}
                        title="Ver alumnos con condición especial en este grado"
                    >
                        {especiales} {especiales === 1 ? 'alumno' : 'alumnos'}
                    </button>
                ) : (
                    <span className="cupos-sin-dato">0</span>
                )}
            </td>

            <td className="cupos-celda cupos-celda--ocupacion">
                <div className="cupos-ocupacion-wrap">
                    <div className="cupos-ocupacion-numeros">
                        <strong>{ocupados}</strong>
                        <span>de {capacidad}</span>
                        <span className="cupos-ocupacion-pct">{porcentaje}%</span>
                    </div>
                    <div
                        className="cupos-barra-track"
                        role="progressbar"
                        aria-valuenow={ocupados}
                        aria-valuemin={0}
                        aria-valuemax={capacidad}
                    >
                        <div
                            className={`cupos-barra-fill cupos-barra-fill--${estadoCupo}`}
                            style={{ width: `${Math.min(porcentaje, 100)}%` }}
                        />
                    </div>
                </div>
            </td>

            <td className="cupos-celda cupos-celda--centrada">
                <span
                    className={`cupos-num-disponibles ${
                        vacantesEfectivas === 0 ? 'cupos-num-disponibles--cero' : ''
                    }`}
                >
                    {vacantesEfectivas}
                </span>
            </td>

            <td className="cupos-celda">
                <span className={`cupos-estado cupos-estado--${estadoCupo}`}>
                    <span className="cupos-estado__punto" aria-hidden="true" />
                    <span>{TEXTO_ESTADO[estadoCupo]}</span>
                </span>
            </td>

            <td className="cupos-celda cupos-celda--acciones">
                <div className="cupos-acciones-fila">
                    <button
                        type="button"
                        className="cupos-accion-btn cupos-accion-btn--editar"
                        onClick={() => onEditar(curso)}
                        disabled={deshabilitado}
                        title="Ajustar cupo máximo del grado"
                    >
                        <IconoEditar size={14} />
                        <span>Cupo</span>
                    </button>

                    <button
                        type="button"
                        className={`cupos-accion-btn ${
                            bloqueoManual
                                ? 'cupos-accion-btn--abrir'
                                : 'cupos-accion-btn--cerrar'
                        }`}
                        onClick={() => onAlternarBloqueo(curso)}
                        disabled={deshabilitado || estadoCupo === 'lleno'}
                        title={
                            estadoCupo === 'lleno'
                                ? 'Inscripción bloqueada por cupo lleno. Aumente el cupo máximo para habilitar.'
                                : bloqueoManual
                                ? 'Reabrir inscripciones en este grado'
                                : 'Cerrar inscripciones en este grado'
                        }
                    >
                        <IconoCandado size={13} />
                        <span>
                            {estadoCupo === 'lleno'
                                ? 'Lleno'
                                : bloqueoManual
                                ? 'Abrir'
                                : 'Cerrar'}
                        </span>
                    </button>

                    <button
                        type="button"
                        className="cupos-accion-btn cupos-accion-btn--lista"
                        onClick={() => onVerNomina(curso)}
                        disabled={deshabilitado}
                        title="Ver nómina de alumnos inscritos"
                    >
                        Ver ({ocupados})
                    </button>
                </div>
            </td>
        </tr>
    );
}

function Cupos() {
    let agregarNotificacion = null;
    try {
        const notif = useNotificaciones();
        agregarNotificacion = notif?.agregarNotificacion;
    } catch {
        // Render aislado seguro
    }

    const [alumnos, setAlumnos] = useState([]);
    const [configCupos, setConfigCupos] = useState(() => cargarConfiguracionCupos());

    const [turnoActivo, setTurnoActivo] = useState(TURNOS.MANANA);
    const [filtroNivel, setFiltroNivel] = useState('TODOS');
    const [filtroEstado, setFiltroEstado] = useState('TODOS');
    const [busqueda, setBusqueda] = useState('');

    const [cursoEditando, setCursoEditando] = useState(null);
    const [capacidadInput, setCapacidadInput] = useState('');
    const [bloqueoModalInput, setBloqueoModalInput] = useState(false);
    const [errorValidacion, setErrorValidacion] = useState('');
    const [guardando, setGuardando] = useState(false);

    const [cursoNomina, setCursoNomina] = useState(null);
    const [aviso, setAviso] = useState(null);
    const procesandoRef = useRef(false);

    useEffect(() => {
        setAlumnos(getAlumnos());
    }, []);

    const mostrarAviso = (tipo, texto) => {
        setAviso({ tipo, texto });
        setTimeout(() => {
            setAviso((prev) => (prev?.texto === texto ? null : prev));
        }, 4000);
    };

    const alumnosActivos = alumnos.filter((a) => !a.estado || a.estado === 'Activo');
    const alumnosDelTurno = alumnosActivos.filter((a) => a.turno === turnoActivo);

    const cursosTurno = TODOS_LOS_GRADOS.map((grado) => {
        const clave = obtenerClaveCurso(turnoActivo, grado.id);
        const cfg = configCupos[clave] || {
            capacidad: CAPACIDAD_POR_DEFECTO,
            bloqueoManual: false,
        };

        const alumnosCurso = alumnosDelTurno.filter((a) => a.gradoNivel === grado.nombre);
        const { varones, hembras, total: ocupados, especiales } = contarMatriculaGrado(alumnosCurso);
        const capacidad = Number(cfg.capacidad) || CAPACIDAD_POR_DEFECTO;
        const disponibles = Math.max(0, capacidad - ocupados);
        const porcentaje = capacidad > 0 ? Math.round((ocupados / capacidad) * 100) : 0;
        const estadoCupo = determinarEstadoCupo(ocupados, capacidad, cfg.bloqueoManual);
        const inscripcionBloqueada = estadoCupo === 'lleno' || Boolean(cfg.bloqueoManual);

        return {
            ...grado,
            clave,
            turno: turnoActivo,
            capacidad,
            ocupados,
            disponibles,
            porcentaje,
            varones,
            hembras,
            especiales,
            alumnosCurso,
            bloqueoManual: Boolean(cfg.bloqueoManual),
            estadoCupo,
            inscripcionBloqueada,
        };
    });

    const resumen = cursosTurno.reduce(
        (acc, c) => {
            acc.capacidad += c.capacidad;
            acc.ocupados += c.ocupados;
            acc.disponibles += c.bloqueoManual ? 0 : c.disponibles;
            acc.varones += c.varones;
            acc.hembras += c.hembras;
            acc.especiales += c.especiales;
            if (c.inscripcionBloqueada) acc.cerrados += 1;
            return acc;
        },
        { capacidad: 0, ocupados: 0, disponibles: 0, varones: 0, hembras: 0, especiales: 0, cerrados: 0 }
    );

    const cursosSinCupo = cursosTurno.filter((c) => c.inscripcionBloqueada);
    const hayCambiosRespectoBase = cursosTurno.some(
        (c) => c.capacidad !== CAPACIDAD_POR_DEFECTO || c.bloqueoManual
    );

    const cursosFiltrados = cursosTurno.filter((curso) => {
        if (filtroNivel !== 'TODOS' && curso.nivel !== filtroNivel) return false;
        if (filtroEstado === 'disponible' && curso.estadoCupo !== 'disponible') return false;
        if (filtroEstado === 'alerta' && curso.estadoCupo !== 'alerta') return false;
        if (filtroEstado === 'cerrado' && !curso.inscripcionBloqueada) return false;
        if (busqueda.trim()) {
            const q = busqueda.trim().toLowerCase();
            if (!curso.nombre.toLowerCase().includes(q) && !curso.nivel.toLowerCase().includes(q)) {
                return false;
            }
        }
        return true;
    });

    const filasPreescolar = cursosFiltrados.filter((c) => c.nivel === NIVELES.PREESCOLAR);
    const filasPrimaria = cursosFiltrados.filter((c) => c.nivel === NIVELES.PRIMARIA);

    const validarCapacidad = (valorTexto, inscritos) => {
        if (valorTexto === '' || valorTexto === null || valorTexto === undefined) {
            return 'Ingrese el cupo máximo.';
        }
        const num = Number(valorTexto);
        if (!Number.isInteger(num) || Number.isNaN(num)) {
            return 'Ingrese un número entero válido.';
        }
        if (num < inscritos) {
            return `No puede ser menor a ${inscritos}, porque ya ${
                inscritos === 1 ? 'hay 1 alumno inscrito' : `hay ${inscritos} alumnos inscritos`
            } en este grado.`;
        }
        if (num < 1) {
            return 'El cupo mínimo permitido es 1.';
        }
        if (num > CAPACIDAD_MAXIMA_PERMITIDA) {
            return `El cupo máximo por grado es de ${CAPACIDAD_MAXIMA_PERMITIDA} alumnos.`;
        }
        return '';
    };

    const abrirEdicion = (curso) => {
        if (procesandoRef.current) return;
        setCursoEditando(curso);
        setCapacidadInput(String(curso.capacidad));
        setBloqueoModalInput(Boolean(curso.bloqueoManual));
        setErrorValidacion('');
    };

    const cerrarEdicion = () => {
        if (guardando) return;
        setCursoEditando(null);
        setCapacidadInput('');
        setErrorValidacion('');
    };

    const actualizarInputCapacidad = (valor) => {
        const limpio = String(valor).replace(/\D/g, '').slice(0, 2);
        setCapacidadInput(limpio);
        if (cursoEditando) {
            setErrorValidacion(validarCapacidad(limpio, cursoEditando.ocupados));
        }
    };

    const cambiarPorPaso = (delta) => {
        if (!cursoEditando) return;
        const base = Number(capacidadInput) || cursoEditando.capacidad;
        const siguiente = Math.min(CAPACIDAD_MAXIMA_PERMITIDA, Math.max(0, base + delta));
        actualizarInputCapacidad(String(siguiente));
    };

    const guardarCapacidad = (e) => {
        if (e) e.preventDefault();
        if (!cursoEditando || procesandoRef.current) return;

        const error = validarCapacidad(capacidadInput, cursoEditando.ocupados);
        if (error) {
            setErrorValidacion(error);
            return;
        }

        procesandoRef.current = true;
        setGuardando(true);

        try {
            const nuevaCapacidad = Number(capacidadInput);
            const quedaLleno = cursoEditando.ocupados >= nuevaCapacidad;

            const nuevaConfig = {
                ...configCupos,
                [cursoEditando.clave]: {
                    capacidad: nuevaCapacidad,
                    bloqueoManual: quedaLleno ? true : bloqueoModalInput,
                    actualizadoEn: new Date().toISOString(),
                },
            };

            setConfigCupos(nuevaConfig);
            guardarConfiguracionCupos(nuevaConfig);

            if (quedaLleno) {
                mostrarAviso(
                    'alerta',
                    `${cursoEditando.nombre} (${cursoEditando.turno}) quedó sin vacantes (${cursoEditando.ocupados}/${nuevaCapacidad}). Inscripción bloqueada.`
                );
                if (agregarNotificacion) {
                    agregarNotificacion({
                        tipo: 'cupo',
                        titulo: `Cupo lleno en ${cursoEditando.nombre} (${cursoEditando.turno})`,
                        mensaje: `Se alcanzó el límite de ${nuevaCapacidad} cupos.`,
                        ruta: '/cupos',
                    });
                }
            } else {
                mostrarAviso(
                    'exito',
                    `Cupo de ${cursoEditando.nombre} (${cursoEditando.turno}) actualizado a ${nuevaCapacidad}.`
                );
            }

            setCursoEditando(null);
            setCapacidadInput('');
            setErrorValidacion('');
        } finally {
            procesandoRef.current = false;
            setGuardando(false);
        }
    };

    const alternarBloqueo = (curso) => {
        if (procesandoRef.current || curso.estadoCupo === 'lleno') return;
        procesandoRef.current = true;

        try {
            const cerrar = !curso.bloqueoManual;
            const nuevaConfig = {
                ...configCupos,
                [curso.clave]: {
                    capacidad: curso.capacidad,
                    bloqueoManual: cerrar,
                    actualizadoEn: new Date().toISOString(),
                },
            };

            setConfigCupos(nuevaConfig);
            guardarConfiguracionCupos(nuevaConfig);

            if (cerrar) {
                mostrarAviso(
                    'alerta',
                    `Inscripciones cerradas para ${curso.nombre} (Turno ${curso.turno}).`
                );
                if (agregarNotificacion) {
                    agregarNotificacion({
                        tipo: 'cupo',
                        titulo: `Inscripción cerrada: ${curso.nombre} (${curso.turno})`,
                        mensaje: 'No se admiten nuevos cupos en este grado.',
                        ruta: '/cupos',
                    });
                }
            } else {
                mostrarAviso(
                    'exito',
                    `Inscripciones abiertas nuevamente en ${curso.nombre} (Turno ${curso.turno}).`
                );
            }
        } finally {
            procesandoRef.current = false;
        }
    };

    const restablecerTurno = () => {
        if (procesandoRef.current) return;
        procesandoRef.current = true;

        try {
            const nuevaConfig = { ...configCupos };
            cursosTurno.forEach((c) => {
                nuevaConfig[c.clave] = {
                    capacidad: Math.max(CAPACIDAD_POR_DEFECTO, c.ocupados),
                    bloqueoManual: false,
                    actualizadoEn: new Date().toISOString(),
                };
            });
            setConfigCupos(nuevaConfig);
            guardarConfiguracionCupos(nuevaConfig);
            mostrarAviso(
                'exito',
                `Se restablecieron los cupos del Turno ${turnoActivo} a ${CAPACIDAD_POR_DEFECTO} por grado.`
            );
        } finally {
            procesandoRef.current = false;
        }
    };

    const capNumModal = Number(capacidadInput) || 0;
    const quedaLlenoModal = cursoEditando ? cursoEditando.ocupados >= capNumModal && capNumModal > 0 : false;

    return (
        <div className="cupos-modulo">
            {/* Encabezado limpio estilo institucional (alineado con Alumnos y Retiros) */}
            <header className="cupos-header">
                <div className="cupos-header__titulos">
                    <h1>Control de Cupos</h1>
                    <p>Capacidad máxima, matrícula inscrita y disponibilidad por grado</p>
                </div>

                <div className="cupos-turno-switch" role="tablist" aria-label="Turno escolar">
                    <button
                        type="button"
                        role="tab"
                        aria-selected={turnoActivo === TURNOS.MANANA}
                        className={`cupos-turno-btn ${
                            turnoActivo === TURNOS.MANANA ? 'cupos-turno-btn--activo' : ''
                        }`}
                        onClick={() => setTurnoActivo(TURNOS.MANANA)}
                    >
                        <IconoSol size={15} />
                        <span>Mañana</span>
                    </button>
                    <button
                        type="button"
                        role="tab"
                        aria-selected={turnoActivo === TURNOS.TARDE}
                        className={`cupos-turno-btn ${
                            turnoActivo === TURNOS.TARDE ? 'cupos-turno-btn--activo' : ''
                        }`}
                        onClick={() => setTurnoActivo(TURNOS.TARDE)}
                    >
                        <IconoLuna size={15} />
                        <span>Tarde</span>
                    </button>
                </div>
            </header>

            {aviso && (
                <div className={`cupos-aviso cupos-aviso--${aviso.tipo}`} role="status">
                    <div className="cupos-aviso__contenido">
                        {aviso.tipo === 'alerta' ? <IconoAlerta size={16} /> : <IconoCheck size={16} />}
                        <span>{aviso.texto}</span>
                    </div>
                    <button
                        type="button"
                        className="cupos-aviso__cerrar"
                        onClick={() => setAviso(null)}
                        aria-label="Cerrar aviso"
                    >
                        ✕
                    </button>
                </div>
            )}

            {/* Franja única de resumen del turno */}
            <section className="cupos-resumen-strip" aria-label="Resumen del turno">
                <div className="cupos-resumen-item">
                    <span className="cupos-resumen-item__lbl">Capacidad ({turnoActivo})</span>
                    <strong className="cupos-resumen-item__val">{resumen.capacidad}</strong>
                    <span className="cupos-resumen-item__sub">{cursosTurno.length} grados</span>
                </div>

                <div className="cupos-resumen-item">
                    <span className="cupos-resumen-item__lbl">Inscritos activos</span>
                    <strong className="cupos-resumen-item__val">{resumen.ocupados}</strong>
                    <span className="cupos-resumen-item__sub">
                        <span className="cupos-txt-varon">V: {resumen.varones}</span>
                        {' · '}
                        <span className="cupos-txt-hembra">H: {resumen.hembras}</span>
                    </span>
                </div>

                <div className="cupos-resumen-item">
                    <span className="cupos-resumen-item__lbl">Cupos disponibles</span>
                    <strong className="cupos-resumen-item__val cupos-resumen-item__val--verde">
                        {resumen.disponibles}
                    </strong>
                    <span className="cupos-resumen-item__sub">Vacantes abiertas</span>
                </div>

                <div className="cupos-resumen-item">
                    <span className="cupos-resumen-item__lbl">Condición especial</span>
                    <strong className="cupos-resumen-item__val">{resumen.especiales}</strong>
                    <span className="cupos-resumen-item__sub">
                        {resumen.especiales === 1 ? 'Alumno registrado' : 'Alumnos registrados'}
                    </span>
                </div>

                <div className="cupos-resumen-item">
                    <span className="cupos-resumen-item__lbl">Llenos o cerrados</span>
                    <strong
                        className={`cupos-resumen-item__val ${
                            resumen.cerrados > 0 ? 'cupos-resumen-item__val--rojo' : ''
                        }`}
                    >
                        {resumen.cerrados}
                    </strong>
                    <span className="cupos-resumen-item__sub">Sin inscripción disponible</span>
                </div>
            </section>

            {/* Aviso puntual cuando hay grados con cupo lleno o cerrados */}
            {cursosSinCupo.length > 0 && (
                <div className="cupos-franja-bloqueados" role="region" aria-label="Grados sin cupo">
                    <IconoCandado size={15} />
                    <span>
                        <strong>Inscripción bloqueada en Turno {turnoActivo}:</strong>{' '}
                        {cursosSinCupo
                            .map(
                                (c) =>
                                    `${c.nombre} (${
                                        c.estadoCupo === 'lleno'
                                            ? `lleno ${c.ocupados}/${c.capacidad}`
                                            : 'cerrado'
                                    })`
                            )
                            .join(', ')}
                        .
                    </span>
                </div>
            )}

            {/* Planilla / Tabla principal */}
            <section className="cupos-planilla-card">
                <div className="cupos-toolbar">
                    <div className="cupos-toolbar__izq">
                        <div className="cupos-nivel-tabs">
                            <button
                                type="button"
                                className={`cupos-tab-btn ${
                                    filtroNivel === 'TODOS' ? 'cupos-tab-btn--activo' : ''
                                }`}
                                onClick={() => setFiltroNivel('TODOS')}
                            >
                                Todos
                            </button>
                            <button
                                type="button"
                                className={`cupos-tab-btn ${
                                    filtroNivel === NIVELES.PREESCOLAR ? 'cupos-tab-btn--activo' : ''
                                }`}
                                onClick={() => setFiltroNivel(NIVELES.PREESCOLAR)}
                            >
                                Preescolar
                            </button>
                            <button
                                type="button"
                                className={`cupos-tab-btn ${
                                    filtroNivel === NIVELES.PRIMARIA ? 'cupos-tab-btn--activo' : ''
                                }`}
                                onClick={() => setFiltroNivel(NIVELES.PRIMARIA)}
                            >
                                Primaria
                            </button>
                        </div>

                        <select
                            className="cupos-select-estado"
                            value={filtroEstado}
                            onChange={(e) => setFiltroEstado(e.target.value)}
                            aria-label="Filtrar por estado de cupo"
                        >
                            <option value="TODOS">Todos los estados</option>
                            <option value="disponible">Disponibles</option>
                            <option value="alerta">Por agotarse</option>
                            <option value="cerrado">Llenos o cerrados</option>
                        </select>
                    </div>

                    <div className="cupos-toolbar__der">
                        <div className="cupos-buscador">
                            <IconoBuscar size={15} className="cupos-buscador__icono" />
                            <input
                                type="text"
                                className="cupos-buscador__input"
                                placeholder="Buscar grado..."
                                value={busqueda}
                                onChange={(e) => setBusqueda(e.target.value)}
                            />
                        </div>

                        {hayCambiosRespectoBase && (
                            <button
                                type="button"
                                className="cupos-btn-reset"
                                onClick={restablecerTurno}
                                title="Volver a 30 cupos por grado y reabrir cerrados"
                            >
                                <IconoRestaurar size={14} />
                                <span>Restablecer</span>
                            </button>
                        )}
                    </div>
                </div>

                {cursosFiltrados.length === 0 ? (
                    <div className="cupos-tabla-vacia">
                        <p>No se encontraron grados con los filtros seleccionados.</p>
                        <button
                            type="button"
                            className="cupos-accion-btn cupos-accion-btn--editar"
                            onClick={() => {
                                setFiltroNivel('TODOS');
                                setFiltroEstado('TODOS');
                                setBusqueda('');
                            }}
                        >
                            Limpiar filtros
                        </button>
                    </div>
                ) : (
                    <div className="cupos-tabla-scroll">
                        <table className="cupos-tabla">
                            <thead>
                                <tr>
                                    <th>Grado</th>
                                    <th>Matrícula</th>
                                    <th className="cupos-th-centrado">Cond. Especial</th>
                                    <th>Ocupación</th>
                                    <th className="cupos-th-centrado">Disp.</th>
                                    <th>Estado</th>
                                    <th className="cupos-th-acciones">Acciones</th>
                                </tr>
                            </thead>

                            <tbody>
                                {filasPreescolar.length > 0 && (
                                    <>
                                        <tr className="cupos-fila-seccion">
                                            <td colSpan={7}>Educación Inicial — Preescolar</td>
                                        </tr>
                                        {filasPreescolar.map((curso) => (
                                            <FilaGradoCupo
                                                key={curso.clave}
                                                curso={curso}
                                                onEditar={abrirEdicion}
                                                onAlternarBloqueo={alternarBloqueo}
                                                onVerNomina={setCursoNomina}
                                                deshabilitado={guardando}
                                            />
                                        ))}
                                    </>
                                )}

                                {filasPrimaria.length > 0 && (
                                    <>
                                        <tr className="cupos-fila-seccion">
                                            <td colSpan={7}>Educación Primaria</td>
                                        </tr>
                                        {filasPrimaria.map((curso) => (
                                            <FilaGradoCupo
                                                key={curso.clave}
                                                curso={curso}
                                                onEditar={abrirEdicion}
                                                onAlternarBloqueo={alternarBloqueo}
                                                onVerNomina={setCursoNomina}
                                                deshabilitado={guardando}
                                            />
                                        ))}
                                    </>
                                )}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>

            {/* Modal simple de edición de cupo */}
            {cursoEditando && (
                <div
                    className="cupos-modal-overlay"
                    onClick={cerrarEdicion}
                    role="dialog"
                    aria-modal="true"
                    aria-labelledby="titulo-modal-cupo"
                >
                    <div className="cupos-modal" onClick={(e) => e.stopPropagation()}>
                        <div className="cupos-modal__header">
                            <div>
                                <h2 id="titulo-modal-cupo" className="cupos-modal__titulo">
                                    Ajustar cupo — {cursoEditando.nombre}
                                </h2>
                                <p className="cupos-modal__sub">
                                    {cursoEditando.nivel} · Turno {cursoEditando.turno}
                                </p>
                            </div>
                            <button
                                type="button"
                                className="cupos-modal__cerrar"
                                onClick={cerrarEdicion}
                                aria-label="Cerrar"
                            >
                                ✕
                            </button>
                        </div>

                        <form onSubmit={guardarCapacidad} className="cupos-modal__cuerpo">
                            <div className="cupos-modal__resumen-actual">
                                <span>
                                    Inscritos actuales: <strong>{cursoEditando.ocupados}</strong> (V:{' '}
                                    {cursoEditando.varones} · H: {cursoEditando.hembras})
                                </span>
                                <span>
                                    Condición especial: <strong>{cursoEditando.especiales}</strong>
                                </span>
                            </div>

                            <div className="cupos-campo">
                                <label htmlFor="input-cupo-grado" className="cupos-campo__label">
                                    Cupo máximo del grado
                                </label>
                                <div className="cupos-input-fila">
                                    <button
                                        type="button"
                                        className="cupos-paso-btn"
                                        onClick={() => cambiarPorPaso(-1)}
                                        disabled={guardando}
                                        aria-label="Disminuir en 1"
                                    >
                                        −
                                    </button>
                                    <input
                                        id="input-cupo-grado"
                                        type="text"
                                        inputMode="numeric"
                                        className={`cupos-campo__input ${
                                            errorValidacion ? 'cupos-campo__input--error' : ''
                                        }`}
                                        value={capacidadInput}
                                        onChange={(e) => actualizarInputCapacidad(e.target.value)}
                                        disabled={guardando}
                                        autoFocus
                                    />
                                    <button
                                        type="button"
                                        className="cupos-paso-btn"
                                        onClick={() => cambiarPorPaso(1)}
                                        disabled={guardando}
                                        aria-label="Aumentar en 1"
                                    >
                                        +
                                    </button>
                                </div>

                                {errorValidacion ? (
                                    <p className="cupos-campo__error" role="alert">
                                        {errorValidacion}
                                    </p>
                                ) : (
                                    <p className="cupos-campo__ayuda">
                                        Mínimo permitido: {Math.max(1, cursoEditando.ocupados)} · Vacantes resultantes:{' '}
                                        <strong>
                                            {bloqueoModalInput || quedaLlenoModal
                                                ? 0
                                                : Math.max(0, capNumModal - cursoEditando.ocupados)}
                                        </strong>
                                    </p>
                                )}
                            </div>

                            <label className="cupos-check-bloqueo">
                                <input
                                    type="checkbox"
                                    checked={quedaLlenoModal ? true : bloqueoModalInput}
                                    disabled={guardando || quedaLlenoModal}
                                    onChange={(e) => setBloqueoModalInput(e.target.checked)}
                                />
                                <div>
                                    <span>Cerrar inscripciones en este grado</span>
                                    <small>
                                        {quedaLlenoModal
                                            ? 'El grado alcanza el límite de su capacidad y queda bloqueado automáticamente.'
                                            : 'Impide nuevos registros aunque existan cupos libres.'}
                                    </small>
                                </div>
                            </label>

                            <div className="cupos-modal__footer">
                                <button
                                    type="button"
                                    className="cupos-btn-sec"
                                    onClick={cerrarEdicion}
                                    disabled={guardando}
                                >
                                    Cancelar
                                </button>
                                <button
                                    type="submit"
                                    className="cupos-btn-pri"
                                    disabled={guardando || Boolean(errorValidacion)}
                                >
                                    <IconoGuardar size={15} />
                                    <span>{guardando ? 'Guardando...' : 'Guardar'}</span>
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            {/* Modal de nómina de alumnos del grado */}
            {cursoNomina && (
                <div
                    className="cupos-modal-overlay"
                    onClick={() => setCursoNomina(null)}
                    role="dialog"
                    aria-modal="true"
                    aria-labelledby="titulo-modal-nomina"
                >
                    <div
                        className="cupos-modal cupos-modal--ancho"
                        onClick={(e) => e.stopPropagation()}
                    >
                        <div className="cupos-modal__header">
                            <div>
                                <h2 id="titulo-modal-nomina" className="cupos-modal__titulo">
                                    Alumnos inscritos — {cursoNomina.nombre}
                                </h2>
                                <p className="cupos-modal__sub">
                                    Turno {cursoNomina.turno} · {cursoNomina.ocupados} de{' '}
                                    {cursoNomina.capacidad} cupos · Condición especial:{' '}
                                    {cursoNomina.especiales}
                                </p>
                            </div>
                            <button
                                type="button"
                                className="cupos-modal__cerrar"
                                onClick={() => setCursoNomina(null)}
                                aria-label="Cerrar"
                            >
                                ✕
                            </button>
                        </div>

                        <div className="cupos-modal__cuerpo">
                            {cursoNomina.alumnosCurso.length === 0 ? (
                                <div className="cupos-nomina-vacia">
                                    No hay alumnos inscritos en este grado y turno.
                                </div>
                            ) : (
                                <div className="cupos-nomina-tabla-wrap">
                                    <table className="cupos-nomina-tabla">
                                        <thead>
                                            <tr>
                                                <th>Estudiante</th>
                                                <th>Cédula Escolar</th>
                                                <th>Secc.</th>
                                                <th>Género</th>
                                                <th>Condición Especial</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {cursoNomina.alumnosCurso.map((alumno) => {
                                                const condicion = obtenerCondicionEspecial(alumno);
                                                return (
                                                    <tr key={alumno.id}>
                                                        <td className="cupos-nomina-nombre">
                                                            {alumno.apellidos}, {alumno.nombres}
                                                        </td>
                                                        <td>{alumno.cedulaEscolar || '—'}</td>
                                                        <td>{alumno.seccionLiteral || 'A'}</td>
                                                        <td>
                                                            <span
                                                                className={
                                                                    alumno.genero === GENEROS.HEMBRA
                                                                        ? 'cupos-txt-hembra'
                                                                        : 'cupos-txt-varon'
                                                                }
                                                            >
                                                                {alumno.genero}
                                                            </span>
                                                        </td>
                                                        <td>
                                                            {condicion ? (
                                                                <span className="cupos-condicion-detalle">
                                                                    {condicion.descripcion}
                                                                </span>
                                                            ) : (
                                                                <span className="cupos-sin-dato">
                                                                    Ninguna
                                                                </span>
                                                            )}
                                                        </td>
                                                    </tr>
                                                );
                                            })}
                                        </tbody>
                                    </table>
                                </div>
                            )}

                            <div className="cupos-modal__footer">
                                <button
                                    type="button"
                                    className="cupos-btn-sec"
                                    onClick={() => setCursoNomina(null)}
                                >
                                    Cerrar
                                </button>
                            </div>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}

export default Cupos;
