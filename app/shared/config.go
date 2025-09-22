package shared

import (
	"log"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	GrpcPort       int    `yaml:"grpc_port"`
	Env            string `yaml:"env"`
	BaseURL        string `yaml:"base_url"`
	FrontBaseURL   string `yaml:"front_base_url"`
	JwtSecret      string `yaml:"jwt_secret"`
	JwtExpire      int    `yaml:"jwt_expire"`
	JwtIssuer      string `yaml:"jwt_issuer"`
	TotpIssuer     string `yaml:"totp_issuer"`
	AdminEmail     string `yaml:"admin_email"`
	AdminUsername  string `yaml:"admin_username"`
	AdminName      string `yaml:"admin_name"`
	AdminBiography string `yaml:"admin_biography"`
	AdminPassword  string `yaml:"admin_password"`
	CryptSecret    string `yaml:"crypt_secret"`
	HashSalt       string `yaml:"hash_salt"`
	
	SMTP struct {
		From     string `yaml:"from"`
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Password string `yaml:"password"`
	} `yaml:"smtp"`

	Database struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Name     string `yaml:"name"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		SSLMode  string `yaml:"sslmode"`
	} `yaml:"database"`

	Redis struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
	} `yaml:"redis"`

	AllowMethods []string `yaml:"allow_methods"`
	AllowHeaders []string `yaml:"allow_headers"`
	AllowOrigins []string `yaml:"allow_origins"`
	Payments     struct {
		Providers struct {
			Iyzico struct {
				APIKey     string `yaml:"api_key"`
				SecretKey  string `yaml:"secret_key"`
				Production bool   `yaml:"production"`
			} `yaml:"iyzico"`
			Paypal struct {
				ClientID   string `yaml:"client_id"`
				SecretKey  string `yaml:"secret_key"`
				Production bool   `yaml:"production"`
			} `yaml:"paypal"`
		}
	}
}

var configs *Config

func ReadConfigValue() *Config {
	if configs != nil {
		return configs
	}
	env := os.Getenv("APP_ENV")
	log.Println("env", env)
	filename := "./config.dev.yaml"

	if env == "dev" {
		filename = "./config.dev.yaml"
	}

	absPath, err := filepath.Abs(filename)

	if err != nil {
		log.Fatal("error loading config.yaml ", err)
	}
	yamlFile, err := os.ReadFile(absPath)
	if err != nil {
		log.Fatal("error loading config.yaml ", err)
	}
	err = yaml.Unmarshal(yamlFile, &configs)
	if err != nil {
		log.Fatal("error loading config.yaml ", err)
	}
	log.Println(filename, " loaded successfully")
	return configs
}
