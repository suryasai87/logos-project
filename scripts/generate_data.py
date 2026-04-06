#!/usr/bin/env python3
"""
Generate synthetic healthcare data for LOGOS project demo.
Creates 5 tables in hls_amer_catalog.logos_healthcare via Databricks SQL Statements API.
"""

import json
import random
import subprocess
import sys
import time
import uuid
from datetime import datetime, timedelta

# Configuration
CATALOG = "hls_amer_catalog"
SCHEMA = "logos_healthcare"
WAREHOUSE_ID = "4b28691c780d9875"
PROFILE = "DEFAULT"
FQN = f"{CATALOG}.{SCHEMA}"

# Seed for reproducibility
random.seed(42)

# --- Reference Data ---

FIRST_NAMES = [
    "James", "Mary", "Robert", "Patricia", "John", "Jennifer", "Michael", "Linda",
    "David", "Elizabeth", "William", "Barbara", "Richard", "Susan", "Joseph", "Jessica",
    "Thomas", "Sarah", "Charles", "Karen", "Christopher", "Lisa", "Daniel", "Nancy",
    "Matthew", "Betty", "Anthony", "Margaret", "Mark", "Sandra", "Donald", "Ashley",
    "Steven", "Dorothy", "Paul", "Kimberly", "Andrew", "Emily", "Joshua", "Donna",
    "Kenneth", "Michelle", "Kevin", "Carol", "Brian", "Amanda", "George", "Melissa",
    "Timothy", "Deborah", "Ronald", "Stephanie", "Edward", "Rebecca", "Jason", "Sharon",
    "Jeffrey", "Laura", "Ryan", "Cynthia", "Jacob", "Kathleen", "Gary", "Amy",
    "Nicholas", "Angela", "Eric", "Shirley", "Jonathan", "Anna", "Stephen", "Brenda",
    "Larry", "Pamela", "Justin", "Emma", "Scott", "Nicole", "Brandon", "Helen",
    "Benjamin", "Samantha", "Samuel", "Katherine", "Raymond", "Christine", "Gregory", "Debra",
    "Frank", "Rachel", "Alexander", "Carolyn", "Patrick", "Janet", "Jack", "Catherine",
]

LAST_NAMES = [
    "Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis",
    "Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson",
    "Thomas", "Taylor", "Moore", "Jackson", "Martin", "Lee", "Perez", "Thompson",
    "White", "Harris", "Sanchez", "Clark", "Ramirez", "Lewis", "Robinson", "Walker",
    "Young", "Allen", "King", "Wright", "Scott", "Torres", "Nguyen", "Hill", "Flores",
    "Green", "Adams", "Nelson", "Baker", "Hall", "Rivera", "Campbell", "Mitchell",
    "Carter", "Roberts", "Gomez", "Phillips", "Evans", "Turner", "Diaz", "Parker",
    "Cruz", "Edwards", "Collins", "Reyes", "Stewart", "Morris", "Morales", "Murphy",
    "Cook", "Rogers", "Gutierrez", "Ortiz", "Morgan", "Cooper", "Peterson", "Bailey",
    "Reed", "Kelly", "Howard", "Ramos", "Kim", "Cox", "Ward", "Richardson", "Watson",
]

SPECIALTIES = [
    "Cardiology", "Oncology", "Neurology", "Orthopedics", "Primary Care",
    "Emergency Medicine", "Pulmonology", "Endocrinology",
]

DEPARTMENTS = [
    "Internal Medicine", "Surgery", "Emergency", "Pediatrics", "Radiology",
    "Pathology", "Psychiatry", "Obstetrics",
]

FACILITIES = [
    "Memorial General Hospital", "St. Mary Medical Center", "University Health System",
    "Riverside Community Hospital", "Pacific Coast Medical Center",
]

ENCOUNTER_TYPES = ["Inpatient", "Outpatient", "Emergency", "Telehealth"]
ENCOUNTER_STATUSES = ["completed", "in-progress", "cancelled"]
BLOOD_TYPES = ["A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"]
GENDERS = ["M", "F", "O"]
SEVERITIES = ["mild", "moderate", "severe", "critical"]
FREQUENCIES = ["daily", "twice daily", "as needed", "weekly"]
ROUTES = ["oral", "IV", "topical", "inhaled"]

STREETS = [
    "Main St", "Oak Ave", "Maple Dr", "Cedar Ln", "Pine St", "Elm Blvd",
    "Washington Ave", "Park Dr", "Lake Rd", "Forest Way", "River Rd", "Hill St",
    "Valley Dr", "Spring Ln", "Sunset Blvd", "Broadway", "Church St", "Market St",
]

CITIES = [
    ("New York", "NY", "100"), ("Los Angeles", "CA", "900"), ("Chicago", "IL", "606"),
    ("Houston", "TX", "770"), ("Phoenix", "AZ", "850"), ("Philadelphia", "PA", "191"),
    ("San Antonio", "TX", "782"), ("San Diego", "CA", "921"), ("Dallas", "TX", "752"),
    ("Austin", "TX", "787"), ("Denver", "CO", "802"), ("Seattle", "WA", "981"),
    ("Boston", "MA", "021"), ("Atlanta", "GA", "303"), ("Miami", "FL", "331"),
]

ICD10_CODES = [
    ("E11.9", "Type 2 diabetes mellitus without complications"),
    ("I10", "Essential (primary) hypertension"),
    ("J18.9", "Pneumonia, unspecified organism"),
    ("M54.5", "Low back pain"),
    ("J06.9", "Acute upper respiratory infection, unspecified"),
    ("E78.5", "Dyslipidemia, unspecified"),
    ("K21.0", "Gastro-esophageal reflux disease with esophagitis"),
    ("F32.9", "Major depressive disorder, single episode, unspecified"),
    ("J45.909", "Unspecified asthma, uncomplicated"),
    ("N39.0", "Urinary tract infection, site not specified"),
    ("G43.909", "Migraine, unspecified, not intractable"),
    ("M79.3", "Panniculitis, unspecified"),
    ("R10.9", "Unspecified abdominal pain"),
    ("E03.9", "Hypothyroidism, unspecified"),
    ("I25.10", "Atherosclerotic heart disease of native coronary artery"),
    ("J44.1", "Chronic obstructive pulmonary disease with acute exacerbation"),
    ("K58.9", "Irritable bowel syndrome without diarrhea"),
    ("L30.9", "Dermatitis, unspecified"),
    ("M25.50", "Pain in unspecified joint"),
    ("R51.9", "Headache, unspecified"),
    ("E66.01", "Morbid (severe) obesity due to excess calories"),
    ("G47.00", "Insomnia, unspecified"),
    ("I48.91", "Unspecified atrial fibrillation"),
    ("J02.9", "Acute pharyngitis, unspecified"),
    ("M17.11", "Primary osteoarthritis, right knee"),
    ("N18.3", "Chronic kidney disease, stage 3"),
    ("R05.9", "Cough, unspecified"),
    ("Z23", "Encounter for immunization"),
    ("D64.9", "Anemia, unspecified"),
    ("B34.9", "Viral infection, unspecified"),
]

MEDICATIONS = [
    ("Metformin", "500mg", "oral"), ("Metformin", "1000mg", "oral"),
    ("Lisinopril", "10mg", "oral"), ("Lisinopril", "20mg", "oral"),
    ("Atorvastatin", "20mg", "oral"), ("Atorvastatin", "40mg", "oral"),
    ("Amlodipine", "5mg", "oral"), ("Amlodipine", "10mg", "oral"),
    ("Omeprazole", "20mg", "oral"), ("Omeprazole", "40mg", "oral"),
    ("Metoprolol", "25mg", "oral"), ("Metoprolol", "50mg", "oral"),
    ("Levothyroxine", "50mcg", "oral"), ("Levothyroxine", "100mcg", "oral"),
    ("Amoxicillin", "500mg", "oral"), ("Amoxicillin", "875mg", "oral"),
    ("Albuterol", "90mcg", "inhaled"), ("Fluticasone", "50mcg", "inhaled"),
    ("Ibuprofen", "400mg", "oral"), ("Ibuprofen", "800mg", "oral"),
    ("Acetaminophen", "500mg", "oral"), ("Acetaminophen", "1000mg", "oral"),
    ("Prednisone", "10mg", "oral"), ("Prednisone", "20mg", "oral"),
    ("Gabapentin", "300mg", "oral"), ("Gabapentin", "600mg", "oral"),
    ("Sertraline", "50mg", "oral"), ("Sertraline", "100mg", "oral"),
    ("Losartan", "50mg", "oral"), ("Losartan", "100mg", "oral"),
    ("Hydrochlorothiazide", "25mg", "oral"),
    ("Furosemide", "20mg", "oral"), ("Furosemide", "40mg", "IV"),
    ("Warfarin", "5mg", "oral"), ("Apixaban", "5mg", "oral"),
    ("Insulin Glargine", "10 units", "subcutaneous"),
    ("Cephalexin", "500mg", "oral"), ("Azithromycin", "250mg", "oral"),
    ("Ciprofloxacin", "500mg", "oral"), ("Doxycycline", "100mg", "oral"),
    ("Pantoprazole", "40mg", "IV"), ("Ondansetron", "4mg", "IV"),
    ("Morphine", "2mg", "IV"), ("Ketorolac", "30mg", "IV"),
    ("Triamcinolone", "0.1%", "topical"), ("Mupirocin", "2%", "topical"),
    ("Hydrocortisone", "1%", "topical"),
]

ENCOUNTER_NOTES = [
    "Patient presented with chief complaint. Vitals stable. Physical exam unremarkable.",
    "Follow-up visit. Patient reports improvement in symptoms. Continue current treatment.",
    "New patient visit. Comprehensive history and physical completed.",
    "Patient admitted for observation. Labs ordered. Awaiting results.",
    "Telehealth visit. Patient reports compliance with medications. No new concerns.",
    "Emergency presentation. Patient stabilized. Admitted for further workup.",
    "Routine annual wellness exam. Screening labs ordered.",
    "Post-operative follow-up. Incision healing well. No signs of infection.",
    "Patient reports worsening symptoms. Medication adjusted. Follow-up in 2 weeks.",
    "Consultation requested by primary care. Specialist evaluation completed.",
]

INSURANCE_PREFIXES = ["BCBS", "UHC", "AETNA", "CIGNA", "HUMANA", "KAISER", "MEDICARE", "MEDICAID"]


def sql_escape(s):
    """Escape single quotes for SQL strings."""
    if s is None:
        return "NULL"
    return str(s).replace("'", "''")


def exec_sql(sql, wait=True):
    """Execute SQL via Databricks SQL Statements API."""
    payload = {
        "warehouse_id": WAREHOUSE_ID,
        "statement": sql,
        "wait_timeout": "50s",
    }
    cmd = [
        "databricks", "api", "post", "/api/2.0/sql/statements",
        "--json", json.dumps(payload),
        "--profile", PROFILE,
    ]
    result = subprocess.run(cmd, capture_output=True, text=True)
    if result.returncode != 0:
        print(f"ERROR: {result.stderr}")
        return None
    resp = json.loads(result.stdout)
    status = resp.get("status", {}).get("state", "UNKNOWN")
    if status == "FAILED":
        error = resp.get("status", {}).get("error", {})
        print(f"SQL FAILED: {error.get('message', 'Unknown error')}")
        print(f"  SQL (first 200 chars): {sql[:200]}")
        return None
    if status == "SUCCEEDED":
        return resp
    # If PENDING/RUNNING, poll
    stmt_id = resp.get("statement_id")
    if stmt_id and wait:
        for _ in range(30):
            time.sleep(2)
            poll_cmd = [
                "databricks", "api", "get",
                f"/api/2.0/sql/statements/{stmt_id}",
                "--profile", PROFILE,
            ]
            poll_result = subprocess.run(poll_cmd, capture_output=True, text=True)
            if poll_result.returncode == 0:
                poll_resp = json.loads(poll_result.stdout)
                poll_status = poll_resp.get("status", {}).get("state")
                if poll_status == "SUCCEEDED":
                    return poll_resp
                elif poll_status == "FAILED":
                    print(f"SQL FAILED after poll: {poll_resp.get('status', {}).get('error', {})}")
                    return None
    return resp


def random_date(start_year=2024, end_year=2026):
    start = datetime(start_year, 1, 1)
    end = datetime(end_year, 12, 31)
    delta = (end - start).days
    return start + timedelta(days=random.randint(0, delta))


def random_dob():
    start = datetime(1940, 1, 1)
    end = datetime(2005, 12, 31)
    delta = (end - start).days
    return start + timedelta(days=random.randint(0, delta))


def random_phone():
    return f"({random.randint(200,999)}) {random.randint(200,999)}-{random.randint(1000,9999)}"


def random_email(first, last):
    domains = ["gmail.com", "yahoo.com", "outlook.com", "email.com", "protonmail.com"]
    return f"{first.lower()}.{last.lower()}{random.randint(1,99)}@{random.choice(domains)}"


def random_address():
    num = random.randint(100, 9999)
    street = random.choice(STREETS)
    city, state, zip_prefix = random.choice(CITIES)
    zipcode = f"{zip_prefix}{random.randint(10,99)}"
    return f"{num} {street}, {city}, {state} {zipcode}"


# --- Generate Data ---

def generate_providers(n=50):
    providers = []
    for _ in range(n):
        pid = str(uuid.uuid4())
        first = random.choice(FIRST_NAMES)
        last = random.choice(LAST_NAMES)
        name = f"Dr. {first} {last}"
        spec = random.choice(SPECIALTIES)
        npi = str(random.randint(1000000000, 9999999999))
        lic = f"MD-{random.randint(100000, 999999)}"
        email = f"{first.lower()}.{last.lower()}@hospital.org"
        phone = random_phone()
        dept = random.choice(DEPARTMENTS)
        active = random.choice([True, True, True, True, False])  # 80% active
        providers.append((pid, name, spec, npi, lic, email, phone, dept, active))
    return providers


def generate_patients(n=500):
    patients = []
    for _ in range(n):
        pid = str(uuid.uuid4())
        first = random.choice(FIRST_NAMES)
        last = random.choice(LAST_NAMES)
        name = f"{first} {last}"
        dob = random_dob().strftime("%Y-%m-%d")
        gender = random.choice(GENDERS)
        mrn = f"MRN-{random.randint(10000, 99999)}"
        ssn_last4 = random.randint(1000, 9999)
        ssn = f"XXX-XX-{ssn_last4}"
        address = random_address()
        phone = random_phone()
        email = random_email(first, last)
        ins_prefix = random.choice(INSURANCE_PREFIXES)
        insurance_id = f"{ins_prefix}-{random.randint(100000000, 999999999)}"
        blood = random.choice(BLOOD_TYPES)
        ec_first = random.choice(FIRST_NAMES)
        ec_last = random.choice(LAST_NAMES)
        emergency = f"{ec_first} {ec_last} - {random_phone()}"
        active = random.choice([True, True, True, True, False])
        patients.append((
            pid, name, dob, gender, mrn, ssn, address, phone, email,
            insurance_id, blood, emergency, active
        ))
    return patients


def generate_encounters(n=2000, patient_ids=None, provider_ids=None):
    encounters = []
    for _ in range(n):
        eid = str(uuid.uuid4())
        pat_id = random.choice(patient_ids)
        prov_id = random.choice(provider_ids)
        enc_date = random_date().strftime("%Y-%m-%d")
        enc_type = random.choice(ENCOUNTER_TYPES)
        status = random.choices(ENCOUNTER_STATUSES, weights=[70, 20, 10])[0]
        facility = random.choice(FACILITIES)
        notes = random.choice(ENCOUNTER_NOTES)
        encounters.append((eid, pat_id, prov_id, enc_date, enc_type, status, facility, notes))
    return encounters


def generate_diagnoses(n=3000, encounter_ids=None):
    diagnoses = []
    for _ in range(n):
        did = str(uuid.uuid4())
        enc_id = random.choice(encounter_ids)
        code, desc = random.choice(ICD10_CODES)
        severity = random.choices(SEVERITIES, weights=[40, 35, 20, 5])[0]
        diag_date = random_date().strftime("%Y-%m-%d")
        diagnoses.append((did, enc_id, code, desc, severity, diag_date))
    return diagnoses


def generate_medications(n=1500, encounter_ids=None):
    meds = []
    for _ in range(n):
        mid = str(uuid.uuid4())
        enc_id = random.choice(encounter_ids)
        med_name, dosage, route = random.choice(MEDICATIONS)
        freq = random.choice(FREQUENCIES)
        start = random_date()
        start_str = start.strftime("%Y-%m-%d")
        # 70% have an end date
        if random.random() < 0.7:
            end = start + timedelta(days=random.randint(7, 365))
            end_str = end.strftime("%Y-%m-%d")
        else:
            end_str = None
        meds.append((mid, enc_id, med_name, dosage, freq, route, start_str, end_str))
    return meds


def build_insert_batches(table, columns, rows, batch_size=50):
    """Build INSERT statements in batches."""
    stmts = []
    for i in range(0, len(rows), batch_size):
        batch = rows[i:i + batch_size]
        values_list = []
        for row in batch:
            vals = []
            for v in row:
                if v is None:
                    vals.append("NULL")
                elif isinstance(v, bool):
                    vals.append("true" if v else "false")
                else:
                    vals.append(f"'{sql_escape(str(v))}'")
            values_list.append(f"({', '.join(vals)})")
        col_str = ", ".join(columns)
        vals_str = ",\n".join(values_list)
        stmt = f"INSERT INTO {FQN}.{table} ({col_str}) VALUES\n{vals_str}"
        stmts.append(stmt)
    return stmts


def main():
    print("=" * 60)
    print("LOGOS Healthcare Data Generator")
    print("=" * 60)

    # Step 1: Create tables
    print("\n[1/6] Creating tables...")

    tables_sql = [
        f"""CREATE TABLE IF NOT EXISTS {FQN}.providers (
            provider_id STRING NOT NULL,
            full_name STRING,
            specialty STRING,
            npi STRING,
            license_number STRING,
            email STRING,
            phone STRING,
            department STRING,
            active BOOLEAN
        ) USING DELTA""",

        f"""CREATE TABLE IF NOT EXISTS {FQN}.patients (
            patient_id STRING NOT NULL,
            full_name STRING,
            date_of_birth DATE,
            gender STRING,
            mrn STRING,
            ssn STRING,
            address STRING,
            phone STRING,
            email STRING,
            insurance_id STRING,
            blood_type STRING,
            emergency_contact STRING,
            active BOOLEAN
        ) USING DELTA""",

        f"""CREATE TABLE IF NOT EXISTS {FQN}.encounters (
            encounter_id STRING NOT NULL,
            patient_id STRING,
            provider_id STRING,
            encounter_date DATE,
            encounter_type STRING,
            status STRING,
            facility STRING,
            notes STRING
        ) USING DELTA""",

        f"""CREATE TABLE IF NOT EXISTS {FQN}.diagnoses (
            diagnosis_id STRING NOT NULL,
            encounter_id STRING,
            diagnosis_code STRING,
            description STRING,
            severity STRING,
            diagnosis_date DATE
        ) USING DELTA""",

        f"""CREATE TABLE IF NOT EXISTS {FQN}.medications (
            medication_id STRING NOT NULL,
            encounter_id STRING,
            name STRING,
            dosage STRING,
            frequency STRING,
            route STRING,
            start_date DATE,
            end_date DATE
        ) USING DELTA""",
    ]

    for sql in tables_sql:
        table_name = sql.split(f"{FQN}.")[1].split(" ")[0]
        print(f"  Creating {table_name}...")
        result = exec_sql(sql)
        if result is None:
            print(f"  FAILED to create {table_name}. Aborting.")
            sys.exit(1)
        print(f"  {table_name} created.")

    # Step 2: Generate data
    print("\n[2/6] Generating providers (50 rows)...")
    providers = generate_providers(50)
    provider_ids = [p[0] for p in providers]

    print("[3/6] Generating patients (500 rows)...")
    patients = generate_patients(500)
    patient_ids = [p[0] for p in patients]

    print("[4/6] Generating encounters (2000 rows)...")
    encounters = generate_encounters(2000, patient_ids, provider_ids)
    encounter_ids = [e[0] for e in encounters]

    print("[5/6] Generating diagnoses (3000 rows)...")
    diagnoses = generate_diagnoses(3000, encounter_ids)

    print("[6/6] Generating medications (1500 rows)...")
    medications = generate_medications(1500, encounter_ids)

    # Step 3: Insert data
    print("\n--- Inserting data ---")

    # Providers (50 rows, 1 batch)
    print("\nInserting providers...")
    provider_cols = ["provider_id", "full_name", "specialty", "npi", "license_number",
                     "email", "phone", "department", "active"]
    for i, stmt in enumerate(build_insert_batches("providers", provider_cols, providers, 50)):
        result = exec_sql(stmt)
        if result is None:
            print("  FAILED inserting providers batch")
        else:
            print(f"  Providers batch {i+1} inserted.")

    # Patients (500 rows, 10 batches of 50)
    print("\nInserting patients...")
    patient_cols = ["patient_id", "full_name", "date_of_birth", "gender", "mrn", "ssn",
                    "address", "phone", "email", "insurance_id", "blood_type",
                    "emergency_contact", "active"]
    batches = build_insert_batches("patients", patient_cols, patients, 50)
    for i, stmt in enumerate(batches):
        result = exec_sql(stmt)
        if result is None:
            print(f"  FAILED inserting patients batch {i+1}")
        else:
            print(f"  Patients batch {i+1}/{len(batches)} inserted.")

    # Encounters (2000 rows, 40 batches of 50)
    print("\nInserting encounters...")
    encounter_cols = ["encounter_id", "patient_id", "provider_id", "encounter_date",
                      "encounter_type", "status", "facility", "notes"]
    batches = build_insert_batches("encounters", encounter_cols, encounters, 50)
    for i, stmt in enumerate(batches):
        result = exec_sql(stmt)
        if result is None:
            print(f"  FAILED inserting encounters batch {i+1}")
        else:
            if (i + 1) % 10 == 0 or i == len(batches) - 1:
                print(f"  Encounters batch {i+1}/{len(batches)} inserted.")

    # Diagnoses (3000 rows, 60 batches of 50)
    print("\nInserting diagnoses...")
    diagnosis_cols = ["diagnosis_id", "encounter_id", "diagnosis_code", "description",
                      "severity", "diagnosis_date"]
    batches = build_insert_batches("diagnoses", diagnosis_cols, diagnoses, 50)
    for i, stmt in enumerate(batches):
        result = exec_sql(stmt)
        if result is None:
            print(f"  FAILED inserting diagnoses batch {i+1}")
        else:
            if (i + 1) % 10 == 0 or i == len(batches) - 1:
                print(f"  Diagnoses batch {i+1}/{len(batches)} inserted.")

    # Medications (1500 rows, 30 batches of 50)
    print("\nInserting medications...")
    medication_cols = ["medication_id", "encounter_id", "name", "dosage", "frequency",
                       "route", "start_date", "end_date"]
    batches = build_insert_batches("medications", medication_cols, medications, 50)
    for i, stmt in enumerate(batches):
        result = exec_sql(stmt)
        if result is None:
            print(f"  FAILED inserting medications batch {i+1}")
        else:
            if (i + 1) % 10 == 0 or i == len(batches) - 1:
                print(f"  Medications batch {i+1}/{len(batches)} inserted.")

    print("\n" + "=" * 60)
    print("Data generation complete!")
    print(f"  Providers:   50 rows  -> {FQN}.providers")
    print(f"  Patients:    500 rows -> {FQN}.patients")
    print(f"  Encounters:  2000 rows -> {FQN}.encounters")
    print(f"  Diagnoses:   3000 rows -> {FQN}.diagnoses")
    print(f"  Medications: 1500 rows -> {FQN}.medications")
    print("=" * 60)


if __name__ == "__main__":
    main()
