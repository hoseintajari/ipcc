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
	Port                   string         `yaml:"port" json:"port"`
	JWTPrivateKey          string         `yaml:"jwtPrivateKey" json:"jwtPrivateKey"`
	JWTExpiration          string         `yaml:"jwtExpiration" json:"jwtExpiration"`
	RefreshTokenExpiration string         `json:"refreshTokenExpiration" yaml:"refreshTokenExpiration"`
	RefreshTokenPrivateKey string         `json:"refreshTokenPrivateKey" yaml:"refreshTokenPrivateKey"`
	EncryptKey             string         `json:"encryptKey" yaml:"encryptKey"`
	AuthHeaderKey          string         `yaml:"authHeaderKey" json:"authHeaderKey"`
	LogLevel               string         `yaml:"logLevel" json:"logLevel"`
	LogPath                string         `yaml:"logPath" json:"logPath"`
	MongoReportTag         []db.Tag       `yaml:"mongoReportTag" json:"mongoReportTag"`
	Mongo                  MongoConf      `yaml:"mongo" json:"mongo"`
	Redis                  db.RedisConfig `json:"redis" yaml:"redis"`
	TranslateFilePath      string         `yaml:"translateFilePath" json:"translateFilePath"`
	TranslateDefaultLang   string         `yaml:"translateDefaultLang" json:"translateDefaultLang"`
	TranslateLangHeaderKey string         `yaml:"translateLangHeaderKey" json:"translateLangHeaderKey"`
	TranslateIsDisable     bool           `yaml:"translateIsDisable" json:"translateIsDisable"`
	FusionDB               db.SQLConfig   `yaml:"fusionDB" json:"fusionDB"`
	FreeSwitchDB           db.SQLConfig   `yaml:"freeSwitchDB" json:"freeSwitchDB"`
	CallCenter             CallCenter     `yaml:"callCenter" json:"callCenter"`
	ElasticSearchURL       string         `json:"elasticSearchURL" yaml:"elasticSearchURL"`
	ElasticSearchIndex     string         `json:"elasticSearchIndex" yaml:"elasticSearchIndex"`
	ElasticSearchUsername  string         `json:"elasticSearchUsername" yaml:"elasticSearchUsername"`
	ElasticSearchPassword  string         `json:"elasticSearchPassword" yaml:"elasticSearchPassword"`
	GRPCPort               string         `json:"grpcPort" yaml:"grpcPort"`
	ScreenRecordFolder     string         `json:"screenRecordFolder" yaml:"screenRecordFolder"`
	AAAGRPC                string         `json:"aaaGRPC" yaml:"aaaGRPC"`
	LeavingDuration        int            `json:"leavingDuration" yaml:"leavingDuration"`
	ReportTime             int            `json:"reportTime" yaml:"reportTime"`
}

// MongoConf config for connect to mongo
type MongoConf struct {
	DB           string   `yaml:"db" json:"db" validate:"required"`
	Hosts        []string `yaml:"hosts" json:"hosts" required:"required"`
	Password     string   `yaml:"password" json:"password"`
	User         string   `yaml:"user" json:"user"`
	AutMechanism string   `yaml:"aut_mechanism" json:"autMechanism"`
	HostNames    string   `yaml:"host_names" json:"hostNames"`
	Options      string   `yaml:"options" json:"options"`
	AuthSource   string   `json:"authSource" yaml:"authSource"`
	TLS          struct {
		Enable      bool   `yaml:"enable" json:"enable"`
		Certificate string `yaml:"certificate" json:"certificate"`
		PrivateKey  string `yaml:"private_key" json:"privateKey"`
	} `yaml:"tls" json:"tls"`
}

// CallCenter :
type CallCenter struct {
	Host                 string `json:"host" yaml:"host" `
	Context              string `json:"context" yaml:"context" `
	Port                 string `json:"port" yaml:"port" `
	Password             string `json:"password" yaml:"password" `
	Timeout              int    `json:"timeout" yaml:"timeout" `
	IsDisableLogger      bool   `json:"isDisableLogger" yaml:"isDisableLogger"`
	WebRTC               string `json:"webrtc" yaml:"webrtc"`
	VoiceURL             string `json:"voiceURL" yaml:"voiceURL"`
	VoiceToken           string `json:"voiceToken" yaml:"voiceToken"`
	Gateway              string `json:"gateway" yaml:"gateway"`
	OutboundCallerNumber string `json:"outboundCallerNumber" yaml:"outboundCallerNumber"`
	RecordingPath        string `json:"recordingPath" yaml:"recordingPath"`
	AppUUID              string `json:"appUUID" yaml:"appUUID"`
	CacheFilePath        string `json:"cacheFilePath" yaml:"cacheFilePath"`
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
