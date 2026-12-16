import { GetAllStudents } from '../../wailsjs/go/services/StudentListService';
import { AddStudent } from '../../wailsjs/go/services/StudentInscriptionService';
import { UpdateStudent } from '../../wailsjs/go/services/StudentUpdateService';
import { GetAllGrades, GetclassroomsByGrade } from '../../wailsjs/go/services/GradeService';
import { dto } from '../../wailsjs/go/models';
import { TURNOS } from '../constants/estructuraEscolar';

// Mapeo entre los nombres de grado del frontend y los almacenados en SQLite (db_init.go)
const GRADO_FRONT_A_BACK = {
    '1ra Sala': '1ra Sala',
    '2da Sala': '2da Sala',
    '3ra Sala': '3ra Sala',
    '1er Grado': '1er grado',
    '2do Grado': '2do grado',
    '3er Grado': '3er grado',
    '4to Grado': '4to grado',
    '5to Grado': '5to grado',
    '6to Grado': '6to grado',
};

const GRADO_BACK_A_FRONT = {
    '1ra sala': '1ra Sala',
    'i sala': '1ra Sala',
    '2da sala': '2da Sala',
    'ii sala': '2da Sala',
    '3ra sala': '3ra Sala',
    'iii sala': '3ra Sala',
    '1er grado': '1er Grado',
    '2do grado': '2do Grado',
    '3er grado': '3er Grado',
    '4to grado': '4to Grado',
    '5to grado': '5to Grado',
    '6to grado': '6to Grado',
};

export const gradoFrontToBack = (gradoFront) =>
    GRADO_FRONT_A_BACK[gradoFront] || gradoFront || '';

export const gradoBackToFront = (gradoBack) => {
    if (!gradoBack) return '';
    const clave = String(gradoBack).trim().toLowerCase();
    return GRADO_BACK_A_FRONT[clave] || gradoBack;
};

const soloDigitos = (valor) => String(valor ?? '').replace(/\D/g, '');
const aEntero = (valor, defecto = 0) => {
    const limpio = soloDigitos(valor);
    if (!limpio) return defecto;
    const n = Number.parseInt(limpio, 10);
    return Number.isNaN(n) ? defecto : n;
};

/**
 * Busca el objeto Classroom en el backend para obtener su ID y cupos reales.
 */
async function resolverAulaBackend(gradoFront, seccion = 'A') {
    const gradeBack = gradoFrontToBack(gradoFront);
    const seccionNorm = (seccion || 'A').trim().toUpperCase();

    try {
        const aulasGrado = await GetclassroomsByGrade(gradeBack);
        if (Array.isArray(aulasGrado) && aulasGrado.length > 0) {
            const exacta = aulasGrado.find(
                (a) => String(a.Section || '').toUpperCase() === seccionNorm
            );
            if (exacta) return new dto.Classroom(exacta);
            return new dto.Classroom(aulasGrado[0]);
        }
    } catch (err) {
        console.warn('No se pudo consultar GetclassroomsByGrade, intentando GetAllGrades:', err);
    }

    try {
        const todas = await GetAllGrades();
        if (Array.isArray(todas) && todas.length > 0) {
            const exacta = todas.find(
                (a) =>
                    String(a.Grade || '').toLowerCase() === gradeBack.toLowerCase() &&
                    String(a.Section || '').toUpperCase() === seccionNorm
            );
            if (exacta) return new dto.Classroom(exacta);
        }
    } catch (err) {
        console.warn('No se pudo consultar GetAllGrades:', err);
    }

    return new dto.Classroom({
        ID: 0,
        Grade: gradeBack,
        Section: seccionNorm,
        Quotas: 30,
    });
}

/**
 * Convierte un objeto del formulario / planilla del frontend en dto.Student para Go.
 */
export function mapFrontendToDto(form, classroomDto = null) {
    const gradoBack = gradoFrontToBack(form.gradoNivel);
    const seccion = (form.seccionLiteral || form.literal || 'A').trim().toUpperCase();

    const aula = classroomDto
        ? new dto.Classroom(classroomDto)
        : new dto.Classroom({
              ID: Number(form.clashroomId) || 0,
              Grade: gradoBack,
              Section: seccion,
              Quotas: 30,
          });

    const mother = new dto.Parent({
        name: form.nombreMadre || '',
        Id: aEntero(form.ciMadre, 0),
        levelInstruction: form.instruccionMadre || '',
        occupation: form.ocupacionMadre || '',
        workplace: form.lugarTrabajoMadre || '',
        addressWork: form.direccionTrabajoMadre || '',
        telf: form.telefonoMadre || '',
        email: form.correoMadre || '',
        streetLeader: form.liderCalle || '',
        addressHome: form.direccionResidencia || '',
        addressVote: form.centroVotacion || '',
    });

    const father = new dto.Parent({
        name: form.nombrePadre || '',
        Id: aEntero(form.ciPadre, 0),
        levelInstruction: form.instruccionPadre || '',
        occupation: form.ocupacionPadre || '',
        workplace: form.lugarTrabajoPadre || '',
        addressWork: form.direccionTrabajoPadre || '',
        telf: form.telefonoPadre || '',
        email: form.correoPadre || '',
        streetLeader: form.liderCalle || '',
        addressHome: form.direccionResidencia || '',
        addressVote: form.centroVotacion || '',
    });

    const representative = new dto.Parent({
        name: form.nombreRepresentante || '',
        Id: aEntero(form.ciRepresentante, 0),
        levelInstruction: '',
        occupation: form.ocupacionRepresentante || '',
        workplace: '',
        addressWork: '',
        telf: form.telefonoRepresentante || '',
        email: form.correoRepresentante || '',
        streetLeader: form.liderCalle || '',
        addressHome: form.direccionRepresentante || form.direccionResidencia || '',
        addressVote: form.centroVotacion || '',
    });

    const idSchool = aEntero(form.cedulaEscolar || form.id, 0);

    return new dto.Student({
        id: idSchool,
        date: form.fechaIngreso || new Date().toISOString().split('T')[0],
        name: form.nombres || '',
        lastName: form.apellidos || '',
        gender: form.genero || '',
        birthplace: form.lugarNacimiento || '',
        dateBirth: form.fechaNacimiento || '',
        age: aEntero(form.edad, 0),
        nationality: form.nacionalidad || 'Venezolana',
        address: form.direccionEstudiante || form.direccionResidencia || '',
        clashroom: aula,
        note: form.literal || seccion,
        right: form.lateralidad === 'Derecho',
        left: form.lateralidad === 'Izquierdo',
        institutionOld: form.institucionOrigen || '',
        assistance: Number(form.assistance) || 0,
        absence: Number(form.absence) || 0,
        fever: form.medicamentoFiebre || form.fiebreMedicamento || '',
        allergy: form.alergias || '',
        diagnosis: form.diagnosticoEspecial || form.diagnostico || '',
        doctor: form.medicoTratante || '',
        doctorTelf: form.telefonoMedico || '',
        supportTeam: form.equipoApoyo || '',
        mother,
        father,
        representative,
        streetLeader: form.liderCalle || '',
        addressHome: form.direccionResidencia || '',
        addressVote: form.centroVotacion || '',
        coupleSituation: form.situacionPareja || '',
        situation: form.tipoVivienda || '',
        rooms: aEntero(form.cuartosVivienda, 0),
        wallsMaterial: form.materialParedes || '',
        roofMaterial: form.materialTecho || '',
        inhabitantNumber: aEntero(form.cantidadPersonasVivienda, 1),
        inhabitantFamily: aEntero(form.familiasEnVivienda, 1),
        brothersNumber: aEntero(form.numeroHermanos, 0),
        water: Boolean(form.servicioAgua),
        light: Boolean(form.servicioElectricidad),
        drain: Boolean(form.servicioDesague),
        telf: Boolean(form.servicioTelefonia),
        wifi: Boolean(form.servicioInternet),
        cleaning: Boolean(form.servicioAseoFrecuente),
        waterDrink: form.aguaPotableContinua || '',
        gas: Boolean(form.recibeGasFrecuente),
        bathrooms: Boolean(form.banosBuenEstado),
        toilet: Boolean(form.tienePoceta),
        shower: Boolean(form.tieneDucha),
        sink: Boolean(form.tieneLavamanos),
        communityActv: Boolean(form.participaComunidad),
        schoolAct: Boolean(form.colaboraEscuela),
        photoBreastID: Boolean(form.photoBreastID),
        photoDadID: Boolean(form.photoDadID),
        photoChildren: Boolean(form.photoChildren),
        photoMom: Boolean(form.photoMom),
        birthCertificate: Boolean(form.birthCertificate),
        proofHealthyChild: Boolean(form.proofHealthyChild),
        informSpecialCondition: Boolean(form.informSpecialCondition),
        uniform: Boolean(form.uniform),
        proofVaccine: Boolean(form.proofVaccine),
        schoolSuplies: Boolean(form.schoolSuplies),
        state: form.estado !== 'Retirado',
    });
}

/**
 * Convierte un dto.Student recibido de Go al formato usado por Alumnos, Inscribir y Dashboard.
 */
export function mapDtoToFrontend(s) {
    if (!s) return null;

    const lateralidad = s.right ? 'Derecho' : s.left ? 'Izquierdo' : '';
    const gradoFront = gradoBackToFront(s.clashroom?.Grade) || '1er Grado';
    const seccion = s.clashroom?.Section || s.note || 'A';

    return {
        id: s.id,
        clashroomId: s.clashroom?.ID || 0,
        cedulaEscolar: s.id ? String(s.id) : '',
        fechaIngreso: s.date || '',
        nombres: s.name || '',
        apellidos: s.lastName || '',
        lugarNacimiento: s.birthplace || '',
        fechaNacimiento: s.dateBirth || '',
        edad: s.age != null ? String(s.age) : '',
        nacionalidad: s.nationality || '',
        direccionEstudiante: s.address || '',
        gradoNivel: gradoFront,
        seccionLiteral: seccion,
        literal: s.note || seccion,
        turno: s.turno || TURNOS.MANANA,
        genero: s.gender || s.genero || '',
        lateralidad,
        institucionOrigen: s.institutionOld || '',
        medicamentoFiebre: s.fever || '',
        alergias: s.allergy || '',
        diagnosticoEspecial: s.diagnosis || '',
        medicoTratante: s.doctor || '',
        telefonoMedico: s.doctorTelf || '',
        equipoApoyo: s.supportTeam || '',

        // Madre
        nombreMadre: s.mother?.name || '',
        ciMadre: s.mother?.Id ? String(s.mother.Id) : '',
        instruccionMadre: s.mother?.levelInstruction || '',
        ocupacionMadre: s.mother?.occupation || '',
        lugarTrabajoMadre: s.mother?.workplace || '',
        direccionTrabajoMadre: s.mother?.addressWork || '',
        telefonoMadre: s.mother?.telf || '',
        correoMadre: s.mother?.email || '',

        // Padre
        nombrePadre: s.father?.name || '',
        ciPadre: s.father?.Id ? String(s.father.Id) : '',
        instruccionPadre: s.father?.levelInstruction || '',
        ocupacionPadre: s.father?.occupation || '',
        lugarTrabajoPadre: s.father?.workplace || '',
        direccionTrabajoPadre: s.father?.addressWork || '',
        telefonoPadre: s.father?.telf || '',
        correoPadre: s.father?.email || '',

        // Comunidad
        liderCalle: s.streetLeader || s.representative?.streetLeader || s.mother?.streetLeader || '',
        nombreComuna: '',
        direccionResidencia: s.addressHome || s.mother?.addressHome || s.representative?.addressHome || '',
        centroVotacion: s.addressVote || s.mother?.addressVote || s.representative?.addressVote || '',

        // Representante
        nombreRepresentante: s.representative?.name || '',
        ciRepresentante: s.representative?.Id ? String(s.representative.Id) : '',
        ocupacionRepresentante: s.representative?.occupation || '',
        telefonoRepresentante: s.representative?.telf || '',
        correoRepresentante: s.representative?.email || '',
        direccionRepresentante: s.representative?.addressHome || '',

        // Pareja, vivienda, habitantes
        situacionPareja: s.coupleSituation || '',
        tipoVivienda: s.situation || '',
        cuartosVivienda: s.rooms != null && s.rooms > 0 ? String(s.rooms) : '',
        materialParedes: s.wallsMaterial || '',
        materialTecho: s.roofMaterial || '',
        cantidadPersonasVivienda: s.inhabitantNumber != null && s.inhabitantNumber > 0 ? String(s.inhabitantNumber) : '',
        familiasEnVivienda: s.inhabitantFamily != null && s.inhabitantFamily > 0 ? String(s.inhabitantFamily) : '',
        numeroHermanos: s.brothersNumber != null ? String(s.brothersNumber) : '0',

        // Servicios y condiciones
        servicioAgua: Boolean(s.water),
        servicioDesague: Boolean(s.drain),
        servicioElectricidad: Boolean(s.light),
        servicioTelefonia: Boolean(s.telf),
        servicioInternet: Boolean(s.wifi),
        servicioAseoFrecuente: Boolean(s.cleaning),
        aguaPotableContinua: s.waterDrink || '',
        recibeGasFrecuente: Boolean(s.gas),
        banosBuenEstado: Boolean(s.bathrooms),
        tienePoceta: Boolean(s.toilet),
        tieneDucha: Boolean(s.shower),
        tieneLavamanos: Boolean(s.sink),
        participaComunidad: Boolean(s.communityActv),
        colaboraEscuela: Boolean(s.schoolAct),

        // Documentos y estado
        photoBreastID: Boolean(s.photoBreastID),
        photoDadID: Boolean(s.photoDadID),
        photoChildren: Boolean(s.photoChildren),
        photoMom: Boolean(s.photoMom),
        birthCertificate: Boolean(s.birthCertificate),
        proofHealthyChild: Boolean(s.proofHealthyChild),
        informSpecialCondition: Boolean(s.informSpecialCondition),
        uniform: Boolean(s.uniform),
        proofVaccine: Boolean(s.proofVaccine),
        schoolSuplies: Boolean(s.schoolSuplies),
        assistance: Number(s.assistance) || 0,
        absence: Number(s.absence) || 0,
        estado: s.state === false ? 'Retirado' : 'Activo',
    };
}

/**
 * Obtiene todos los alumnos registrados desde el backend SQLite.
 */
export async function obtenerAlumnosBackend() {
    const lista = await GetAllStudents();
    if (!Array.isArray(lista)) return [];
    return lista.map(mapDtoToFrontend).filter(Boolean);
}

/**
 * Obtiene la lista de aulas y cupos disponibles desde el backend.
 */
export async function obtenerAulasBackend() {
    const lista = await GetAllGrades();
    return Array.isArray(lista) ? lista : [];
}

/**
 * Inscribe un nuevo estudiante usando StudentInscriptionService.AddStudent.
 */
export async function inscribirAlumnoBackend(datosFormulario) {
    const aula = await resolverAulaBackend(
        datosFormulario.gradoNivel,
        datosFormulario.seccionLiteral || datosFormulario.literal || 'A'
    );
    const estudianteDto = mapFrontendToDto(datosFormulario, aula);
    return await AddStudent(estudianteDto);
}

/**
 * Actualiza los datos completos de un estudiante usando StudentUpdateService.UpdateStudent.
 */
export async function actualizarAlumnoBackend(datosFormulario) {
    const aula = await resolverAulaBackend(
        datosFormulario.gradoNivel,
        datosFormulario.seccionLiteral || datosFormulario.literal || 'A'
    );
    const estudianteDto = mapFrontendToDto(datosFormulario, aula);
    return await UpdateStudent(estudianteDto);
}

/**
 * Re-inscribe a un alumno regular actualizando su grado y sección en el backend.
 */
export async function reinscribirAlumnoBackend(alumnoActual, nuevoGrado, nuevaSeccion) {
    const datosActualizados = {
        ...alumnoActual,
        gradoNivel: nuevoGrado,
        seccionLiteral: nuevaSeccion || 'A',
        estado: 'Activo',
    };
    return await actualizarAlumnoBackend(datosActualizados);
}
