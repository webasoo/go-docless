package main

import (
    "flag"
    "fmt"
    "log"
    "os"
    "strings"

    "github.com/webasoo/go-docless/core"
)

type stringSliceFlag []string

func (s *stringSliceFlag) String() string {
    if s == nil || len(*s) == 0 {
        return ""
    }
    return strings.Join(*s, ",")
}

func (s *stringSliceFlag) Set(value string) error {
    if value == "" {
        return nil
    }
    *s = append(*s, value)
    return nil
}

func main() {
    if len(os.Args) < 2 {
        printUsage()
        os.Exit(1)
    }

    switch os.Args[1] {
    case "generate", "gen":
        if err := runGenerate(os.Args[2:]); err != nil {
            log.Fatalf("docless generate: %v", err)
        }
    case "help", "-h", "--help", "-help":
        printUsage()
    default:
        fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
        printUsage()
        os.Exit(1)
    }
}

func runGenerate(args []string) error {
    fs := flag.NewFlagSet("generate", flag.ContinueOnError)
    fs.SetOutput(os.Stdout)
    output := fs.String("o", "", "output file (default <module-root>/openapi.json)")
    var routes stringSliceFlag
    var skips stringSliceFlag
    fs.Var(&routes, "route", "additional directory to scan for routes (repeatable)")
    fs.Var(&skips, "skip", "path prefix to exclude from documentation (repeatable)")

    fs.Usage = func() {
        fmt.Fprintf(fs.Output(), "Usage: docless generate [flags]\n\n")
        fmt.Fprintln(fs.Output(), "Flags:")
        fs.PrintDefaults()
        fmt.Fprintln(fs.Output())
    }

    if err := fs.Parse(args); err != nil {
        if err == flag.ErrHelp {
            return nil
        }
        return err
    }

    cfg := core.ProjectConfig{
        RoutePaths:   routes,
        SkipPrefixes: skips,
    }
    if strings.TrimSpace(*output) != "" {
        cfg.OutputPath = strings.TrimSpace(*output)
    }

    dst, _, err := core.GenerateAndSaveOpenAPI(cfg)
    if err != nil {
        return err
    }

    fmt.Printf("✅ generated %s\n", dst)
    return nil
}

func printUsage() {
    fmt.Println(`docless - Go Docless CLI

Usage: docless <command> [arguments]

Available Commands:
  generate    Discover routes and emit openapi.json
  help        Show this help message

Examples:
  docless generate
  docless generate -o api/openapi.json
  docless generate -route ./cmd/api -skip /internal
`)
}

