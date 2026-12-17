package database

import (
	"database/sql"
	"log"
)

func CreateTables(database *sql.DB) {
	schema := `
DROP TABLE IF EXISTS dream_costs;
DROP TABLE IF EXISTS home_prices;
DROP TABLE IF EXISTS rents;
DROP TABLE IF EXISTS salaries;
DROP TABLE IF EXISTS states;

CREATE TABLE IF NOT EXISTS states (
    code TEXT NOT NULL PRIMARY KEY,
	name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS salaries (
    id INTEGER PRIMARY KEY,
    state_code INTEGER NOT NULL REFERENCES states(code),
    occ_code TEXT NOT NULL,
    occ_title TEXT NOT NULL,
    o_group TEXT,
    tot_emp REAL, 
    h_mean REAL,
    a_mean REAL, 
    a_pct10 REAL,
    a_pct25 REAL,
    a_median REAL,
    a_pct75 REAL,
    a_pct90 REAL,
    h_median REAL
);

CREATE TABLE IF NOT EXISTS rents (
    id        INTEGER PRIMARY KEY,
    state_code  INTEGER NOT NULL REFERENCES states(code),
    metro     TEXT NOT NULL,
    period    TEXT,
    value     REAL,
    preceding REAL,
    year_ago  REAL
);

CREATE TABLE IF NOT EXISTS home_prices (
    id         INTEGER PRIMARY KEY,
    state_code   INTEGER NOT NULL REFERENCES states(code),
    hpi_type   TEXT,
    hpi_flavor TEXT,
    level      TEXT,
    place_name TEXT NOT NULL,
    place_id   TEXT,
    yr         INTEGER,
    period     INTEGER,
    index_nsa  REAL,
    index_sa   REAL
);

CREATE TABLE IF NOT EXISTS dream_costs (
    id         INTEGER PRIMARY KEY,
    state_code   INTEGER NOT NULL REFERENCES states(code),
    cost       REAL
);

UPDATE salaries SET tot_emp  = NULL WHERE typeof(tot_emp)  = 'text';
UPDATE salaries SET h_mean   = NULL WHERE typeof(h_mean)   = 'text';
UPDATE salaries SET h_median = NULL WHERE typeof(h_median) = 'text';
UPDATE salaries SET a_mean   = NULL WHERE typeof(a_mean)   = 'text';
UPDATE salaries SET a_pct10  = NULL WHERE typeof(a_pct10)  = 'text';
UPDATE salaries SET a_pct25  = NULL WHERE typeof(a_pct25)  = 'text';
UPDATE salaries SET a_median = NULL WHERE typeof(a_median) = 'text';
UPDATE salaries SET a_pct75  = NULL WHERE typeof(a_pct75)  = 'text';
UPDATE salaries SET a_pct90  = NULL WHERE typeof(a_pct90)  = 'text';
`
	if _, err := database.Exec(schema); err != nil {
		log.Fatal(err)
	}
}
