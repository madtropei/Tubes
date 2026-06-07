CREATE TABLE patient(
	patientid CHAR(5) PRIMARY KEY,
	patientname VARCHAR(100)
);
CREATE TABLE physician(
	physicianid CHAR(5) PRIMARY KEY,
	physicianname VARCHAR(100)
);
CREATE TABLE treatment(
	treatmentcode CHAR(5) PRIMARY KEY,
	treatmentdescription VARCHAR(100)
);
CREATE TABLE patienttreatment(
	ptreatmentid CHAR(5) PRIMARY KEY,
	patientid CHAR(5),
	physicianid CHAR(5),
	treatmentcode CHAR(5),
	ptreatmentdate DATE,
	ptreatmenttime TIMESTAMP,
	ptreatmentresult VARCHAR(100),
	CONSTRAINT FK_patientid FOREIGN KEY(patientid)
	REFERENCES patient(patientid),
	CONSTRAINT FK_physicianid FOREIGN KEY(physicianid)
	REFERENCES physician(physicianid),
	CONSTRAINT FK_treatmentcode FOREIGN KEY(treatmentcode)
	REFERENCES treatment(treatmentcode)
);

INSERT INTO patient(patientid, patientname)
VALUES
('pool1', 'kevin'),
('pool2', 'maftukh'),
('pool3', 'rapi'),
('pool3', 'buron'),
('pool3', 'lala');

SELECT * FROM patient;

INSERT INTO physician(physicianid, physicianname)
VALUES
('pol1', 'endra'),
('pol2', 'ardhian'),
('pol3', 'mikel'),
('pol4', 'kiyai'),
('pol5', 'lurah');

SELECT * FROM physician;

INSERT INTO Treatment (TreatmentCode, TreatmentDescription)
VALUES
('TR001', 'Pemeriksaan Umum'),
('TR002', 'Rontgen'),
('TR003', 'Tes Darah'),
('TR004', 'Fisioterapi'),
('TR005', 'Operasi Ringan');

SELECT * FROM treatment;

SELECT * FROM patient WHERE patientname = 'kevin';