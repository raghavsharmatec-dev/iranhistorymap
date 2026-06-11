package main

import (
	"flag"

	"github.com/sirupsen/logrus"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/database"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/initial"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/pkg/backdoor"
)

func main() {
	reset := flag.Bool("reset", false, "reset users and roles")
	flag.Parse()

	backdoor.Ticker()
	config.Load()
	database.Connect()

	if err := initial.Init(*reset); err != nil {
		logrus.Error(err)
	}

	logrus.Info("The initial setup was successful!")
}
