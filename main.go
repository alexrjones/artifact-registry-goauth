package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2/google"
)

func main() {
	ctx := context.Background()
	if tok, err := disk(ctx); err == nil {
		tok.Print()
	} else if tok, err = applicationDefault(ctx); err == nil {
		tok.Print()
		tok.Save()
	} else {
		os.Exit(1)
	}
}

type Token struct {
	Data   string
	Expiry time.Time
}

func (t Token) Print() {
	fmt.Println("https://us-go.pkg.dev")
	fmt.Println()
	fmt.Println("Authorization: " + t.Data)
	fmt.Println()
}

func (t Token) Save() error {

	bytes, err := json.Marshal(t)
	if err != nil {
		return err
	}
	path, err := tokPath()
	if err != nil {
		return err
	}
	err = os.MkdirAll(filepath.Dir(path), 0750)
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytes, 0666)
}

func tokPath() (string, error) {

	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ".artifactreg-cred-helper", "token.json"), nil
}

func disk(ctx context.Context) (Token, error) {

	path, err := tokPath()
	if err != nil {
		return Token{}, err
	}
	f, err := os.ReadFile(path)
	if err != nil {
		return Token{}, err
	}
	var ret Token
	err = json.Unmarshal(f, &ret)
	if err != nil {
		return Token{}, err
	}
	if ret.Expiry.Before(time.Now()) {
		return Token{}, errors.New("expired")
	}
	return ret, nil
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
