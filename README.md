# Real Data Project
**Author:** Jack Joaquin  
A Go program with a Fyne GUI. It reads four Excel spreadsheets (BLS salary data, metro rent, home price index, and American dream costs), loads them into a
SQLite database, and lets you explore the data in three tabs.
Every table is foreign-keyed to a `states` table.

## How to use the program
### Requirements
- Go and GoLand (or any other compatible IDE)
- Fyne: `go get fyne.io/fyne/v2@latest` (Fyne may need a C compilier)
- A SQLite driver for Go (`github.com/mattn/go-sqlite3`)
- The Excel reader: `go get github.com/xuro/excelize/v2`
- Optional: DB Browser for SQLite to look at the results

### Setup
1. Make sure the following spreadsheets are in `data\`, inside the program's working directory:
   - `BLSsalaryData2025.xlsx`
   - `RentPer10SquareFt2026.xlsx`
   - `homepriceindex.xlsx`
   - `AmericanDreamCost.xlsx`
2. Run `main.go` (or `go run .` in terminal)
3. On start up, the program drops and rebuilds every table, loads the spreadsheets, 
and prints how many rows went into each table and how many were skipped.
4. The GUI window opens when loading has completed.
5. The program creates `database.db` in the working directory. Open it in DB Browser to look at the tables.
**Make sure to close it before running the program again** (although `DROP TABLE` should fix that if forgotten)

The program drops and recreates all tables each time it runs, so you can re-run it safely even if you forget to close the database.

### My three tabs
**Find Tech Jobs by Salary**
1. Choose a state
2. Type the salary you want as a plain number, such as `100000`. This will be the median pay you are searching for in jobs.
3. Click the 'Find Jobs' button. The list shows every tech occupation in that state whose median salary is at least that amount.
4. Click a job to see the number of jobs of that type in the state, the entry-level salary (10th percentile), the salary after about 2 years (25th percentile), 
the median salary (in green), the very senior salary (75th percentile), and the top earners' salary (90th percentile).

**Years to the American Dream**

1. Choose a state and a tech job.
2. Click Calculate years to the American Dream.
3. The program works out how many years of work it takes to earn the state's American Dream cost, assuming 2 years at the entry-level salary, 
7 years at the 25th percentile, 11 years at the median, and every remaining year at the 75th percentile. The result is rounded up to whole years.
4. The result's background color shows how it compares with a normal working life: green (38 years or less), blue (up to 43), yellow (up to 45), and orange (more than 45).

**Career Pay Ladder**
1. Choose a state. The list fills with every job title in that state.
2. Optionally type part of a job title (for example 'Nurse') to narrow the list.
3. Each row shows the job's title and its median.
4. Click a job to see five bars (entry level, 2 years, median, very senior, top earners), the median salary, the gap, the ratio, and the pay growth from entry level to the median

### Decisions I made
- Other tables point to `states(code)` (such as `MA`) rather than `states(id)` (integer id). I just thought it made the spreadsheet easier to read.
- The `states` table is built from the salary spreadsheet. The program takes each state's name (column B) and code (column D) from the salary file.
Guam and the Virgin Islands are skipped.
- The `AmericanDreamCost.xlsx` has text like `$7.86M`. The program removes the `$` and `M` and multiplies by 1,000,000, so costs are stored in dollars
like salaries. Two names are matched by hand (`Wasington, DC` to `District of Columbia`, and `Nation wide` to `Nationwide`)
- Renamed `BLSsalaryDara2025.xlsx` to `BLSsalaryData2025.xlsx`; there was a typo in the original (Dara and Data)
- For easy re-running, the tables are dropped and recreated at startup, so repeated runs don't hit the 'UNIQUE' constraint
- In `RentPer10SquareFt2026.xlsx`, the state code is the text after the last comma in the metro name. Metros that span two states (for example: `St. Louis, MO-IL`)
get one row per state.
- BLS uses `*`, `**`, and `#` instead of numebrs. After loading, any text left in a number columned is converted to NULL. The thousands-separator commas are removed
before loading.

### Oddities
- The salary file includes Guam and the Virgin Islands, which aren't in the states table
- Placeholder characters (`*`, `**`, `#`) appear in numeric salary columns, along with thousands-separator commas
- Some names end in `(MSAD)` in `homepriceindex.xlsx`, which has to be removed before the state code can be read
- `RentPer10SquareFt2026.xlsx` has four metros that span two states, so 928 rent rows became 932.
- `AmericanDreamCost.xlsx` writes costs as text, uses different names for DC and the nation, has no Puerto Rico,
and gives the nation a rank of 0

### What I didn't complete
- I did not embed the database with go:embed
- Jobs that have a hidden or incomplete 90th percentile cannot show a gap or ratio