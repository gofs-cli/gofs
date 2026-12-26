package cmd

import (
	"flag"
	"fmt"
	"os"

	"github.com/gofs-cli/gofs/internal/gen"
)

const initUsage = `usage: gofs init [module-name] [dir]

"init" initializes a new module in the specified directory.
If no directory is specified, the current directory is used.

The module name should be a go module name, e.g. "github.com/user/module".

flags:
  -template
    Name of the template to use for the project. By default this will use the basic bare bones template.

    Available names:
      - default
          A server-rendered app using the Go standard library and web standards.
      - azure
          This template creates an app suitable for deployment to azure apps and expects azure auth tokens from Entra ID

    Alternatively provide the go module path of a template, the template must be a go module
          Make sure you set GOPRIVATE for private repos in your org
	      go env -w GOPRIVATE='github.com/myorg/*'

Example:
  gofs init mymodule
  gofs init mymodule /path/to/dir
  gofs init -template=azure mymodule
  gofs init -template=azure mymodule /path/to/dir
  gofs init -template=github.com/myorg/mytemplate mymodule

`

func init() {
	Gofs.AddCmd(Command{
		Name:  "init",
		Short: "initialize a new gofs module",
		Long:  initUsage,
		Cmd:   cmdInit,
	})
}

var templates = map[string]string{
	"default": "github.com/gofs-cli/template",
	"azure":   "github.com/gofs-cli/azure-app-template",
}

func cmdInit() {
	var template string
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	fs.StringVar(&template, "template", "default", "the template to use for the generated project")

	args := os.Args[2:] // skip program name and command name
	var err error
	err = fs.Parse(args)
	if err != nil {
		os.Stderr.WriteString("init: error parsing flags: " + err.Error() + "\n")
		os.Exit(1)
	}

	moduleName := ""
	dir := ""
	switch fs.NArg() {
	case 0:
		fmt.Println("init: missing module name")
		fmt.Print(initUsage)
		return
	case 1:
		moduleName = fs.Arg(0)
		dir, err = os.Getwd()
		if err != nil {
			os.Stderr.WriteString("init: error getting current directory: " + err.Error() + "\n")
			os.Exit(1)
		}
	case 2:
		moduleName = fs.Arg(0)
		dir = fs.Arg(1)
	default:
		fmt.Println("init: too many arguments")
		fmt.Print(initUsage)
		return
	}

	templateUrl, ok := templates[template]
	if !ok {
		// if its not a named template assume we've been given a url
		templateUrl = template
	}
	src, version, err := gen.Download(templateUrl)
	if err != nil {
		os.Stderr.WriteString("error downloading template: " + err.Error() + "\n")
		os.Exit(1)
	}

	fmt.Println("using template: ", templateUrl)
	if err := gen.Create(dir, os.DirFS(src), templateUrl, moduleName); err != nil {
		os.Stderr.WriteString("error creating module: " + err.Error() + "\n")
		os.Exit(1)
	}
	fmt.Printf("created %s from %s %s\n", moduleName, templateUrl, version)
}
