package database

import (
	"database/sql"
	"log"
)

type Job struct {
	Code, Title string
	Median      float64
}

// NullFloat64 is used because BLS leaves some figures blank, which are stored as NULL.
type JobDetail struct {
	Title                              string
	TotEmp, P10, P25, Median, P75, P90 sql.NullFloat64
}

type LadderJob struct {
	Code, Title      string
	P10, Median, P90 sql.NullFloat64
}

// StateNames returns every state name for the dropdowns (not the Nationwide row).
func StateNames(db *sql.DB) []string {
	rows, err := db.Query(`SELECT name FROM states WHERE code <> 'US' ORDER BY name`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var n string
		rows.Scan(&n)
		names = append(names, n)
	}
	return names
}

// TechJobs returns the 15-XXXX occupations in a state whose median pay is at least minSalary.
// A minSalary of 0 returns every tech job that has a median.
func TechJobs(db *sql.DB, state string, minSalary float64) []Job {
	rows, err := db.Query(`SELECT sa.occ_code, sa.occ_title, sa.a_median
		FROM salaries sa JOIN states s ON s.code = sa.state_code
		WHERE s.name = ?
		  AND sa.occ_code LIKE '15-%'
		  AND sa.occ_code <> '15-0000'   -- the total for the whole group, not a job
		  AND sa.a_median >= ?           -- NULL medians never match
		ORDER BY sa.occ_title`, state, minSalary)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		var j Job
		rows.Scan(&j.Code, &j.Title, &j.Median)
		jobs = append(jobs, j)
	}
	return jobs
}

func GetJobDetail(db *sql.DB, state, occCode string) JobDetail {
	var d JobDetail
	err := db.QueryRow(`SELECT sa.occ_title, sa.tot_emp, sa.a_pct10, sa.a_pct25,
			sa.a_median, sa.a_pct75, sa.a_pct90
		FROM salaries sa JOIN states s ON s.code = sa.state_code
		WHERE s.name = ? AND sa.occ_code = ?`, state, occCode).
		Scan(&d.Title, &d.TotEmp, &d.P10, &d.P25, &d.Median, &d.P75, &d.P90)
	if err != nil {
		log.Fatal(err)
	}
	return d
}

// DreamCost returns the American Dream cost in dollars. The second value is false
// when a state has no cost (Puerto Rico).
func DreamCost(db *sql.DB, state string) (float64, bool) {
	var cost float64
	err := db.QueryRow(`SELECT d.cost
		FROM dream_costs d JOIN states s ON s.code = d.state_code
		WHERE s.name = ?`, state).Scan(&cost)
	return cost, err == nil
}

// AllJobs returns every detailed occupation in a state, with the three pay figures
// the pay ladder list needs. 'detailed' skips the total and group rows like
// "All Occupations" and "Management Occupations", which are not job titles.
func AllJobs(db *sql.DB, state string) []LadderJob {
	rows, err := db.Query(`SELECT sa.occ_code, sa.occ_title, sa.a_pct10, sa.a_median, sa.a_pct90
		FROM salaries sa JOIN states s ON s.code = sa.state_code
		WHERE s.name = ? AND sa.o_group = 'detailed'
		ORDER BY sa.occ_title`, state)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var jobs []LadderJob
	for rows.Next() {
		var j LadderJob
		rows.Scan(&j.Code, &j.Title, &j.P10, &j.Median, &j.P90)
		jobs = append(jobs, j)
	}
	return jobs
}
