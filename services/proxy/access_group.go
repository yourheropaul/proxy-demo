package proxy

import (
	"strings"
)

type (
	AccessGroupConfig struct {
		StringIdentifier `yaml:",inline"`
		Individuals      []string `yaml:"individuals"`
		Domains          []string `yaml:"domains"`
	}

	AccessGroup     AccessGroupConfig
	AccessGroupList []AccessGroup
)

var NewAccessGroupManager = CreateManager(NewAccessGroup)

func NewAccessGroup(cfg AccessGroupConfig) (AccessGroup, error) {
	return AccessGroup(cfg), nil
}

func (a AccessGroup) EmailAllowed(email string) bool {
	email = strings.ToLower(email)
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return false
	}

	domain := email[at+1:]
	for _, wld := range a.Domains {
		if strings.ToLower(wld) == domain {
			return true
		}
	}

	for _, wl := range a.Individuals {
		if strings.ToLower(wl) == email {
			return true
		}
	}

	return false
}

func (a AccessGroupList) EmailAllowed(email string) bool {
	for _, g := range a {
		if g.EmailAllowed(email) {
			return true
		}
	}

	return false
}
