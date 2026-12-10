package build

type (
	Version struct {
		Tag       string            `json:"tag"`
		BuildDate string            `json:"build_date,omitempty"`
		Compiler  string            `json:"compiler,omitempty"`
		Binaries  map[string]string `json:"binaries,omitempty"`
	}

	Versions []Version
)
