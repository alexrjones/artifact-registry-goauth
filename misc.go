package main

import (
	"fmt"
	"os/exec"
	"strings"
)

const commandName = "artifact-registry-goauth"

func Register() error {

	goauthCurrentB, err := exec.Command("go", "env", "GOAUTH").Output()
	if err != nil {
		return err
	}
	goauthCurrent := strings.TrimSpace(string(goauthCurrentB))
	parts := strings.Split(goauthCurrent, ";")
	for _, part := range parts {
		if part == commandName {
			return nil
		}
	}
	goauthNew := commandName
	if len(goauthCurrent) > 0 {
		goauthNew = commandName + ";" + goauthCurrent
	}
	out, err := exec.Command("go", "env", "-w", "GOAUTH="+goauthNew).Output()
	if err != nil {
		return fmt.Errorf("go env -w GOAUTH exited with error: %s, %w", out, err)
	}
	return nil
}
