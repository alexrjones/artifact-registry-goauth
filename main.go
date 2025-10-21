package main

import (
	"context"
	"fmt"
	"time"

	"github.com/alecthomas/kong"
)

var CLI struct {
	Token struct {
	} `cmd:"" help:"Print data for GOAUTH." default:"1"`
	Refresh struct {
	} `cmd:"" help:"Refresh token explicitly."`
	Register  struct{} `cmd:"" help:"Update the GOAUTH environment variable to include this command."`
	Locations struct {
		Add struct {
			Locations []string `arg:"" name:"locations" help:"Locations to add."`
		} `cmd:"" help:"Add locations."`
		Remove struct {
			Locations []string `arg:"" name:"locations" help:"Locations to remove."`
		} `cmd:"" help:"Remove locations."`
		Show struct {
		} `cmd:"" help:"Show registered locations."`
	} `cmd:"" help:"Commands related to locations."`
}

func main() {
	ctx := kong.Parse(&CLI)
	switch ctx.Command() {
	case "token":
		{
			err := PrintToken(context.Background())
			if err != nil {
				ctx.FatalIfErrorf(err)
			}
		}
	case "refresh":
		{
			tok, err := refreshAndWriteToken(context.Background())
			if err != nil {
				ctx.FatalIfErrorf(err)
			}
			fmt.Printf("Token refreshed; expires on %s\n", tok.Expiry.Format(time.DateTime))
		}
	case "register":
		{
			err := Register()
			if err != nil {
				ctx.FatalIfErrorf(err)
			}
		}
	case "locations add <locations>":
		{
			err := LocationsAdd(CLI.Locations.Add.Locations)
			if err != nil {
				ctx.FatalIfErrorf(err)
			}
		}
	case "locations remove <locations>":
		err := LocationsRemove(CLI.Locations.Remove.Locations)
		if err != nil {
			ctx.FatalIfErrorf(err)
		}
	case "locations show":
		err := LocationsShow()
		if err != nil {
			ctx.FatalIfErrorf(err)
		}
	default:
		panic(ctx.Command())
	}
}
