package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Port     int                 `json:"port"`
	Env      string              `json:"env"`
	Pepper   string              `json:"pepper"`
	HMACKey  string              `json:"hmac_key"`
	Database SqliteConfig        `json:"database"`
	Postmark PostmarkConfig      `json:"postmark"`
	Mounts   map[string][]string `json:"mounts"`
}

// type MountConfig struct {
// 	Content  []string `json:"content"`
// 	FrontEnd []string `json:"frontend"`
// }

type SqliteConfig struct {
	File string `json:"file"`
}

func (c SqliteConfig) Dialect() string {
	return "sqlite3"
}

func (c SqliteConfig) ConnectionInfo() string {
	return c.File
}

type PostmarkConfig struct {
	From         string `json:"from"`
	ServerToken  string `json:"server_token"`
	AccountToken string `json:"account_token"`
}

func (c Config) IsProd() bool {
	return c.Env == "prod"
}

func DefaultConfig() Config {
	return Config{
		Port:     3000,
		Env:      "dev",
		Pepper:   "peppa-pig",
		HMACKey:  "secret-hamc-key",
		Database: DefaultSqliteConfig(),
		Mounts: map[string][]string{
			"content":  {"content"},
			"frontend": {"frontend"},
		},
	}
}

func DefaultSqliteConfig() SqliteConfig {
	return SqliteConfig{
		File: "database.db",
	}
}

func LoadConfig(configReq bool) Config {
	f, err := os.Open(".config")
	if err != nil {
		if configReq {
			panic(err)
		}
		fmt.Println("Using the default config...")
		return DefaultConfig()
	}

	var c Config
	dec := json.NewDecoder(f)
	err = dec.Decode(&c)
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully loaded .config")
	return c
}
