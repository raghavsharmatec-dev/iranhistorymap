package main

import (
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/mongobackup"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/web"
)

func main() {
	config.Load()
	database.Connect()
	go mongobackup.Start(2, config.C.Mongo.DB)
	web.Start()
}
