package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/axllent/semver"

	"github.com/yourheropaul/proxy-demo/internal/build"
	"github.com/yourheropaul/proxy-demo/stdlib/get"
	"github.com/yourheropaul/proxy-demo/stdlib/version"
)

var (
	remoteURLFlag = flag.String("url", "https://yhp.services", "remote URL")
	versionFlag   = flag.String("version", version.Tag, "semver")
	buildDateFlag = flag.String("build-date", version.BuildDate, "build date")
	compilerFlag  = flag.String("compiler", version.Compiler, "compiler name")
	binariesFlag  = flag.String("binaries", "", "binaries, for example linux=proxy.bin,windows=proxy.exe")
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

	binariesMap := map[string]string{}

	if *binariesFlag != "" {
		binaries := strings.Split(*binariesFlag, ",")
		for _, binary := range binaries {
			kv := strings.Split(binary, "=")
			if len(kv) != 2 {
				continue
			}
			furl, err := url.JoinPath(remoteUrl, kv[1])
			if err != nil {
				fmt.Fprintf(os.Stderr, "join URL: %s", err.Error())
				os.Exit(1)
			}
			binariesMap[kv[0]] = furl
		}
	}

	versions = append(
		versions,
		build.Version{
			Tag:       *versionFlag,
			BuildDate: *buildDateFlag,
			Compiler:  *compilerFlag,
			Binaries:  binariesMap,
		},
	)

	jsn, err := json.MarshalIndent(sortVersions(versions), "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to marshal JSON: %s", err.Error())
		os.Exit(1)
	}

	fmt.Println(string(jsn))
}

func sortVersions(inputs []build.Version) (output []build.Version) {
	tags := []string{}
	imap := map[string]build.Version{}
	for _, input := range inputs {
		tags = append(tags, input.Tag)
		imap[input.Tag] = input
	}

	for _, tag := range semver.SortMax(tags) {
		output = append(output, imap[tag])
	}
	return
}
