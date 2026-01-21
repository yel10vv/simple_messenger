package config

import (
	"log/slog"

	"github.com/spf13/viper"
)

type Config struct {
	Version struct {
		Name string
	}
	Path struct {
		Template string
		Image    string
		Log      string
	}
	HTTP struct {
		Port int
	}
	DB struct {
		Host     string
		Username string
		Password string
		Database string
	}
	S3 struct {
		Host   string
		Access string
		Secret string
		Bucket string
	}
	Token struct {
		Type   string
		Secret string
	}
	Example struct {
		Yaml string
	}
	Redis struct {
		Host     string
		Username string
		Password string
	}
	Logger struct {
		Level string
		Type  string
	}
}

func Read(appName string, pathCfg string) (*viper.Viper, *Config, error) {
	v := viper.New()
	cfg := &Config{}
	v.SetConfigName(appName)
	v.SetConfigType("yaml")
	v.AddConfigPath(pathCfg)
	err := v.ReadInConfig()
	if err != nil {
		slog.Info("Read config " + err.Error())
		return nil, nil, err
	}
	err = v.Unmarshal(cfg)
	if err != nil {
		slog.Info("Unmarshal config" + err.Error())
		return nil, nil, err
	}
	return v, cfg, nil
}
