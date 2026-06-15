package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Storage struct {
		FilePath string
	}
	MySQL MySQLConfig
	MinIO MinIOConfig
	AI    struct {
		ImageEndpoint string
		LLMEndpoint   string
		APIKey        string
	}
}

type MySQLConfig struct {
	Enabled     bool   `json:",default=false"`
	Host        string `json:",default=127.0.0.1"`
	Port        int    `json:",default=3306"`
	User        string
	Password    string
	Database    string
	Charset     string `json:",default=utf8mb4"`
	AutoMigrate bool   `json:",default=false"`
}

type MinIOConfig struct {
	Enabled       bool   `json:",default=false"`
	Endpoint      string `json:",default=127.0.0.1:9000"`
	AccessKey     string
	SecretKey     string
	Bucket        string
	UseSSL        bool   `json:",default=false"`
	Region        string
	PublicBaseURL string
	EnsureBucket  bool `json:",default=true"`
}
