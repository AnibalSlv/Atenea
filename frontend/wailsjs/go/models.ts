export namespace database {
	
	export class HousingData {
	    situation: string;
	    rooms: number;
	    wallsMaterial: string;
	    roofMaterial: string;
	
	    static createFrom(source: any = {}) {
	        return new HousingData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.situation = source["situation"];
	        this.rooms = source["rooms"];
	        this.wallsMaterial = source["wallsMaterial"];
	        this.roofMaterial = source["roofMaterial"];
	    }
	}
	export class MedicalData {
	    fever: string;
	    allergy: string;
	    diagnosis: string;
	    doctor: string;
	    doctorTelf: string;
	    supportTeam: string;
	
	    static createFrom(source: any = {}) {
	        return new MedicalData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fever = source["fever"];
	        this.allergy = source["allergy"];
	        this.diagnosis = source["diagnosis"];
	        this.doctor = source["doctor"];
	        this.doctorTelf = source["doctorTelf"];
	        this.supportTeam = source["supportTeam"];
	    }
	}
	export class ParentData {
	    name: string;
	    Id: number;
	    levelInstruction: string;
	    occupation: string;
	    workplace: string;
	    addressWork: string;
	    telf: string;
	    email: string;
	
	    static createFrom(source: any = {}) {
	        return new ParentData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.Id = source["Id"];
	        this.levelInstruction = source["levelInstruction"];
	        this.occupation = source["occupation"];
	        this.workplace = source["workplace"];
	        this.addressWork = source["addressWork"];
	        this.telf = source["telf"];
	        this.email = source["email"];
	    }
	}
	export class ServicesData {
	    water: boolean;
	    light: boolean;
	    drain: boolean;
	    telf: boolean;
	    wifi: boolean;
	    cleaning: boolean;
	    waterDrink: string;
	    gas: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ServicesData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.water = source["water"];
	        this.light = source["light"];
	        this.drain = source["drain"];
	        this.telf = source["telf"];
	        this.wifi = source["wifi"];
	        this.cleaning = source["cleaning"];
	        this.waterDrink = source["waterDrink"];
	        this.gas = source["gas"];
	    }
	}
	export class Student {
	    id: number;
	    date: string;
	    idSchool: number;
	    name: string;
	    lastName: string;
	    birthplace: string;
	    dateBirth: string;
	    age: number;
	    nationality: string;
	    address: string;
	    grade: string;
	    section: string;
	    note: string;
	    right: boolean;
	    left: boolean;
	    institutionOld: string;
	    medical: MedicalData;
	    mother: ParentData;
	    father: ParentData;
	    representative: ParentData;
	    streetLeader: string;
	    addressHome: string;
	    addressVote: string;
	    coupleSituation: string;
	    housing: HousingData;
	    inhabitantNumber: number;
	    inhabitantFamily: number;
	    brothersNumber: number;
	    services: ServicesData;
	    bathrooms: boolean;
	    toilet: boolean;
	    shower: boolean;
	    sink: boolean;
	    communityActv: boolean;
	    schoolAct: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Student(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.date = source["date"];
	        this.idSchool = source["idSchool"];
	        this.name = source["name"];
	        this.lastName = source["lastName"];
	        this.birthplace = source["birthplace"];
	        this.dateBirth = source["dateBirth"];
	        this.age = source["age"];
	        this.nationality = source["nationality"];
	        this.address = source["address"];
	        this.grade = source["grade"];
	        this.section = source["section"];
	        this.note = source["note"];
	        this.right = source["right"];
	        this.left = source["left"];
	        this.institutionOld = source["institutionOld"];
	        this.medical = this.convertValues(source["medical"], MedicalData);
	        this.mother = this.convertValues(source["mother"], ParentData);
	        this.father = this.convertValues(source["father"], ParentData);
	        this.representative = this.convertValues(source["representative"], ParentData);
	        this.streetLeader = source["streetLeader"];
	        this.addressHome = source["addressHome"];
	        this.addressVote = source["addressVote"];
	        this.coupleSituation = source["coupleSituation"];
	        this.housing = this.convertValues(source["housing"], HousingData);
	        this.inhabitantNumber = source["inhabitantNumber"];
	        this.inhabitantFamily = source["inhabitantFamily"];
	        this.brothersNumber = source["brothersNumber"];
	        this.services = this.convertValues(source["services"], ServicesData);
	        this.bathrooms = source["bathrooms"];
	        this.toilet = source["toilet"];
	        this.shower = source["shower"];
	        this.sink = source["sink"];
	        this.communityActv = source["communityActv"];
	        this.schoolAct = source["schoolAct"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace dto {
	
	export class Parent {
	    name: string;
	    Id: number;
	    levelInstruction: string;
	    occupation: string;
	    workplace: string;
	    addressWork: string;
	    telf: string;
	    email: string;
	    streetLeader: string;
	    addressHome: string;
	    addressVote: string;
	
	    static createFrom(source: any = {}) {
	        return new Parent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.Id = source["Id"];
	        this.levelInstruction = source["levelInstruction"];
	        this.occupation = source["occupation"];
	        this.workplace = source["workplace"];
	        this.addressWork = source["addressWork"];
	        this.telf = source["telf"];
	        this.email = source["email"];
	        this.streetLeader = source["streetLeader"];
	        this.addressHome = source["addressHome"];
	        this.addressVote = source["addressVote"];
	    }
	}
	export class Student {
	    id: number;
	    date: string;
	    idSchool: number;
	    name: string;
	    lastName: string;
	    birthplace: string;
	    dateBirth: string;
	    age: number;
	    nationality: string;
	    address: string;
	    grade: string;
	    section: string;
	    note: string;
	    right: boolean;
	    left: boolean;
	    institutionOld: string;
	    assistance: number;
	    absence: number;
	    fever: string;
	    allergy: string;
	    diagnosis: string;
	    doctor: string;
	    doctorTelf: string;
	    supportTeam: string;
	    mother: Parent;
	    father: Parent;
	    representative: Parent;
	    streetLeader: string;
	    addressHome: string;
	    addressVote: string;
	    coupleSituation: string;
	    situation: string;
	    rooms: number;
	    wallsMaterial: string;
	    roofMaterial: string;
	    inhabitantNumber: number;
	    inhabitantFamily: number;
	    brothersNumber: number;
	    water: boolean;
	    light: boolean;
	    drain: boolean;
	    telf: boolean;
	    wifi: boolean;
	    cleaning: boolean;
	    waterDrink: string;
	    gas: boolean;
	    bathrooms: boolean;
	    toilet: boolean;
	    shower: boolean;
	    sink: boolean;
	    communityActv: boolean;
	    schoolAct: boolean;
	    photoBreastID: boolean;
	    photoDadID: boolean;
	    photoChildren: boolean;
	    photoMom: boolean;
	    birthCertificate: boolean;
	    proofHealthyChild: boolean;
	    informSpecialCondition: boolean;
	    uniform: boolean;
	    proofVaccine: boolean;
	    schoolSuplies: boolean;
	    state: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Student(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.date = source["date"];
	        this.idSchool = source["idSchool"];
	        this.name = source["name"];
	        this.lastName = source["lastName"];
	        this.birthplace = source["birthplace"];
	        this.dateBirth = source["dateBirth"];
	        this.age = source["age"];
	        this.nationality = source["nationality"];
	        this.address = source["address"];
	        this.grade = source["grade"];
	        this.section = source["section"];
	        this.note = source["note"];
	        this.right = source["right"];
	        this.left = source["left"];
	        this.institutionOld = source["institutionOld"];
	        this.assistance = source["assistance"];
	        this.absence = source["absence"];
	        this.fever = source["fever"];
	        this.allergy = source["allergy"];
	        this.diagnosis = source["diagnosis"];
	        this.doctor = source["doctor"];
	        this.doctorTelf = source["doctorTelf"];
	        this.supportTeam = source["supportTeam"];
	        this.mother = this.convertValues(source["mother"], Parent);
	        this.father = this.convertValues(source["father"], Parent);
	        this.representative = this.convertValues(source["representative"], Parent);
	        this.streetLeader = source["streetLeader"];
	        this.addressHome = source["addressHome"];
	        this.addressVote = source["addressVote"];
	        this.coupleSituation = source["coupleSituation"];
	        this.situation = source["situation"];
	        this.rooms = source["rooms"];
	        this.wallsMaterial = source["wallsMaterial"];
	        this.roofMaterial = source["roofMaterial"];
	        this.inhabitantNumber = source["inhabitantNumber"];
	        this.inhabitantFamily = source["inhabitantFamily"];
	        this.brothersNumber = source["brothersNumber"];
	        this.water = source["water"];
	        this.light = source["light"];
	        this.drain = source["drain"];
	        this.telf = source["telf"];
	        this.wifi = source["wifi"];
	        this.cleaning = source["cleaning"];
	        this.waterDrink = source["waterDrink"];
	        this.gas = source["gas"];
	        this.bathrooms = source["bathrooms"];
	        this.toilet = source["toilet"];
	        this.shower = source["shower"];
	        this.sink = source["sink"];
	        this.communityActv = source["communityActv"];
	        this.schoolAct = source["schoolAct"];
	        this.photoBreastID = source["photoBreastID"];
	        this.photoDadID = source["photoDadID"];
	        this.photoChildren = source["photoChildren"];
	        this.photoMom = source["photoMom"];
	        this.birthCertificate = source["birthCertificate"];
	        this.proofHealthyChild = source["proofHealthyChild"];
	        this.informSpecialCondition = source["informSpecialCondition"];
	        this.uniform = source["uniform"];
	        this.proofVaccine = source["proofVaccine"];
	        this.schoolSuplies = source["schoolSuplies"];
	        this.state = source["state"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

