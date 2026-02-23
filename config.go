package main

import (
	"encoding/json"
	"io"
	"os"
)

const CONFIG_FILENAME = "config.json"
const MAX_CONFIG_FILE_SIZE_BYTES = 500

const DEFAULT_PORT = 5000
const DEFAULT_HTTPS = false

type Config struct {
	Port  int
	HTTPS bool
}

func defaultConfig() Config {
	return Config{
		Port:  DEFAULT_PORT,
		HTTPS: DEFAULT_HTTPS,
	}
}

func ensureExists() error {
	_, err := os.Stat(CONFIG_FILENAME)
	if err == nil {
		return err
	}

	config := defaultConfig()
	bytes, err := json.Marshal(config)
	if err != nil {
		return err
	}

	file, err := os.Create(CONFIG_FILENAME)
	defer func() { _ = file.Close() }()
	if err != nil {
		return err
	}

	_, err = file.Write(bytes)
	return err
}

// loadConfig ensures the configuration file exists, and loads its contents
// into a dictionary mapping strings to strings.
func loadConfig() (config Config, err error) {
	if err := ensureExists(); err != nil {
		return defaultConfig(), err
	}

	config = defaultConfig()

	// Load configuration file for reading, creating it if it doesn't exist.
	configFile, err := os.OpenFile(CONFIG_FILENAME, os.O_RDONLY|os.O_CREATE, 0666)

	// In case something goes wrong, automatically close the file
	// when this function exits.
	defer func(configFile *os.File) {
		_ = configFile.Close()
	}(configFile)
	if err != nil {
		return config, err
	}

	// Load contents of configuration file into memory.
	fileContents := make([]byte, MAX_CONFIG_FILE_SIZE_BYTES)
	bytesReadFromConfigFile, err := configFile.Read(fileContents)
	if err != io.EOF && err != nil {
		return config, err
	}
	if bytesReadFromConfigFile == 0 {
		return config, nil
	}
	fileContents = fileContents[0:bytesReadFromConfigFile]

	// Unmarshal the contents of the JSON file into the given Config struct,
	// overriding the value of any fields included in the JSON.
	err = json.Unmarshal(fileContents, &config)
	return config, err
}
