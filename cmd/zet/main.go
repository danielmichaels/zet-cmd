package main

import (
	"fmt"
	"github.com/danielmichaels/zet-cmd"
	"github.com/danielmichaels/zet-cmd/internal/version"
	"os"

	"github.com/alecthomas/kong"
)

const appName = "zet"

type VersionFlag string

func (v VersionFlag) Decode(_ *kong.DecodeContext) error { return nil }
func (v VersionFlag) IsBool() bool                       { return true }
func (v VersionFlag) BeforeApply(app *kong.Kong, vars kong.Vars) error {
	fmt.Println(vars["version"])
	app.Exit(0)
	return nil
}

type CLI struct {
	Version VersionFlag `help:"Print version information and quit" name:"version"`

	// Commands
	Create zet.CreateCmd `cmd:"" aliases:"new" help:"Create a new zet"`
	Last   zet.LastCmd   `cmd:"" help:"Show the last created zet's isosec (location)'"`
	Edit   zet.EditCmd   `cmd:"" help:"Edit a zet"`
	Delete zet.DeleteCmd `cmd:"" help:"Delete a zet, then commit and push"`
	Sync   zet.SyncCmd   `cmd:"" help:"Commit and push every zet with uncommitted changes"`
	Find   zet.FindCmd   `cmd:"" help:"Search zets by title, body, tag and date"`
	Check  zet.CheckCmd  `cmd:"" help:"Check zettelkasten for issues"`
	Tags   zet.TagsCmd   `cmd:"" help:"List every tag, or the zets with a tag"`
	Git    zet.GitCmd    `cmd:"" help:"Git operations for zettelkasten"`
	View   zet.ViewCmd   `cmd:"" help:"View supports both direct 'isosec' lookup's and keyword searches"`
}

func run() error {
	cli := CLI{
		Version: VersionFlag(version.Get()),
	}
	// Display help if no args are provided instead of an error message
	if len(os.Args) < 2 {
		os.Args = append(os.Args, "--help")
	}

	ctx := kong.Parse(&cli,
		kong.Name(appName),
		kong.Description(fmt.Sprintf("%s is a zettelkasten tool", appName)),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
		}),
		kong.DefaultEnvars(appName),
		kong.Vars{
			"version": string(cli.Version),
		})
	err := ctx.Run()
	ctx.FatalIfErrorf(err)
	return nil
}
func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}
