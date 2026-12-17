package main

import (
	"Project4-JackJoaquin/database"
	"Project4-JackJoaquin/gui"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db := database.OpenDataBase("database.db")
	defer db.Close()
	database.CreateTables(db)

	salaryPath := "data/BLSsalaryData2025.xlsx"
	valid := database.LoadStates(db, salaryPath)
	database.LoadSalaries(db, valid, salaryPath)
	database.LoadRents(db, valid, "data/RentPer10SquareFt2026.xlsx")
	database.LoadHomePrices(db, valid, "data/homepriceindex.xlsx")
	database.LoadDreamCosts(db, "data/AmericanDreamCost.xlsx")
	database.CleanPlaceholders(db)
	gui.Run(db)

	log.Println("loaded")
}
