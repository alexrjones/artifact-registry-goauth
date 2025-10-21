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
	tok, err := refreshAndWriteToken(ctx)
	if err != nil {
		return err
	}
	tok.Print(conf)
	return nil
}

type Token struct {
	Data   string    `json:"data"`
	Expiry time.Time `json:"expiry"`
}

func (t Token) Print(c ConfigFile) {
	for _, loc := range c.Locations {
		fmt.Println(loc)
	}
	fmt.Println()
	fmt.Println("Authorization: " + t.Data)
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

func refreshAndWriteToken(ctx context.Context) (Token, error) {
	tok, err := applicationDefault(ctx)
	if err != nil {
		return Token{}, err
	}
	err = writeTokenFile(tok)
	if err != nil {
		return Token{}, err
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
		Data:   tk.TokenType + " " + tk.AccessToken,
		Expiry: tk.Expiry,
	}, nil
}
