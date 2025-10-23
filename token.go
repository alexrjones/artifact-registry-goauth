package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/oauth2/google"
)

func PrintToken(ctx context.Context) error {

	conf, err := readConfigFile()
	if err != nil {
		return err
	}
	if len(conf.Locations) == 0 {
		return errors.New("no locations")
	}
	if tok, err := disk(); err == nil {
		tok.Print(conf)
		return nil
	}
	tok, err := refreshAndWriteToken(ctx, conf)
	if err != nil {
		return err
	}
	tok.Print(conf)
	return nil
}

func RefreshToken(ctx context.Context) (Token, error) {
	conf, err := readConfigFile()
	if err != nil {
		return Token{}, err
	}
	return refreshAndWriteToken(ctx, conf)
}

type Token struct {
	Type   string    `json:"type"`
	Value  string    `json:"value"`
	Expiry time.Time `json:"expiry"`
}

func (t Token) Print(c ConfigFile) {
	for _, loc := range c.Locations {
		fmt.Println(loc)
	}
	fmt.Println()
	fmt.Println("Authorization: " + t.Type + " " + t.Value)
	fmt.Println()
}

func disk() (Token, error) {

	ret, err := readTokenFile()
	if err != nil {
		return Token{}, err
	}
	if ret.Expiry.Before(time.Now()) {
		return Token{}, errors.New("expired")
	}
	return ret, nil
}

func refreshAndWriteToken(ctx context.Context, conf ConfigFile) (Token, error) {
	tok, err := applicationDefault(ctx)
	if err != nil {
		return Token{}, err
	}
	err = writeTokenFile(tok)
	if err != nil {
		return Token{}, err
	}
	if conf.Netrc {
		var nrc Netrc
		nrc, err = readNetrc()
		if err != nil {
			return Token{}, err
		}
		for _, machine := range conf.Hostnames() {
			nrc.SetEntry(machine, "oauth2accesstoken", tok.Value)
		}
		err = writeNetrc(nrc)
		if err != nil {
			return Token{}, err
		}
	}
	return tok, nil
}

func applicationDefault(ctx context.Context) (Token, error) {
	creds, err := google.FindDefaultCredentials(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return Token{}, fmt.Errorf("ApplicationDefault: %v", err)
	}
	tk, err := creds.TokenSource.Token()
	if err != nil {
		return Token{}, fmt.Errorf("ApplicationDefault: %v", err)
	}
	return Token{
		Type:   tk.TokenType,
		Value:  tk.AccessToken,
		Expiry: tk.Expiry,
	}, nil
}
