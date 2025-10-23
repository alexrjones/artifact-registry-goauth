package main

import (
	"fmt"
	nurl "net/url"
	"slices"
	"strings"
)

type ConfigFile struct {
	Locations []string `json:"locations"`
	Netrc     bool     `json:"netrc"`
}

func (c ConfigFile) Hostnames() []string {

	dedup := make(map[string]struct{})
	var ret []string
	for _, loc := range c.Locations {
		loc = strings.TrimPrefix(loc, "https://")
		loc, _, _ = strings.Cut(loc, "/")
		if _, ok := dedup[loc]; !ok {
			dedup[loc] = struct{}{}
			ret = append(ret, loc)
		}
	}

	return ret
}

func LocationsAdd(locs []string) error {

	file, err := readConfigFile()
	if err != nil {
		return err
	}
	modified := false
	for _, loc := range locs {
		url, err := nurl.Parse(loc)
		if err != nil {
			return fmt.Errorf("couldn't parse URL %q: %w", loc, err)
		}
		if url.Scheme == "" {
			return fmt.Errorf("couldn't parse URL %q: scheme must be present", loc)
		}
		if slices.Contains(file.Locations, loc) {
			continue
		}
		file.Locations = append(file.Locations, loc)
		modified = true
	}
	if !modified {
		return nil
	}
	return writeConfigFile(file)
}

func LocationsRemove(locs []string) error {

	file, err := readConfigFile()
	if err != nil {
		return err
	}
	modified := false
	for _, loc := range locs {
		file.Locations = slices.DeleteFunc(file.Locations, func(s string) bool {
			match := s == loc
			if match {
				modified = true
			}
			return match
		})
	}
	if !modified {
		return nil
	}
	return writeConfigFile(file)
}

func LocationsShow() error {
	file, err := readConfigFile()
	if err != nil {
		return err
	}
	if len(file.Locations) == 0 {
		fmt.Println("No locations set.")
		return nil
	}
	for _, loc := range file.Locations {
		fmt.Println(loc)
	}
	return nil
}
