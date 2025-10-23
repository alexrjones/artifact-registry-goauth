package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func dataPath() (string, error) {

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(homeDir, ".artifact-registry-goauth")
	err = os.MkdirAll(path, 0750)
	if err != nil {
		return "", err
	}
	return path, nil
}

func configPath() (string, error) {
	const configName = "config.json"
	dir, err := dataPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configName), nil
}

func tokenPath() (string, error) {
	const tokenName = "token.json"
	dir, err := dataPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, tokenName), nil
}

func readConfigFile() (ConfigFile, error) {
	path, err := configPath()
	if err != nil {
		return ConfigFile{}, err
	}
	f, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ConfigFile{}, nil
		}
		return ConfigFile{}, err
	}
	var v ConfigFile
	err = json.Unmarshal(f, &v)
	if err != nil {
		return ConfigFile{}, err
	}
	return v, nil
}

func writeConfigFile(c ConfigFile) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	path, err := configPath()
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0666)
}

func readTokenFile() (Token, error) {
	path, err := tokenPath()
	if err != nil {
		return Token{}, err
	}
	f, err := os.ReadFile(path)
	if err != nil {
		return Token{}, err
	}
	var v Token
	err = json.Unmarshal(f, &v)
	if err != nil {
		return Token{}, err
	}
	return v, nil
}

func writeTokenFile(c Token) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	path, err := tokenPath()
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0666)
}

func netrcPath() (string, error) {
	hdir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(hdir, ".netrc"), nil
}

func readNetrc() (Netrc, error) {
	path, err := netrcPath()
	if err != nil {
		return Netrc{}, err
	}
	f, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Netrc{}, nil
		}
		return Netrc{}, err
	}
	return ParseNetrc(string(f)), nil
}

func writeNetrc(n Netrc) error {
	b, err := n.MarshalText()
	if err != nil {
		return err
	}
	path, err := netrcPath()
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0666)
}
