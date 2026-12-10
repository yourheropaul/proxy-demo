package test

import (
	"bufio"
	"regexp"
	"strings"
)

var (
	exampleRegexp = regexp.MustCompile(`^(?:[#\s]*)(?:[Ee]xample:\s*)(.+)$`)
	stepRegexp    = regexp.MustCompile(`^\s+([^\s]+)\s+(.+)$`)
)

func ParseStoryFile(input string) (output []Example) {
	sc := bufio.NewScanner(strings.NewReader(input))
	inExample := false
	current := Example{}
	for sc.Scan() {
		text := sc.Text()

		if inExample {
			matches := stepRegexp.FindStringSubmatch(text)
			if len(matches) != 3 {
				inExample = false
				output = append(output, current)
				continue
			}

			current.Steps = append(current.Steps, NewStep(matches[1], matches[2]))
			continue
		}

		matches := exampleRegexp.FindStringSubmatch(text)
		if len(matches) != 2 {
			continue
		}

		inExample = true
		current = Example{
			Name: matches[1],
		}
	}

	if inExample {
		output = append(output, current)
	}

	return
}
