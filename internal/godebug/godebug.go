package godebug

import (
	"os"
	"strings"
)

type Settings struct {
	value string
}

func (s Settings) Value() string {
	return s.value
}

func (s Settings) IncNonDefault() {}

func New(key string) Settings {
	godebug := os.Getenv("GODEBUG")
	if godebug == "" {
		return Settings{}
	}

	for _, pair := range strings.Split(godebug, ",") {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) == 2 && strings.TrimSpace(kv[0]) == key {
			return Settings{value: strings.TrimSpace(kv[1])}
		}
	}

	return Settings{}
}
