package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yourheropaul/proxy-demo/stdlib/config"
)

type (
	Project struct {
		Name string
		Path string
	}

	Config struct {
		Projects []Project
	}
)

func main() {
	projects, cfgPath, err := findProjects()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	project, err := findActiveProject(projects)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	command := "make"
	args := append([]string{
		"-f",
		filepath.Join(project.Path, "Makefile"),
	}, argsWithoutFlags()...)

	if err := execCommand(cfgPath, command, args...); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

func findProjects() (output []Project, cfgPath string, _ error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, "", err
	}

	for {
		if wd == "/" {
			return nil, "", fmt.Errorf("no config file found")
		}

		cfgPath = filepath.Join(wd, "yhp-tasks.yaml")
		if _, err := os.Stat(cfgPath); err == nil {
			break
		}

		wd = filepath.Dir(wd)
	}

	cfg, err := config.Read[Config](cfgPath)
	if err != nil {
		return nil, "", err
	}

	for i, p := range cfg.Projects {
		cfg.Projects[i].Path = filepath.Join(wd, p.Path)
	}
	return cfg.Projects, wd, nil
}

func findActiveProject(projects []Project) (Project, error) {
	projectPtr := flag.String("project", "", "project name(s)")
	flag.StringVar(projectPtr, "p", *projectPtr, "alias for project name(s)")
	flag.Parse()

	if *projectPtr == "" {
		wd, err := os.Getwd()
		if err != nil {
			return Project{}, err
		}

		for _, project := range projects {
			if wd == project.Path {
				return project, nil
			}
		}

		return Project{}, fmt.Errorf("usage: yhp [-p project-name] [command]")
	}

	for _, project := range projects {
		if project.Name == *projectPtr {
			return project, nil
		}
	}

	return Project{}, fmt.Errorf("no project named '%s'", *projectPtr)
}

func execCommand(cfgPath, cmd string, args ...string) error {
	c := exec.Command(cmd, args...)
	c.Dir = cfgPath
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin
	return c.Run()
}

func argsWithoutFlags() (output []string) {
	skip := 0
	for _, arg := range os.Args[1:] {
		if skip > 0 {
			skip--
			continue
		}

		if strings.HasPrefix(arg, "-") {
			skip = 1
			continue
		}

		output = append(output, arg)
	}
	return
}
