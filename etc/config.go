package etc

import (
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Name     string `yaml:"name"`
	URL      string `yaml:"url"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

func LoadConfig(configPath string) ([]Config, error) {
	file, err := os.ReadFile(configPath)
	if err != nil {
		panic(err)
	}
	var config []Config
	err = yaml.Unmarshal(file, &config)
	if err != nil {
		panic(err)
	}
	return config, nil
}
