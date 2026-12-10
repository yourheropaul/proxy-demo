package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/gosuri/uilive"
	"gopkg.in/yaml.v2"
)

var exitAfterAllUp = flag.Bool("exit", false, "exit when all services are running")

type Endpoint struct {
	Name       string        `yaml:"name"`
	URL        string        `yaml:"url"`
	interval   time.Duration `yaml:"interval"`
	responding bool
}

type EndpointsConfig struct {
	Endpoints []Endpoint `yaml:"endpoints"`
}

var endpoints []Endpoint

var (
	green   = color.New(color.FgGreen, color.Bold).SprintFunc()
	red     = color.New(color.FgRed, color.Bold).SprintFunc()
	cyan    = color.New(color.FgCyan).SprintFunc()
	magenta = color.New(color.FgMagenta).SprintFunc()

	spinner     = []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}
	spinnerDone = "⠿"
)

func main() {
	flag.Parse()

	args := argsWithoutFlags()
	if len(args) < 1 {
		fmt.Println("syntax: status [-exit] <path/to/config/file.yml>")
		os.Exit(1)
	}

	data, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	config := EndpointsConfig{}

	if err := yaml.Unmarshal(data, &config); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	writer := uilive.New()
	writer.Start()
	defer writer.Stop()

	exitChan := make(chan os.Signal, 1)
	signal.Notify(exitChan, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(100 * time.Millisecond)

	endpoints = config.Endpoints

	for i := range endpoints {
		endpoints[i].responding = endpointResponding(i)
	}

	go func() {
		spinnerIndex := 0
		for range ticker.C {
			spinnerIndex++
			if spinnerIndex == len(spinner) {
				spinnerIndex = 0
			}

			buf := &bytes.Buffer{}

			upCount := 0
			for _, endpoint := range endpoints {
				if endpoint.responding {
					upCount++
				}
			}

			fmt.Fprintf(buf, "[+] Ready %d/%d\n", upCount, len(endpoints))

			for _, endpoint := range endpoints {
				redGreen := red
				cyanMagenta := cyan
				status := "not ready..."
				icon := spinner[spinnerIndex]

				if endpoint.responding {
					status = "ready"
					redGreen = green
					cyanMagenta = magenta
					icon = spinnerDone
				}
				fmt.Fprintf(buf, " %s Service %-40v %s\n", cyanMagenta(icon), redGreen(endpoint.Name), cyanMagenta(status))
			}

			// nolint: errcheck
			io.Copy(writer, buf)

			if upCount == len(endpoints) && *exitAfterAllUp {
				exitChan <- syscall.SIGTERM
			}
		}
	}()

	for i := range endpoints {
		go func(index int) {
			interval := endpoints[index].interval
			if interval == 0 {
				interval = time.Second
			}

			ticker := time.NewTicker(interval)
			for range ticker.C {
				endpoints[index].responding = endpointResponding(index)
			}
		}(i)
	}

	<-exitChan
}

func endpointResponding(index int) bool {
	resp, err := http.Get(endpoints[index].URL)
	if err != nil {
		return false
	}

	if resp.StatusCode == 200 {
		return true
	}

	return false
}

func argsWithoutFlags() (output []string) {
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-") {
			continue
		}

		output = append(output, arg)
	}
	return
}
