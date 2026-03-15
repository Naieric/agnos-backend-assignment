-- hospitals
CREATE TABLE IF NOT EXISTS hospital (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL
);

-- staff
CREATE TABLE IF NOT EXISTS staff (
  id SERIAL PRIMARY KEY,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  hospital_id INTEGER NOT NULL REFERENCES hospital(id)
);

-- patient
CREATE TABLE IF NOT EXISTS patient (
  id SERIAL PRIMARY KEY,
  first_name TEXT NOT NULL,
  last_name TEXT NOT NULL,
  national_id TEXT,
  passport_id TEXT,
  date_of_birth DATE,
  phone_number TEXT,
  email TEXT,
  hospital_id INTEGER NOT NULL REFERENCES hospital(id)
);

-- simple index for search
CREATE INDEX IF NOT EXISTS idx_patient_national ON patient(national_id);
CREATE INDEX IF NOT EXISTS idx_patient_passport ON patient(passport_id);
CREATE INDEX IF NOT EXISTS idx_patient_name ON patient(LOWER(first_name), LOWER(last_name));
