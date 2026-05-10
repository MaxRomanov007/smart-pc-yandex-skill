package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env        string     `yaml:"env"         validate:"required,oneof=dev debug production" env-default:"production"`
	HTTPServer HTTPServer `yaml:"http_server"`
	PcService  PcService  `yaml:"pc_service"`
	MQTT       MQTT       `yaml:"mqtt"`
}

type HTTPServer struct {
	Address         string        `yaml:"address"          env-default:"localhost:1234"`
	Timeout         time.Duration `yaml:"timeout"          env-default:"4s"`
	IdleTimeout     time.Duration `yaml:"idle_timeout"     env-default:"60s"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env-default:"1s"`
}

type PcService struct {
	BaseURL string `yaml:"base_url" env-default:"http://pc-service:8080" validate:"url"`
}

type MQTT struct {
	URL                   string        `yaml:"url"                     env-default:"mqtt://localhost:1884"`
	KeepAlive             uint16        `yaml:"keep_alive"              env-default:"20"`
	SessionExpiryInterval uint32        `yaml:"session_expiry_interval" env-default:"60"`
	ClientID              string        `yaml:"client_id"               env-default:"smart-pc-yandex-skill"`
	ReconnectInterval     time.Duration `yaml:"reconnect_interval"      env-default:"1s"`
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatal("CONFIG_PATH is not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fullConfigPath, _ := filepath.Abs(configPath)
		log.Fatalf("config file does not exists by path \"%s\"", fullConfigPath)
	}

	cfg := &Config{}
	if err := cleanenv.ReadConfig(configPath, cfg); err != nil {
		log.Fatalf("can not read config: %s", err)
	}

	validate := validator.New()

	if err := validate.Struct(cfg); err != nil {
		if validationError, ok := errors.AsType[validator.ValidationErrors](err); ok {
			log.Fatalf("config validation failed: %s", validationErrorMessages(validationError))
		}
		log.Fatalf("config validation error: %s", err)
	}

	return cfg
}

func validationErrorMessages(errs validator.ValidationErrors) string {
	var errMsgs []string

	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(
				errMsgs,
				fmt.Sprintf("field %q is required", err.StructNamespace()),
			)
		case "oneof":
			errMsgs = append(
				errMsgs,
				fmt.Sprintf("field %q must be one of %q", err.StructNamespace(), err.Param()),
			)
		case "gte":
			errMsgs = append(
				errMsgs,
				fmt.Sprintf(
					"field %q must be greater or equal to %s",
					err.StructNamespace(),
					err.Param(),
				),
			)
		default:
			errMsgs = append(
				errMsgs,
				fmt.Sprintf("field %q is not valid", err.StructNamespace()),
			)
		}
	}

	return strings.Join(errMsgs, ", ")
}
