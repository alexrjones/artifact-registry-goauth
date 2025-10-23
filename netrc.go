package main

import (
	"fmt"
	"strings"
)

type Netrc struct {
	Entries []NetrcEntry
}

func (n *Netrc) SetEntry(machine, login, password string) {

	for i, e := range n.Entries {
		if e.Machine == machine {
			e.Login = login
			e.Password = password
			n.Entries[i] = e
			return
		}
	}
	n.Entries = append(n.Entries, NetrcEntry{
		Machine:  machine,
		Login:    login,
		Password: password,
	})
}

type NetrcEntry struct {
	Machine  string
	Login    string
	Password string
	Macros   []NetrcMacro
}

type NetrcMacro struct {
	Name string
	Text []string
}

func ToggleNetrc() error {

	conf, err := readConfigFile()
	if err != nil {
		return err
	}
	conf.Netrc = !conf.Netrc
	fmt.Printf(".netrc writes set to %t.\n", conf.Netrc)
	return writeConfigFile(conf)
}

func ParseNetrc(data string) Netrc {
	// See https://www.gnu.org/software/inetutils/manual/html_node/The-_002enetrc-file.html
	// for documentation on the .netrc format.
	var nrc []NetrcEntry
	var l NetrcEntry
	inMacro := false
	var currMacro NetrcMacro
	for _, line := range strings.Split(data, "\n") {
		if inMacro {
			if line == "" {
				inMacro = false
				l.Macros = append(l.Macros, currMacro)
				currMacro = NetrcMacro{}
			}
			currMacro.Text = append(currMacro.Text, line)
			continue
		}

		f := strings.Fields(line)
		i := 0
		for ; i < len(f)-1; i += 2 {
			// Reset at each "Machine" token.
			// “The auto-login process searches the .netrc file for a machine token
			// that matches […]. Once a match is made, the subsequent .netrc tokens
			// are processed, stopping when the end of file is reached or another
			// machine or a default token is encountered.”
			switch f[i] {
			case "machine":
				l = NetrcEntry{Machine: f[i+1]}
			case "default":
				break
			case "login":
				l.Login = f[i+1]
			case "password":
				l.Password = f[i+1]
			case "macdef":
				// “A macro is defined with the specified name; its contents begin with
				// the next .netrc line and continue until a null line (consecutive
				// new-line characters) is encountered.”
				{
					inMacro = true
					currMacro.Name = f[i+1]
				}
			}
			if l.Machine != "" && l.Login != "" && l.Password != "" {
				nrc = append(nrc, l)
				l = NetrcEntry{}
			}
		}

		if i < len(f) && f[i] == "default" {
			// “There can be only one default token, and it must be after all Machine tokens.”
			break
		}
	}

	return Netrc{Entries: nrc}
}

func (n *Netrc) MarshalText() (text []byte, err error) {

	var sb strings.Builder
	for _, e := range n.Entries {
		b, err := e.MarshalText()
		if err != nil {
			return nil, err
		}
		sb.Write(b)
	}
	return []byte(sb.String()), nil
}

func (n NetrcEntry) MarshalText() (text []byte, err error) {

	var sb strings.Builder
	sb.WriteString("machine " + n.Machine + "\n")
	sb.WriteString("login " + n.Login + "\n")
	sb.WriteString("password " + n.Password + "\n")
	for _, macdef := range n.Macros {
		b, err := macdef.MarshalText()
		if err != nil {
			return nil, err
		}
		sb.Write(b)
	}
	return []byte(sb.String()), nil
}

func (n NetrcMacro) MarshalText() (text []byte, err error) {

	var sb strings.Builder
	sb.WriteString("macdef " + n.Name + "\n")
	for _, l := range n.Text {
		sb.WriteString(l + "\n")
	}
	sb.WriteString("\n")
	return []byte(sb.String()), nil
}
