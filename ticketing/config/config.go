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
	onceTime        sync.Once
	onceTimeJira    sync.Once
	configValue     *config
	jiraConfigValue *jiraConfig
)

// Get return config
func Get() *config {

	onceTime.Do(func() {
		configValue = initConfig()
	})

	return configValue
}

// GetJira return jira config
func GetJira() *jiraConfig {
	onceTimeJira.Do(func() {
		jiraConfigValue = initJiraConfig()
	})

	return jiraConfigValue
}

// jiraConfig : JiraConfig
type jiraConfig struct {
	Username                 string                 `json:"username" yaml:"username"`
	Password                 string                 `json:"password" yaml:"password"`
	ProjectKey               string                 `json:"projectKey" yaml:"projectKey"`
	JiraBaseURL              string                 `json:"jiraBaseUrl" yaml:"jiraBaseUrl"`
	JiraSearchAPI            string                 `json:"jiraSearchApi" yaml:"jiraSearchApi"`
	JiraFindIssueAPI         string                 `json:"jiraFindIssueApi" yaml:"jiraFindIssueApi"`
	CreateTicketAPI          string                 `json:"createTicketApi" yaml:"createTicketApi"`
	MySelfAPI                string                 `json:"mySelfAPI" yaml:"mySelfAPI"`
	GetProjectInfoAPI        string                 `json:"getProjectInfoApi" yaml:"getProjectInfoApi"`
	JiraPriorityAPI          string                 `json:"jiraPriorityApi" yaml:"jiraPriorityApi"`
	JiraSLAAPI               string                 `json:"jiraSLAApi" yaml:"jiraSLAApi"`
	SlowRequestThreshold     int64                  `json:"slowRequestThreshold" yaml:"slowRequestThreshold"` //milliseconds
	JiraRest                 map[string]string      `json:"jiraRest" yaml:"jiraRest"`
	CustomFields             []LoadCustomField      `json:"loadCustomFields" yaml:"loadCustomFields"`
	CreateTicketBody         map[string]interface{} `json:"createTicketBody" yaml:"createTicketBody"`
	MaxTicketExportGoroutine int                    `json:"maxTicketExportCount" yaml:"maxTicketExportCount"`
	MaxTicketSearchCount     int                    `json:"MaxTicketSearchCount" yaml:"MaxTicketSearchCount"`
	Calendars                []Calendar             `json:"calendars" yaml:"calendars"`
}

// Calendar : Calendar
type Calendar struct {
	Name    string    `yaml:"name" json:"name"`
	ID      int       `yaml:"id" json:"id"`
	WorkDay []WorkDay `yaml:"workDay" json:"workDay"`
}

// WorkDay : WorkDay
type WorkDay struct {
	Day   string `yaml:"day" json:"day"`
	Start string `yaml:"start" json:"start"`
	End   string `yaml:"end" 	json:"end"`
}

// LoadCustomField : LoadCustomField
type LoadCustomField struct {
	Title     string      `json:"title" yaml:"title"`
	Field     string      `json:"field" yaml:"field"`
	Type      string      `json:"type" yaml:"type"`
	Operation string      `json:"operation" yaml:"operation"`
	MapValue  interface{} `json:"map_value" yaml:"map_value"`
}

// config ..
type config struct {
	Port                   string         `yaml:"port"`
	JWTPrivateKey          string         `json:"jwtPrivateKey" yaml:"jwtPrivateKey"`
	JWTExpiration          string         `json:"jwtExpiration" yaml:"jwtExpiration"`
	RefreshTokenExpiration string         `json:"refreshTokenExpiration" yaml:"refreshTokenExpiration"`
	RefreshTokenPrivateKey string         `json:"refreshTokenPrivateKey" yaml:"refreshTokenPrivateKey"`
	EncryptKey             string         `json:"encryptKey" yaml:"encryptKey"`
	AuthHeaderKey          string         `json:"authHeaderKey" yaml:"authHeaderKey"`
	LogLevel               string         `json:"logLevel" yaml:"logLevel"`
	LogPath                string         `json:"logPath" yaml:"logPath"`
	MongoReportTag         []db.Tag       `json:"mongoReportTag" yaml:"mongoReportTag"`
	Mongo                  MongoConf      `json:"mongo" yaml:"mongo"`
	Redis                  db.RedisConfig `json:"redis" yaml:"redis"`
	TranslateFilePath      string         `json:"translateFilePath" yaml:"translateFilePath"`
	TranslateDefaultLang   string         `json:"translateDefaultLang" yaml:"translateDefaultLang"`
	TranslateLangHeaderKey string         `json:"translateLangHeaderKey" yaml:"translateLangHeaderKey"`
	TranslateIsDisable     bool           `json:"translateIsDisable" yaml:"translateIsDisable"`
	UploadPath             string         `json:"uploadPath" yaml:"uploadPath"`
	UploadFileFormat       []string       `json:"uploadFileFormat" yaml:"uploadFileFormat"`
	MaxUploadFileSize      int            `json:"maxUploadFileSize" yaml:"maxUploadFileSize"`
	BaseAddress            string         `json:"baseAddress" yaml:"baseAddress"`
	ElasticSearchURL       string         `json:"elasticSearchURL" yaml:"elasticSearchURL"`
	ElasticSearchIndex     string         `json:"elasticSearchIndex" yaml:"elasticSearchIndex"`
	ElasticSearchUsername  string         `json:"elasticSearchUsername" yaml:"elasticSearchUsername"`
	ElasticSearchPassword  string         `json:"elasticSearchPassword" yaml:"elasticSearchPassword"`
}

// MongoConf config for connect to mongo
type MongoConf struct {
	DB           string   `json:"db" yaml:"db" validate:"required"`
	Hosts        []string `json:"hosts" yaml:"hosts" required:"required"`
	Password     string   `json:"password" yaml:"password"`
	User         string   `json:"user" yaml:"user"`
	AutMechanism string   `json:"aut_mechanism" yaml:"aut_mechanism"`
	HostNames    string   `json:"host_names" yaml:"host_names"`
	Options      string   `json:"options" yaml:"options"`
	AuthSource   string   `json:"authSource" yaml:"authSource"`
	TLS          struct {
		Enable      bool   `json:"enable" yaml:"enable"`
		Certificate string `json:"certificate" yaml:"certificate"`
		PrivateKey  string `json:"private_key" yaml:"private_key"`
	} `json:"tls" yaml:"tls"`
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

func initJiraConfig() *jiraConfig {
	config := new(jiraConfig)

	err := readFileAndUnmarshal("./config/jiraConfig.json", config)

	if err != nil && os.IsNotExist(err) {
		err = readFileAndUnmarshal("./config/jiraConfig.yaml", config)

	}
	if err != nil && os.IsNotExist(err) {
		err = readFileAndUnmarshal("./config/jiraConfig.yml", config)

	}

	if err != nil {
		panic("unable to read config file : " + err.Error())
	}

	return config
}
