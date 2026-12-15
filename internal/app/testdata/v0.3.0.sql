PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE goose_db_version (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		version_id INTEGER NOT NULL,
		is_applied INTEGER NOT NULL,
		tstamp TIMESTAMP DEFAULT (datetime('now'))
	);
INSERT INTO goose_db_version VALUES(1,0,1,'2026-12-15 22:44:41');
INSERT INTO goose_db_version VALUES(2,1,1,'2026-12-15 22:44:41');
CREATE TABLE users (
    id              INTEGER PRIMARY KEY,
    username        TEXT UNIQUE,
    name            TEXT NOT NULL,
    email           TEXT NOT NULL DEFAULT '',
    password_hash   TEXT,
    is_admin        INTEGER NOT NULL DEFAULT 0,
    oidc_admin      INTEGER NOT NULL DEFAULT 0,
    active          INTEGER NOT NULL DEFAULT 1,
    oidc_issuer     TEXT,
    oidc_subject    TEXT,
    locale          TEXT NOT NULL DEFAULT 'de',
    theme           TEXT NOT NULL DEFAULT 'system',
    employee_number TEXT NOT NULL DEFAULT '',
    address         TEXT NOT NULL DEFAULT '',
    iban            TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL,
    UNIQUE (oidc_issuer, oidc_subject)
);
INSERT INTO users VALUES(1,'user-a','User A','',NULL,1,0,1,NULL,NULL,'de','dark','','','','2026-12-15T22:44:41Z');
CREATE TABLE sessions (
    token_hash  TEXT PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    method      TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    expires_at  TEXT NOT NULL
);
CREATE TABLE login_failures (
    key TEXT NOT NULL,
    at  TEXT NOT NULL
);
CREATE TABLE employers (
    id          INTEGER PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users(id),
    name        TEXT NOT NULL,
    address     TEXT NOT NULL DEFAULT '',
    is_default  INTEGER NOT NULL DEFAULT 1,
    version     INTEGER NOT NULL DEFAULT 1,
    created_at  TEXT NOT NULL
);
INSERT INTO employers VALUES(1,1,'Example Company',unistr('Musterstraße 1\u000a10115 Berlin'),1,1,'2026-12-15T22:44:41Z');
CREATE TABLE claims (
    id              INTEGER PRIMARY KEY,
    user_id         INTEGER NOT NULL REFERENCES users(id),
    employer_id     INTEGER NOT NULL REFERENCES employers(id),
    title           TEXT NOT NULL DEFAULT '',
    period_start    TEXT NOT NULL,
    period_end      TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'submitted', 'paid')),
    number          TEXT,
    number_year     INTEGER,
    number_seq      INTEGER,
    current_version INTEGER NOT NULL DEFAULT 0,
    paid_at         TEXT,
    paid_note       TEXT NOT NULL DEFAULT '',
    submitting      INTEGER NOT NULL DEFAULT 0,
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL,
    UNIQUE (user_id, employer_id, number_year, number_seq)
);
INSERT INTO claims VALUES(1,1,1,'Q2 2026','2026-04-01','2026-06-30','submitted','A-2026-001',2026,1,2,NULL,'',0,6,'2026-12-15T22:44:41Z','2026-12-15T22:44:41Z');
INSERT INTO claims VALUES(2,1,1,'','2026-04-01','2026-06-30','draft',NULL,NULL,NULL,0,NULL,'',0,1,'2026-12-15T22:44:41Z','2026-12-15T22:44:41Z');
CREATE TABLE trips (
    id             INTEGER PRIMARY KEY,
    user_id        INTEGER NOT NULL REFERENCES users(id),
    employer_id    INTEGER NOT NULL REFERENCES employers(id),
    claim_id       INTEGER REFERENCES claims(id),
    purpose        TEXT NOT NULL,
    destination    TEXT NOT NULL DEFAULT '',
    start_at       TEXT NOT NULL,
    start_tz       TEXT NOT NULL,
    end_at         TEXT NOT NULL,
    end_tz         TEXT NOT NULL,
    origin_country TEXT NOT NULL DEFAULT 'DE',
    project        TEXT NOT NULL DEFAULT '',
    notes          TEXT NOT NULL DEFAULT '',
    version        INTEGER NOT NULL DEFAULT 1,
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL
);
INSERT INTO trips VALUES(1,1,1,1,'Kundentermin','Hamburg','2026-04-13T06:00:00Z','Europe/Berlin','2026-04-15T16:00:00Z','Europe/Berlin','DE','','',1,'2026-12-15T22:44:41Z','2026-12-15T22:44:41Z');
INSERT INTO trips VALUES(2,1,1,NULL,'Messe','Genf','2026-05-04T06:00:00Z','Europe/Berlin','2026-05-06T16:00:00Z','Europe/Berlin','DE','','',1,'2026-12-15T22:44:41Z','2026-12-15T22:44:41Z');
CREATE TABLE trip_stops (
    id         INTEGER PRIMARY KEY,
    trip_id    INTEGER NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    arrival_at TEXT NOT NULL,
    tz         TEXT NOT NULL,
    country    TEXT NOT NULL,
    city       TEXT NOT NULL DEFAULT '',
    business   INTEGER NOT NULL DEFAULT 1
);
INSERT INTO trip_stops VALUES(1,2,'2026-05-04T06:00:00Z','Europe/Berlin','CH','Genf',1);
CREATE TABLE trip_days (
    trip_id          INTEGER NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    date             TEXT NOT NULL,
    breakfast        INTEGER NOT NULL DEFAULT 0,
    lunch            INTEGER NOT NULL DEFAULT 0,
    dinner           INTEGER NOT NULL DEFAULT 0,
    contrib_breakfast INTEGER NOT NULL DEFAULT 0,
    contrib_lunch    INTEGER NOT NULL DEFAULT 0,
    contrib_dinner   INTEGER NOT NULL DEFAULT 0,
    breakfast_origin TEXT NOT NULL DEFAULT '',
    override_country TEXT,
    override_city    TEXT,
    override_reason  TEXT NOT NULL DEFAULT '',
    excluded         INTEGER NOT NULL DEFAULT 0,
    exclude_reason   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (trip_id, date)
);
INSERT INTO trip_days VALUES(1,'2026-04-14',1,0,0,0,0,0,'hotel:1',NULL,NULL,'',0,'');
INSERT INTO trip_days VALUES(1,'2026-04-15',1,0,0,0,0,0,'hotel:1',NULL,NULL,'',0,'');
INSERT INTO trip_days VALUES(2,'2026-05-05',0,1,0,0,0,0,'',NULL,NULL,'',0,'');
CREATE TABLE trip_nights (
    trip_id INTEGER NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    date    TEXT NOT NULL,
    kind    TEXT NOT NULL,
    PRIMARY KEY (trip_id, date)
);
INSERT INTO trip_nights VALUES(1,'2026-04-13','private_actual');
INSERT INTO trip_nights VALUES(1,'2026-04-14','private_actual');
INSERT INTO trip_nights VALUES(2,'2026-05-04','private_allowance');
INSERT INTO trip_nights VALUES(2,'2026-05-05','employer');
CREATE TABLE journeys (
    id          INTEGER PRIMARY KEY,
    trip_id     INTEGER NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    date        TEXT NOT NULL,
    vehicle     TEXT NOT NULL,
    distance_m  INTEGER NOT NULL,
    description TEXT NOT NULL DEFAULT ''
);
CREATE TABLE expenses (
    id               INTEGER PRIMARY KEY,
    user_id          INTEGER NOT NULL REFERENCES users(id),
    employer_id      INTEGER NOT NULL REFERENCES employers(id),
    trip_id          INTEGER REFERENCES trips(id),
    claim_id         INTEGER REFERENCES claims(id),
    date             TEXT NOT NULL,
    cost_type        TEXT NOT NULL,
    payer            TEXT NOT NULL CHECK (payer IN ('user', 'employer')),
    supplier         TEXT NOT NULL DEFAULT '',
    description      TEXT NOT NULL DEFAULT '',
    currency         TEXT NOT NULL DEFAULT 'EUR',
    gross_minor      INTEGER NOT NULL,
    fx_rate          TEXT NOT NULL DEFAULT '',
    fx_date          TEXT,
    eur_debit        INTEGER,
    vat_unknown      INTEGER NOT NULL DEFAULT 1,
    vat_json         TEXT NOT NULL DEFAULT '[]',
    nights_json      TEXT NOT NULL DEFAULT '[]',
    includes_breakfast INTEGER NOT NULL DEFAULT 0,
    fuel             INTEGER NOT NULL DEFAULT 0,
    hospitality_json TEXT,
    version          INTEGER NOT NULL DEFAULT 1,
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL,
    CHECK (trip_id IS NULL OR claim_id IS NULL)
);
INSERT INTO expenses VALUES(1,1,1,1,NULL,'2026-04-15','lodging','user','Hotel Hafen','','EUR',17800,'',NULL,NULL,1,'[]','["2026-04-13","2026-04-14"]',1,0,NULL,1,'2026-12-15T22:44:41Z','2026-12-15T22:44:41Z');
INSERT INTO expenses VALUES(2,1,1,NULL,1,'2026-04-16','tools_equipment','user','Werkzeug GmbH','','EUR',4000,'',NULL,NULL,1,'[]','[]',0,0,NULL,1,'2026-12-15T22:44:41Z','2026-12-15T22:44:41Z');
INSERT INTO expenses VALUES(3,1,1,NULL,1,'2026-04-17','software_services','user','Software AG','','EUR',3000,'',NULL,NULL,1,'[]','[]',0,0,NULL,2,'2026-12-15T22:44:41Z','2026-12-15T22:44:41Z');
CREATE TABLE receipts (
    id           INTEGER PRIMARY KEY,
    user_id      INTEGER NOT NULL REFERENCES users(id),
    kind         TEXT NOT NULL DEFAULT 'file' CHECK (kind IN ('file', 'self_issued')),
    status       TEXT NOT NULL DEFAULT 'inbox' CHECK (status IN ('inbox', 'confirmed', 'void')),
    sha256       TEXT NOT NULL DEFAULT '',
    filename     TEXT NOT NULL DEFAULT '',
    mime         TEXT NOT NULL DEFAULT '',
    size         INTEGER NOT NULL DEFAULT 0,
    pages        INTEGER NOT NULL DEFAULT 1,
    storage_key  TEXT NOT NULL DEFAULT '',
    preview_key  TEXT NOT NULL DEFAULT '',
    self_json    TEXT,
    number       TEXT,
    number_year  INTEGER,
    number_seq   INTEGER,
    confirmed_at TEXT,
    void_reason  TEXT NOT NULL DEFAULT '',
    note         TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    UNIQUE (user_id, number_year, number_seq)
);
INSERT INTO receipts VALUES(1,1,'file','confirmed','03954b76497efc7f902f73869404dd941da7ac19ef86c8dbab378a2a7cd83f2b','hotel.png','image/png',5155,1,'files/36/369a4d60bb29a67ada592f22075d40cd.png','files/fe/fe413277a06773d0daac050ea2adb554.png',NULL,'B-2026-0001',2026,1,'2026-12-15T22:44:41Z','','','2026-12-15T22:44:41Z');
INSERT INTO receipts VALUES(2,1,'file','confirmed','72d9f4c8b286976d5db37d3cd52ec1339498254166905a668ab4930caa47289d','tools.png','image/png',5147,1,'files/ad/ad0314d0fa0bbf26ded27e6836927fb6.png','files/96/96256208f610a8be195778a791e8da4d.png',NULL,'B-2026-0002',2026,2,'2026-12-15T22:44:41Z','','','2026-12-15T22:44:41Z');
INSERT INTO receipts VALUES(3,1,'file','confirmed','dd66f1cd91eb7bffa7504a56418ccce730c2906984e87182fd820ba06356962f','software.png','image/png',5097,1,'files/d9/d995f030ed6f5e124352c41cb07f844d.png','files/ef/ef5b8cd14ee5501a2ea292e554795a08.png',NULL,'B-2026-0003',2026,3,'2026-12-15T22:44:41Z','','','2026-12-15T22:44:41Z');
CREATE TABLE receipt_links (
    receipt_id INTEGER NOT NULL REFERENCES receipts(id),
    expense_id INTEGER NOT NULL REFERENCES expenses(id) ON DELETE CASCADE,
    PRIMARY KEY (receipt_id, expense_id)
);
INSERT INTO receipt_links VALUES(1,1);
INSERT INTO receipt_links VALUES(2,2);
INSERT INTO receipt_links VALUES(3,3);
CREATE TABLE advances (
    id          INTEGER PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users(id),
    employer_id INTEGER NOT NULL REFERENCES employers(id),
    claim_id    INTEGER REFERENCES claims(id),
    date        TEXT NOT NULL,
    amount      INTEGER NOT NULL CHECK (amount > 0),
    note        TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL
);
INSERT INTO advances VALUES(1,1,1,1,'2026-04-01',10000,'Reisekostenvorschuss','2026-12-15T22:44:41Z');
CREATE TABLE claim_versions (
    id            INTEGER PRIMARY KEY,
    claim_id      INTEGER NOT NULL REFERENCES claims(id),
    version       INTEGER NOT NULL,
    snapshot_json TEXT NOT NULL,
    payout        INTEGER NOT NULL,
    pdf_key       TEXT NOT NULL,
    pdf_sha256    TEXT NOT NULL,
    zip_key       TEXT NOT NULL,
    zip_sha256    TEXT NOT NULL,
    submitted_at  TEXT NOT NULL,
    superseded_at TEXT,
    unlock_reason TEXT NOT NULL DEFAULT '',
    UNIQUE (claim_id, version)
);
INSERT INTO claim_versions VALUES(1,1,1,'{"schemaVersion":1,"app":"spesen","locale":"de","claim":{"id":1,"number":"A-2026-001","version":1,"title":"Q2 2026","periodStart":"2026-04-01","periodEnd":"2026-06-30","submittedAt":"2026-12-15T22:44:41Z"},"user":{"name":"User A","email":"","employeeNumber":"","address":"","iban":""},"employer":{"name":"Example Company","address":"Musterstraße 1\n10115 Berlin"},"trips":[{"id":1,"purpose":"Kundentermin","destination":"Hamburg","start":"2026-04-13T08:00","startTz":"Europe/Berlin","end":"2026-04-15T18:00","endTz":"Europe/Berlin","project":"","notes":"","stops":[],"dayInputs":[{"date":"2026-04-14","input":{"provided":{"breakfast":true,"lunch":false,"dinner":false},"contributions":{"breakfast":0,"lunch":0,"dinner":0},"excluded":false},"breakfastOrigin":"hotel:1"},{"date":"2026-04-15","input":{"provided":{"breakfast":true,"lunch":false,"dinner":false},"contributions":{"breakfast":0,"lunch":0,"dinner":0},"excluded":false},"breakfastOrigin":"hotel:1"}],"expenses":[{"id":1,"tripId":1,"date":"2026-04-15","costType":"lodging","payer":"user","supplier":"Hotel Hafen","description":"","currency":"EUR","grossMinor":17800,"exponent":2,"vatUnknown":true,"vat":[],"nights":["2026-04-13","2026-04-14"],"receipts":["B-2026-0001"],"result":{"expenseId":1,"costType":"lodging","payer":"user","grossEur":17800,"reimbursable":17800,"ruleIds":["C15","C12"]}}],"result":{"tripId":1,"days":[{"date":"2026-04-13","type":"partial","location":{"country":"DE"},"absenceMinutes":0,"rate":{"table":"meal_rates","year":2026,"location":{"country":"DE"},"source":"Inland: § 9 Abs. 4a EStG, R 9.7 LStR","revision":1},"fullRate":2800,"base":1400,"deductions":[],"afterDeduction":1400,"excluded":false,"frozenElsewhere":0,"payable":1400,"ruleIds":["C-MEAL"]},{"date":"2026-04-14","type":"full","location":{"country":"DE"},"absenceMinutes":0,"rate":{"table":"meal_rates","year":2026,"location":{"country":"DE"},"source":"Inland: § 9 Abs. 4a EStG, R 9.7 LStR","revision":1},"fullRate":2800,"base":2800,"deductions":[{"meal":"breakfast","percent":20,"gross":560,"contribution":0,"amount":560}],"afterDeduction":2240,"excluded":false,"frozenElsewhere":0,"payable":2240,"ruleIds":["C-MEAL","C10"]},{"date":"2026-04-15","type":"partial","location":{"country":"DE"},"absenceMinutes":0,"rate":{"table":"meal_rates","year":2026,"location":{"country":"DE"},"source":"Inland: § 9 Abs. 4a EStG, R 9.7 LStR","revision":1},"fullRate":2800,"base":1400,"deductions":[{"meal":"breakfast","percent":20,"gross":560,"contribution":0,"amount":560}],"afterDeduction":840,"excluded":false,"frozenElsewhere":0,"payable":840,"ruleIds":["C-MEAL","C10"]}],"nights":[{"date":"2026-04-13","kind":"private_actual","location":{"country":"DE"},"allowance":0,"ruleId":"C12"},{"date":"2026-04-14","kind":"private_actual","location":{"country":"DE"},"allowance":0,"ruleId":"C12"}],"journeys":[],"expenses":[{"expenseId":1,"costType":"lodging","payer":"user","grossEur":17800,"reimbursable":17800,"ruleIds":["C15","C12"]}],"totals":{"meals":4480,"lodgingAllowance":0,"mileage":0,"expenses":17800,"byCostType":{"lodging":17800},"companyPaid":0,"total":22280}}}],"outlays":[{"id":3,"date":"2026-04-17","costType":"software_services","payer":"user","supplier":"Software AG","description":"","currency":"EUR","grossMinor":2000,"exponent":2,"vatUnknown":true,"vat":[],"nights":[],"receipts":["B-2026-0003"],"result":{"expenseId":3,"costType":"software_services","payer":"user","grossEur":2000,"reimbursable":2000,"ruleIds":["C15","C22"]}},{"id":2,"date":"2026-04-16","costType":"tools_equipment","payer":"user","supplier":"Werkzeug GmbH","description":"","currency":"EUR","grossMinor":4000,"exponent":2,"vatUnknown":true,"vat":[],"nights":[],"receipts":["B-2026-0002"],"result":{"expenseId":2,"costType":"tools_equipment","payer":"user","grossEur":4000,"reimbursable":4000,"ruleIds":["C15","C22"]}}],"advances":[{"id":1,"date":"2026-04-01","amount":10000,"note":"Reisekostenvorschuss"}],"totals":{"travel":22280,"outlays":6000,"reimbursement":28280,"advances":10000,"payout":18280,"repayment":false},"issues":[],"warningsAcknowledged":true,"receipts":[{"id":1,"number":"B-2026-0001","kind":"file","filename":"hotel.png","mime":"image/png","pages":1,"sha256":"03954b76497efc7f902f73869404dd941da7ac19ef86c8dbab378a2a7cd83f2b","zipPath":"evidence/B-2026-0001.png"},{"id":2,"number":"B-2026-0002","kind":"file","filename":"tools.png","mime":"image/png","pages":1,"sha256":"72d9f4c8b286976d5db37d3cd52ec1339498254166905a668ab4930caa47289d","zipPath":"evidence/B-2026-0002.png"},{"id":3,"number":"B-2026-0003","kind":"file","filename":"software.png","mime":"image/png","pages":1,"sha256":"dd66f1cd91eb7bffa7504a56418ccce730c2906984e87182fd820ba06356962f","zipPath":"evidence/B-2026-0003.png"}],"rates":[{"table":"meal_rates","year":2026,"location":{"country":"DE"},"source":"Inland: § 9 Abs. 4a EStG, R 9.7 LStR","revision":1}],"generatedAt":"2026-12-15T22:44:41Z"}',18280,'exports/3b/3b19ea9066910191212a495c0af29d04.pdf','1d333fe65fa67ceb525cd81f9287f832209f107253023853a205aa6fbb9f3733','exports/89/89eed726656dd28cd2eacc721784e160.zip','7a320cfa72bb8197c723a6eb184162b517375c597d4089961f92ecd83a2d1aa5','2026-12-15T22:44:41Z','2026-12-15T22:44:41Z','Softwarebetrag korrigiert');
INSERT INTO claim_versions VALUES(2,1,2,'{"schemaVersion":1,"app":"spesen","locale":"de","claim":{"id":1,"number":"A-2026-001","version":2,"title":"Q2 2026","periodStart":"2026-04-01","periodEnd":"2026-06-30","submittedAt":"2026-12-15T22:44:41Z","previousUnlockReason":"Softwarebetrag korrigiert"},"user":{"name":"User A","email":"","employeeNumber":"","address":"","iban":""},"employer":{"name":"Example Company","address":"Musterstraße 1\n10115 Berlin"},"trips":[{"id":1,"purpose":"Kundentermin","destination":"Hamburg","start":"2026-04-13T08:00","startTz":"Europe/Berlin","end":"2026-04-15T18:00","endTz":"Europe/Berlin","project":"","notes":"","stops":[],"dayInputs":[{"date":"2026-04-14","input":{"provided":{"breakfast":true,"lunch":false,"dinner":false},"contributions":{"breakfast":0,"lunch":0,"dinner":0},"excluded":false},"breakfastOrigin":"hotel:1"},{"date":"2026-04-15","input":{"provided":{"breakfast":true,"lunch":false,"dinner":false},"contributions":{"breakfast":0,"lunch":0,"dinner":0},"excluded":false},"breakfastOrigin":"hotel:1"}],"expenses":[{"id":1,"tripId":1,"date":"2026-04-15","costType":"lodging","payer":"user","supplier":"Hotel Hafen","description":"","currency":"EUR","grossMinor":17800,"exponent":2,"vatUnknown":true,"vat":[],"nights":["2026-04-13","2026-04-14"],"receipts":["B-2026-0001"],"result":{"expenseId":1,"costType":"lodging","payer":"user","grossEur":17800,"reimbursable":17800,"ruleIds":["C15","C12"]}}],"result":{"tripId":1,"days":[{"date":"2026-04-13","type":"partial","location":{"country":"DE"},"absenceMinutes":0,"rate":{"table":"meal_rates","year":2026,"location":{"country":"DE"},"source":"Inland: § 9 Abs. 4a EStG, R 9.7 LStR","revision":1},"fullRate":2800,"base":1400,"deductions":[],"afterDeduction":1400,"excluded":false,"frozenElsewhere":0,"payable":1400,"ruleIds":["C-MEAL"]},{"date":"2026-04-14","type":"full","location":{"country":"DE"},"absenceMinutes":0,"rate":{"table":"meal_rates","year":2026,"location":{"country":"DE"},"source":"Inland: § 9 Abs. 4a EStG, R 9.7 LStR","revision":1},"fullRate":2800,"base":2800,"deductions":[{"meal":"breakfast","percent":20,"gross":560,"contribution":0,"amount":560}],"afterDeduction":2240,"excluded":false,"frozenElsewhere":0,"payable":2240,"ruleIds":["C-MEAL","C10"]},{"date":"2026-04-15","type":"partial","location":{"country":"DE"},"absenceMinutes":0,"rate":{"table":"meal_rates","year":2026,"location":{"country":"DE"},"source":"Inland: § 9 Abs. 4a EStG, R 9.7 LStR","revision":1},"fullRate":2800,"base":1400,"deductions":[{"meal":"breakfast","percent":20,"gross":560,"contribution":0,"amount":560}],"afterDeduction":840,"excluded":false,"frozenElsewhere":0,"payable":840,"ruleIds":["C-MEAL","C10"]}],"nights":[{"date":"2026-04-13","kind":"private_actual","location":{"country":"DE"},"allowance":0,"ruleId":"C12"},{"date":"2026-04-14","kind":"private_actual","location":{"country":"DE"},"allowance":0,"ruleId":"C12"}],"journeys":[],"expenses":[{"expenseId":1,"costType":"lodging","payer":"user","grossEur":17800,"reimbursable":17800,"ruleIds":["C15","C12"]}],"totals":{"meals":4480,"lodgingAllowance":0,"mileage":0,"expenses":17800,"byCostType":{"lodging":17800},"companyPaid":0,"total":22280}}}],"outlays":[{"id":3,"date":"2026-04-17","costType":"software_services","payer":"user","supplier":"Software AG","description":"","currency":"EUR","grossMinor":3000,"exponent":2,"vatUnknown":true,"vat":[],"nights":[],"receipts":["B-2026-0003"],"result":{"expenseId":3,"costType":"software_services","payer":"user","grossEur":3000,"reimbursable":3000,"ruleIds":["C15","C22"]}},{"id":2,"date":"2026-04-16","costType":"tools_equipment","payer":"user","supplier":"Werkzeug GmbH","description":"","currency":"EUR","grossMinor":4000,"exponent":2,"vatUnknown":true,"vat":[],"nights":[],"receipts":["B-2026-0002"],"result":{"expenseId":2,"costType":"tools_equipment","payer":"user","grossEur":4000,"reimbursable":4000,"ruleIds":["C15","C22"]}}],"advances":[{"id":1,"date":"2026-04-01","amount":10000,"note":"Reisekostenvorschuss"}],"totals":{"travel":22280,"outlays":7000,"reimbursement":29280,"advances":10000,"payout":19280,"repayment":false},"issues":[],"warningsAcknowledged":true,"receipts":[{"id":1,"number":"B-2026-0001","kind":"file","filename":"hotel.png","mime":"image/png","pages":1,"sha256":"03954b76497efc7f902f73869404dd941da7ac19ef86c8dbab378a2a7cd83f2b","zipPath":"evidence/B-2026-0001.png"},{"id":2,"number":"B-2026-0002","kind":"file","filename":"tools.png","mime":"image/png","pages":1,"sha256":"72d9f4c8b286976d5db37d3cd52ec1339498254166905a668ab4930caa47289d","zipPath":"evidence/B-2026-0002.png"},{"id":3,"number":"B-2026-0003","kind":"file","filename":"software.png","mime":"image/png","pages":1,"sha256":"dd66f1cd91eb7bffa7504a56418ccce730c2906984e87182fd820ba06356962f","zipPath":"evidence/B-2026-0003.png"}],"rates":[{"table":"meal_rates","year":2026,"location":{"country":"DE"},"source":"Inland: § 9 Abs. 4a EStG, R 9.7 LStR","revision":1}],"generatedAt":"2026-12-15T22:44:41Z"}',19280,'exports/b8/b87b13c7b53abfb15257044f3cfcba89.pdf','eecca81ad96bdb0c039cd16be364c9c855f3914f037f4831533ccf61b1e956a5','exports/66/665a166ef681d901013203fbdf37e9f9.zip','1ee370c68f1a8abb71dcf1d327cb16ae4b5a597a184b2b9cb1b851642ad971e6','2026-12-15T22:44:41Z',NULL,'');
CREATE TABLE frozen_days (
    trip_id  INTEGER NOT NULL REFERENCES trips(id),
    date     TEXT NOT NULL,
    claim_id INTEGER NOT NULL REFERENCES claims(id),
    cents    INTEGER NOT NULL,
    PRIMARY KEY (trip_id, date)
);
INSERT INTO frozen_days VALUES(1,'2026-04-13',1,1400);
INSERT INTO frozen_days VALUES(1,'2026-04-14',1,2240);
INSERT INTO frozen_days VALUES(1,'2026-04-15',1,840);
CREATE TABLE meal_rates (
    id         INTEGER PRIMARY KEY,
    year       INTEGER NOT NULL,
    country    TEXT NOT NULL,
    city       TEXT NOT NULL DEFAULT '',
    label      TEXT NOT NULL DEFAULT '',
    full_day   INTEGER NOT NULL,
    partial    INTEGER NOT NULL,
    lodging    INTEGER NOT NULL,
    source     TEXT NOT NULL,
    revision   INTEGER NOT NULL DEFAULT 1,
    active     INTEGER NOT NULL DEFAULT 1,
    reason     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE (year, country, city, revision)
);
INSERT INTO meal_rates VALUES(3,2026,'DE','','Deutschland',2800,1400,2000,'Inland: § 9 Abs. 4a EStG, R 9.7 LStR',1,1,'','2026-12-15T22:44:41Z');
INSERT INTO meal_rates VALUES(607,2026,'CH','Bern','Schweiz',8200,5500,19500,'Ausland: BMF-Schreiben Reisekosten 2026',1,1,'','2026-12-15T22:44:41Z');
INSERT INTO meal_rates VALUES(608,2026,'CH','Genf','Schweiz',7000,4700,19700,'Ausland: BMF-Schreiben Reisekosten 2026',1,1,'','2026-12-15T22:44:41Z');
INSERT INTO meal_rates VALUES(609,2026,'CH','','Schweiz',7000,4700,19500,'Ausland: BMF-Schreiben Reisekosten 2026',1,1,'','2026-12-15T22:44:41Z');
CREATE TABLE mileage_rates (
    id           INTEGER PRIMARY KEY,
    vehicle      TEXT NOT NULL,
    valid_from   TEXT NOT NULL,
    cents_per_km INTEGER NOT NULL,
    source       TEXT NOT NULL,
    revision     INTEGER NOT NULL DEFAULT 1,
    active       INTEGER NOT NULL DEFAULT 1,
    created_at   TEXT NOT NULL
);
INSERT INTO mileage_rates VALUES(1,'car','2014-01-01',30,'Kilometersätze: § 9 Abs. 1 Satz 3 Nr. 4a EStG',1,1,'2026-12-15T22:44:41Z');
INSERT INTO mileage_rates VALUES(2,'other_motor_vehicle','2014-01-01',20,'Kilometersätze: § 9 Abs. 1 Satz 3 Nr. 4a EStG',1,1,'2026-12-15T22:44:41Z');
CREATE TABLE countries (
    iso      TEXT PRIMARY KEY,
    bmf_name TEXT NOT NULL
);
INSERT INTO countries VALUES('CH','Schweiz');
CREATE TABLE audit_log (
    id         INTEGER PRIMARY KEY,
    owner_id   INTEGER,
    actor_id   INTEGER,
    entity     TEXT NOT NULL,
    entity_id  INTEGER,
    action     TEXT NOT NULL,
    reason     TEXT NOT NULL DEFAULT '',
    data_json  TEXT NOT NULL DEFAULT '{}',
    at         TEXT NOT NULL
);
INSERT INTO audit_log VALUES(1,1,1,'user',1,'setup','','{"username":"user-a"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(2,1,1,'employer',1,'create','','{"name":"Example Company","address":"Musterstraße 1\n10115 Berlin"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(3,1,1,'trip',1,'create','','{"purpose":"Kundentermin","destination":"Hamburg","start":"2026-04-13T08:00","startTz":"Europe/Berlin","end":"2026-04-15T18:00","endTz":"Europe/Berlin","nights":[{"date":"2026-04-13","kind":"private_actual"},{"date":"2026-04-14","kind":"private_actual"}]}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(4,1,1,'receipt',1,'upload','','{"filename":"hotel.png","sha256":"03954b76497efc7f902f73869404dd941da7ac19ef86c8dbab378a2a7cd83f2b","size":5155}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(5,1,1,'receipt',1,'confirm','','{"number":"B-2026-0001"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(6,1,1,'trip',1,'suggest_breakfast','','{"dates":["2026-04-14","2026-04-15"],"expense":1}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(7,1,1,'expense',1,'create','','{"tripId":1,"date":"2026-04-15","costType":"lodging","payer":"user","supplier":"Hotel Hafen","currency":"EUR","grossMinor":17800,"vatUnknown":true,"nights":["2026-04-13","2026-04-14"],"includesBreakfast":true,"fuel":false,"receiptIds":[1]}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(8,1,1,'receipt',2,'upload','','{"filename":"tools.png","sha256":"72d9f4c8b286976d5db37d3cd52ec1339498254166905a668ab4930caa47289d","size":5147}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(9,1,1,'receipt',2,'confirm','','{"number":"B-2026-0002"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(10,1,1,'expense',2,'create','','{"date":"2026-04-16","costType":"tools_equipment","payer":"user","supplier":"Werkzeug GmbH","currency":"EUR","grossMinor":4000,"vatUnknown":true,"includesBreakfast":false,"fuel":false,"receiptIds":[2]}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(11,1,1,'receipt',3,'upload','','{"filename":"software.png","sha256":"dd66f1cd91eb7bffa7504a56418ccce730c2906984e87182fd820ba06356962f","size":5097}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(12,1,1,'receipt',3,'confirm','','{"number":"B-2026-0003"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(13,1,1,'expense',3,'create','','{"date":"2026-04-17","costType":"software_services","payer":"user","supplier":"Software AG","currency":"EUR","grossMinor":2000,"vatUnknown":true,"includesBreakfast":false,"fuel":false,"receiptIds":[3]}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(14,1,1,'advance',1,'create','','{"date":"2026-04-01","amount":10000,"note":"Reisekostenvorschuss"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(15,1,1,'claim',1,'create','','{"title":"Q2 2026","periodStart":"2026-04-01","periodEnd":"2026-06-30"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(16,1,1,'claim',1,'submit','','{"number":"A-2026-001","payout":18280,"pdfSha256":"1d333fe65fa67ceb525cd81f9287f832209f107253023853a205aa6fbb9f3733","version":1,"warningsAcknowledged":0,"zipSha256":"7a320cfa72bb8197c723a6eb184162b517375c597d4089961f92ecd83a2d1aa5"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(17,1,1,'claim',1,'unlock','Softwarebetrag korrigiert','{"version":1}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(18,1,1,'expense',3,'update','','{"date":"2026-04-17","costType":"software_services","payer":"user","supplier":"Software AG","currency":"EUR","grossMinor":3000,"vatUnknown":true,"includesBreakfast":false,"fuel":false,"receiptIds":[3]}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(19,1,1,'claim',1,'submit','','{"number":"A-2026-001","payout":19280,"pdfSha256":"eecca81ad96bdb0c039cd16be364c9c855f3914f037f4831533ccf61b1e956a5","version":2,"warningsAcknowledged":0,"zipSha256":"1ee370c68f1a8abb71dcf1d327cb16ae4b5a597a184b2b9cb1b851642ad971e6"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(20,1,1,'claim',1,'paid','','{"date":"2026-07-05"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(21,1,1,'claim',1,'unpaid','Zahlung storniert','{}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(22,1,1,'claim',2,'create','','{"periodStart":"2026-04-01","periodEnd":"2026-06-30"}','2026-12-15T22:44:41Z');
INSERT INTO audit_log VALUES(23,1,1,'trip',2,'create','','{"purpose":"Messe","destination":"Genf","start":"2026-05-04T08:00","startTz":"Europe/Berlin","end":"2026-05-06T18:00","endTz":"Europe/Berlin","stops":[{"arrival":"2026-05-04T08:00","tz":"Europe/Berlin","country":"CH","city":"Genf","business":true}],"days":[{"date":"2026-05-05","breakfast":false,"lunch":true,"dinner":false,"contribBreakfast":0,"contribLunch":0,"contribDinner":0,"excluded":false}],"nights":[{"date":"2026-05-04","kind":"private_allowance"},{"date":"2026-05-05","kind":"employer"}]}','2026-12-15T22:44:41Z');
PRAGMA writable_schema=ON;
CREATE TABLE IF NOT EXISTS sqlite_sequence(name,seq);
DELETE FROM sqlite_sequence;
INSERT INTO sqlite_sequence VALUES('goose_db_version',2);
CREATE INDEX sessions_user ON sessions(user_id);
CREATE INDEX login_failures_key ON login_failures(key, at);
CREATE INDEX employers_user ON employers(user_id);
CREATE INDEX claims_user ON claims(user_id);
CREATE INDEX trips_user ON trips(user_id, end_at);
CREATE INDEX expenses_user ON expenses(user_id, date);
CREATE INDEX expenses_trip ON expenses(trip_id);
CREATE INDEX receipts_user ON receipts(user_id, status);
CREATE INDEX receipts_sha ON receipts(user_id, sha256);
CREATE INDEX audit_owner ON audit_log(owner_id, at);
PRAGMA writable_schema=OFF;
COMMIT;
