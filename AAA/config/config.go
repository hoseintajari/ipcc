package config

import (
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"encoding/json"
	"os"
	"strings"
	"sync"

	"gopkg.in/yaml.v2"
)

var (
	onceTime    sync.Once
	configValue *config
)

// Get return config
func Get() *config {

	onceTime.Do(func() {
		configValue = initConfig()
	})

	return configValue
}

// config ..
type config struct {
	Port                   string         `json:"port" yaml:"port"`
	JWTPrivateKey          string         `json:"jwtPrivateKey" yaml:"jwtPrivateKey"`
	JWTExpiration          string         `json:"jwtExpiration" yaml:"jwtExpiration"`
	RefreshTokenExpiration string         `json:"refreshTokenExpiration" yaml:"refreshTokenExpiration"`
	RefreshTokenPrivateKey string         `json:"refreshTokenPrivateKey" yaml:"refreshTokenPrivateKey"`
	EncryptKey             string         `json:"encryptKey" yaml:"encryptKey"`
	AuthHeaderKey          string         `json:"authHeaderKey" yaml:"authHeaderKey"`
	LogLevel               string         `json:"logLevel" yaml:"logLevel"`
	LogPath                string         `json:"logPath" yaml:"logPath"`
	AdminUsers             []AdminUser    `json:"adminUsers" yaml:"adminUsers"`
	MongoReportTag         []db.Tag       `json:"mongoReportTag" yaml:"mongoReportTag"`
	Redis                  db.RedisConfig `json:"redis" yaml:"redis"`
	Mongo                  MongoConf      `json:"mongo" yaml:"mongo"`
	TranslateFilePath      string         `json:"translateFilePath" yaml:"translateFilePath"`
	TranslateDefaultLang   string         `json:"translateDefaultLang" yaml:"translateDefaultLang"`
	TranslateLangHeaderKey string         `json:"translateLangHeaderKey" yaml:"translateLangHeaderKey"`
	TranslateIsDisable     bool           `json:"translateIsDisable" yaml:"translateIsDisable"`
	ElasticSearchURL       string         `json:"elasticSearchURL" yaml:"elasticSearchURL"`
	ElasticSearchIndex     string         `json:"elasticSearchIndex" yaml:"elasticSearchIndex"`
	ElasticSearchUsername  string         `json:"elasticSearchUsername" yaml:"elasticSearchUsername"`
	ElasticSearchPassword  string         `json:"elasticSearchPassword" yaml:"elasticSearchPassword"`
	ContactCenterGRPC      string         `json:"contactCenterGRPC" yaml:"contactCenterGRPC"`
	GRPCPort               string         `json:"grpcPort" yaml:"grpcPort"`
	CheckUserIsLoggedIn    bool           `json:"checkUserIsLoggedIn" yaml:"checkUserIsLoggedIn"`
}

// MongoConf config for connect to mongo
type MongoConf struct {
	DB           string   `json:"db" validate:"required" yaml:"db"`
	Hosts        []string `json:"hosts" required:"required" yaml:"hosts"`
	Password     string   `json:"password" yaml:"password" `
	User         string   `json:"user" yaml:"user"`
	AutMechanism string   `json:"aut_mechanism" yaml:"aut_mechanism"`
	HostNames    string   `json:"host_names" yaml:"host_names"`
	AuthSource   string   `json:"authSource" yaml:"authSource"`
	Options      string   `json:"options" yaml:"options"`
	TLS          struct {
		Enable      bool   `json:"enable" yaml:"enable"`
		Certificate string `json:"certificate" yaml:"certificate"`
		PrivateKey  string `json:"private_key" yaml:"private_key"`
	} `json:"tls" yaml:"tls"`
}

// AdminUser :
type AdminUser struct {
	FullName     string `json:"fullName" yaml:"fullName"`
	Password     string `json:"password" yaml:"password"`
	Email        string `json:"email" yaml:"email"`
	MobileNumber string `json:"mobileNumber" yaml:"mobileNumber"`
	IsAdmin      bool   `json:"isAdmin" yaml:"isAdmin"`
}

func initConfig() *config {
	config := new(config)

	err := readFileAndUnmarshal("./config/config.json", config)

	if err != nil && os.IsNotExist(err) {
		err = readFileAndUnmarshal("./config/config.yaml", config)
	}
	if err != nil && os.IsNotExist(err) {
		err = readFileAndUnmarshal("./config/config.yml", config)
	}

	if err != nil {
		panic("unable to read config file : " + err.Error())
	}

	return config
}

func readFileAndUnmarshal(file string, data interface{}) error {
	fileBytes, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	if strings.HasSuffix(file, ".json") {
		err = json.Unmarshal(fileBytes, data)
		if err != nil {
			return err
		}
	} else if strings.HasSuffix(file, ".yaml") || strings.HasSuffix(file, ".yml") {
		err = yaml.Unmarshal(fileBytes, data)
		if err != nil {
			return err
		}
	} else {
		return errors.NewErrorf("unsupported file format: %s", file)
	}

	return nil
}
