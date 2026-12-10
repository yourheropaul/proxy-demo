package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/lithammer/fuzzysearch/fuzzy"
	"github.com/manifoldco/promptui"
	"github.com/yourheropaul/proxy-demo"
	"github.com/yourheropaul/proxy-demo/e2e"
	"github.com/yourheropaul/proxy-demo/stdlib/test"
)

var showLogs = flag.Bool("logs", false, "show verbose logs")
var filterName = flag.String("filter", "", "filter stories by name")
var filterFile = flag.String("file", "", "filter stories by file")
var interactiveMode = flag.Bool("i", false, "use interactive mode")

func main() {
	flag.Parse()

	runner := test.NewRunner()
	e2e.RegisterConstructors(runner)
	e2e.RegisterSteps(runner)

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		interrupChan := make(chan os.Signal, 1)
		signal.Notify(interrupChan, syscall.SIGINT, syscall.SIGTERM)
		<-interrupChan
		cancel()
		os.Exit(1)
	}()

	examples, err := loadExamples()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := runner.ExecuteExamples(
		ctx,
		examples,
		test.ColourWriterTo(os.Stdout, test.StringLoggerFactory(*showLogs)),
	); err != nil {
		log.Fatal(err)
	}
}

func loadExamples() (output []test.Example, _ error) {
	re := regexp.MustCompile(*filterFile)
	if err := fs.WalkDir(core.DocsFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Fatal(err)
		}

		if d.IsDir() {
			return nil
		}

		if filepath.Ext(path) != ".md" {
			return nil
		}

		if !re.MatchString(path) {
			return nil
		}

		file, err := fs.ReadFile(core.DocsFS, path)
		if err != nil {
			return err
		}
		output = append(output, test.ParseStoryFile(string(file))...)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	if *filterName != "" {
		output = test.FilterExamples(output, test.ByStringer[test.Example](*filterName))
	}

	if *interactiveMode {
		prompt := promptui.Select{
			Label: "Select an example",
			Items: output,
		}
		prompt.StartInSearchMode = true
		prompt.Searcher = func(input string, index int) bool {
			return fuzzy.Match(strings.ToLower(input), strings.ToLower(output[index].Name))
		}
		prompt.Size = 10

		index, _, err := prompt.Run()
		if err != nil {
			return output, err
		}
		output = []test.Example{output[index]}
	}

	return
}
