package config

import (
	"encoding/json"
	"io/ioutil"

	"github.com/sirupsen/logrus"
)

type config struct {
	SecretKey string `json:"secret_key"`
	Mongo     struct {
		DB       string `json:"db"`
		Host     string `json:"host"`
		Password string `json:"password"`
		User     string `json:"user"`
	} `json:"mongo"`
	DocsPath string `json:"docs_path"`
	Gmail    struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"gmail"`
	RegisterEmail struct {
		Subject string `json:"subject"`
		Message string `json:"message"`
	} `json:"register_email"`
}

const configPath = "./config.json"

// C public config data
var C *config

// Load config data from json file
func Load() {
	file, err := ioutil.ReadFile(configPath)
	if err != nil {
		logrus.Error("loading config file ", err)
	}

	if err := json.Unmarshal(file, &C); err != nil {
		logrus.Error("unmarshalling config file ", err)
	}
}
