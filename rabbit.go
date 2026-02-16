package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

type RabbitCredentials struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type RabbitProperties struct {
	NonProd         RabbitCredentials `yaml:"non-prod"`
	Prod            RabbitCredentials `yaml:"prod"`
	BaseConsoleHost string            `yaml:"base-console-host"`
	BaseAmqpHost    string            `yaml:"base-amqp-host"`
}

type RabbitConfig struct {
	Username    string
	Password    string
	ConsoleHost string
	AmqpHost    string
}

func initRabbitEnvironment(s *Shoveler, buttonLabel string) {
	env := buttonLabel
	configFile, err := os.ReadFile(".local/.rabbit.yaml")
	if err != nil {
		logger.Println(err)
		go fatalError(s, err)
		return
	}
	var properties RabbitProperties
	err = yaml.Unmarshal(configFile, &properties)
	if err != nil {
		logger.Fatal(err)
	}
	creds := selectRabbitCredentials(env, &properties)
	s.rabbitConfig = &RabbitConfig{
		Username:    creds.Username,
		Password:    creds.Password,
		ConsoleHost: getRabbitHost(env, properties.BaseConsoleHost),
		AmqpHost:    getRabbitHost(env, properties.BaseAmqpHost),
	}
}

// Choose RabbitMQ credentials based on working environment
func selectRabbitCredentials(env string, properties *RabbitProperties) *RabbitCredentials {
	if env == "prd" {
		return &properties.Prod
	}
	return &properties.NonProd
}

// Get a RabbitMQ hostname based on working environment
func getRabbitHost(env string, baseHost string) string {
	if env == "prd" {
		return baseHost
	}
	return env + "." + baseHost
}
