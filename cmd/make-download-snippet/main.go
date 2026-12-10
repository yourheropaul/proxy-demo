package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"

	"github.com/yourheropaul/proxy-demo/internal/build"
	"github.com/yourheropaul/proxy-demo/stdlib/get"
)

var (
	remoteURLFlag = flag.String("url", "https://yhp.services", "remote URL")
)

func main() {
	flag.Parse()

	remoteUrl := *remoteURLFlag

	if remoteUrl == "" {
		fmt.Fprintln(os.Stderr, "remote URL is required")
		os.Exit(1)
	}

	proxyJSONURL, err := url.JoinPath(remoteUrl, "proxy.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "can't create proxy URL: %s", err.Error())
		os.Exit(1)
	}

	versions, err := get.JSON[build.Versions](proxyJSONURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "can't fetch proxy.json: %s", err.Error())
		os.Exit(1)
	}

	v := versions[0]

	fmt.Printf(
		`/// admonition | Current version: %s
    type: info

[:fontawesome-solid-download: Download %s](%s){ .md-button .md-button--primary }
&nbsp; %s

Build date: %s
|
%s
///`,
		v.Tag, v.Tag,
		v.Binaries["linux/amd64"],
		v.Binaries["linux/amd64"],
		v.BuildDate,
		v.Compiler,
	)
	fmt.Println()
}
