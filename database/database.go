package database

import (
	"database/sql"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

func OpenDataBase(dbname string) *sql.DB {
	database, err := sql.Open("sqlite3", dbname)
	if err != nil {
		log.Fatal(err)
	}
	return database
}

func LoadStates(database *sql.DB, path string) map[string]bool {
	f, err := excelize.OpenFile(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	rows, err := f.Rows("state_M2025_dl")
	if err != nil {
		log.Fatal(err)
	}

	valid := map[string]bool{}
	insert := func(code, name string) {
		if _, err := database.Exec(`INSERT INTO states (code, name) VALUES (?, ?)`, code, name); err != nil {
			log.Fatal(err)
		}

		valid[code] = true
	}

	for i := 0; rows.Next(); i++ {
		if i == 0 { // header row
			continue
		}
		c, _ := rows.Columns()
		name, code := c[1], c[3]
		if valid[code] || code == "GU" || code == "VI" {
			continue
		}
		insert(code, name)
	}
	insert("US", "Nationwide")
	log.Println("states loaded:", len(valid))
	return valid
}

func LoadSalaries(database *sql.DB, valid map[string]bool, path string) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	rows, err := f.Rows("state_M2025_dl")
	if err != nil {
		log.Fatal(err)
	}

	tx, err := database.Begin()
	if err != nil {
		log.Fatal(err)
	}

	noCommas := strings.NewReplacer(",", "")
	count, skipped := 0, map[string]int{}
	for i := 0; rows.Next(); i++ {
		if i == 0 { // header row
			continue
		}
		c, _ := rows.Columns()
		for len(c) < 30 { // excelize drops trailing empty cells
			c = append(c, "")
		}
		code := c[3]
		if !valid[code] { // Guam, Virgin Islands
			skipped[code]++
			continue
		}
		_, err := tx.Exec(`INSERT INTO salaries
            (state_code, occ_code, occ_title, o_group, tot_emp, h_mean, h_median, a_mean, a_pct10, a_pct25, a_median, a_pct75, a_pct90)
            VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			code, c[8], c[9], c[10],
			noCommas.Replace(c[11]), noCommas.Replace(c[17]), noCommas.Replace(c[22]),
			noCommas.Replace(c[18]), noCommas.Replace(c[25]), noCommas.Replace(c[26]),
			noCommas.Replace(c[27]), noCommas.Replace(c[28]), noCommas.Replace(c[29]))
		if err != nil {
			log.Fatal(err)
		}
		count++
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	log.Println("salary rows loaded:", count, "skipped:", skipped)
}

func LoadRents(database *sql.DB, valid map[string]bool, path string) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	rows, err := f.Rows("RentPerSquareFootAug2026")
	if err != nil {
		log.Fatal(err)
	}

	tx, err := database.Begin()
	if err != nil {
		log.Fatal(err)
	}

	count, skipped := 0, 0
	for i := 0; rows.Next(); i++ {
		if i < 2 { // row 1 is a "U.S. Dollars" label, row 2 is the headers
			continue
		}
		c, _ := rows.Columns()
		for len(c) < 5 {
			c = append(c, "")
		}

		name := strings.TrimSpace(c[0])
		idx := strings.LastIndex(name, ", ")
		if idx < 0 {
			skipped++
			continue
		}
		for _, code := range strings.Split(name[idx+2:], "-") {
			if !valid[code] {
				skipped++
				continue
			}
			_, err := tx.Exec(`INSERT INTO rents
            	(state_code, metro, period, value, preceding, year_ago)
            	VALUES (?,?,?,?,?,?)`,
				code, name, strings.TrimSpace(c[1]), c[2], c[3], c[4])
			if err != nil {
				log.Fatal(err)
			}
			count++
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	log.Println("rent rows loaded:", count, "skipped:", skipped)
}

// matches ", MA" or ", PA-NJ", with an optional trailing " (MSAD)"
var stateRe = regexp.MustCompile(`,\s*([A-Z]{2}(?:-[A-Z]{2})*)(?:\s*\(MSAD\))?\s*$`)

func LoadHomePrices(database *sql.DB, valid map[string]bool, path string) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	rows, err := f.Rows("hpi_master")
	if err != nil {
		log.Fatal(err)
	}

	tx, err := database.Begin()
	if err != nil {
		log.Fatal(err)
	}

	count, skipped := 0, 0
	for rows.Next() {
		c, _ := rows.Columns()
		for len(c) < 10 {
			c = append(c, "")
		}
		if c[6] != "2026" { //only want 2026, skips header column
			continue
		}

		// work out which state(s) this row belongs to
		var codes []string
		switch c[3] { // level
		case "State", "Puerto Rico":
			codes = []string{c[5]} // place_id is the two-letter code
		case "USA or Census Division":
			if c[5] == "USA" {
				codes = []string{"US"} // the Nationwide row
			}
		case "MSA":
			if m := stateRe.FindStringSubmatch(c[4]); m != nil {
				codes = strings.Split(m[1], "-")
			}
		}
		if len(codes) == 0 { // the Census Divisions
			skipped++
			continue
		}

		for _, code := range codes { // multi-state metros get one row per state
			if !valid[code] {
				skipped++
				continue
			}

			_, err := tx.Exec(`INSERT INTO home_prices
                (state_code, hpi_type, hpi_flavor, level, place_name, place_id, yr, period, index_nsa, index_sa)
                VALUES (?,?,?,?,?,?,?,?,?,?)`,
				code, c[0], c[1], c[3], c[4], c[5], c[6], c[7], c[8], c[9])
			if err != nil {
				log.Fatal(err)
			}
			count++
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	log.Println("home price rows loaded:", count, "skipped:", skipped)
}

func LoadDreamCosts(database *sql.DB, path string) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	rows, err := f.Rows("Sheet1")
	if err != nil {
		log.Fatal(err)
	}

	// names in this file that differ from the states table
	nameFix := map[string]string{
		"Washington, DC": "District of Columbia",
		"Nation Wide":    "Nationwide",
	}

	tx, err := database.Begin()
	if err != nil {
		log.Fatal(err)
	}

	count, skipped := 0, 0
	for i := 0; rows.Next(); i++ {
		if i == 0 { // header row
			continue
		}
		c, _ := rows.Columns()
		if len(c) < 3 {
			c = append(c, "")
		}
		name := strings.TrimSpace(c[1])
		if fixed, ok := nameFix[name]; ok {
			name = fixed
		}

		var code string
		if err := tx.QueryRow(`SELECT code FROM states WHERE name = ?`, name).Scan(&code); err != nil {
			log.Println("no matching state for:", name)
			skipped++
			continue
		}

		// "$7.86M" -> 7.86 -> 7860000
		text := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(c[2]), "$"), "M")
		millions, err := strconv.ParseFloat(text, 64)
		if err != nil {
			log.Fatal("can't read cost for ", name, ": ", c[2])
		}

		if _, err := tx.Exec(`INSERT INTO dream_costs (state_code, cost) VALUES (?, ?)`,
			code, math.Round(millions*1_000_000)); err != nil {
			log.Fatal(err)
		}
		count++
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	log.Println("dream cost rows loaded:", count, "skipped:", skipped)
}

// CleanPlaceholders turns leftover text in the number columns (*, **, #, blanks) into NULL.
func CleanPlaceholders(database *sql.DB) {
	numberColumns := map[string][]string{
		"salaries":    {"tot_emp", "h_mean", "h_median", "a_mean", "a_pct10", "a_pct25", "a_median", "a_pct75", "a_pct90"},
		"rents":       {"value", "preceding", "year_ago"},
		"home_prices": {"index_nsa", "index_sa"},
	}
	for table, columns := range numberColumns {
		for _, column := range columns {
			_, err := database.Exec(`UPDATE ` + table + ` SET ` + column + ` = NULL WHERE typeof(` + column + `) = 'text'`)
			if err != nil {
				log.Fatal(err)
			}
		}
	}
}
