package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/go-resty/resty/v2"

	"gojeck/etc"
)

func validate(url, username, password string, jenkinsFilePath string) (*resty.Response, error) {
	data, err := os.ReadFile(jenkinsFilePath)
	if err != nil {
		return nil, err
	}
	client := resty.New().SetDisableWarn(true)
	resp, err := client.R().
		SetBasicAuth(username, password).
		SetFormData(map[string]string{
			"jenkinsfile": string(data),
		}).
		Post(url + "/pipeline-model-converter/validate")
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func main() {
	jenkinsFilePath := flag.String("j", "", "jenkinsfile path")
	jenkinsName := flag.String("n", "local", "jenkins name")
	configFilePath := flag.String("c", "~/.config/gojeck.yml", "config file path")
	flag.Parse()
	if strings.Contains(*configFilePath, "~") {
		*configFilePath = strings.ReplaceAll(*configFilePath, "~", os.Getenv("HOME"))
	}
	configs, err := etc.LoadConfig(*configFilePath)
	if err != nil {
		fmt.Printf("Error: %v\n", err.Error())
		return
	}
	if *jenkinsFilePath == "" {
		fmt.Printf("jenkinsfile path is empty\n")
		return
	}
	for _, config := range configs {
		if config.Name == *jenkinsName {
			resp, err := validate(config.URL, config.Username, config.Password, *jenkinsFilePath)
			if err != nil {
				fmt.Printf("Error: %v\n", err.Error())
				continue
			}
			fmt.Printf("%s\n", resp.String())
		}
	}
}
