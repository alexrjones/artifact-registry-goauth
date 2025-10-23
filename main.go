package main

import (
	"context"
	"fmt"
	"time"

	"github.com/alecthomas/kong"
)

var CLI struct {
	Token struct {
		URL string `arg:"" optional:"" name:"url" help:"URL that GOAUTH tried to call."`
	} `cmd:"" help:"Print data for GOAUTH." default:"withargs"`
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
	Netrc struct {
	} `cmd:"" name:"netrc" help:"Toggle whether token refresh should write to .netrc."`
}

func main() {
	ctx := kong.Parse(&CLI)
	switch ctx.Command() {
	case "token", "token <url>":
		{
			err := PrintToken(context.Background())
			if err != nil {
				ctx.FatalIfErrorf(err)
			}
		}
	case "refresh":
		{
			tok, err := RefreshToken(context.Background())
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
	case "netrc":
		err := ToggleNetrc()
		if err != nil {
			ctx.FatalIfErrorf(err)
		}
	default:
		panic(ctx.Command())
	}
}
