package main

import (
	"github.com/val-async/golang-cli-app/internal/repository"

	"github.com/val-async/golang-cli-app/internal/app"

	_ "github.com/ncruces/go-sqlite3/driver"
)

func main() {
	todoRepo := repository.InitDB()
	defer todoRepo.DB.Close()
	todoRepo.CreateTable()
	app.App(&todoRepo)
}

// add color
//  fatih/color
