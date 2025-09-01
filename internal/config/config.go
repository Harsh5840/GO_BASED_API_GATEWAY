package config

import (
    "io/ioutil"

    "gopkg.in/yaml.v3"
)

type Route struct {
    Path    string `yaml:"path"`
    Backend string `yaml:"backend"`
}

type Config struct {
    Routes []Route `yaml:"routes"`
}

func LoadConfig(path string) (*Config, error) {
    data, err := ioutil.ReadFile(path)
    if err != nil {
        return nil, err
    }
    var c Config
    if err := yaml.Unmarshal(data, &c); err != nil {
        return nil, err
    }
    return &c, nil
}
