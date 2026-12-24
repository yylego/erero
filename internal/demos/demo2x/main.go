package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/yylego/erero"
)

func readTimeout(name string, data []byte) (time.Duration, error) {
	var cfg struct {
		Timeout string `json:"timeout"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return 0, erero.Wrap(err, "decode config")
	}
	timeout, err := time.ParseDuration(cfg.Timeout)
	if err != nil {
		return 0, erero.Wrapf(err, "parse timeout in %s", name)
	}
	return timeout, nil
}

func main() {
	timeout, err := readTimeout("config.json", []byte(`{"timeout":"30"}`))
	if err != nil {
		return
	}
	fmt.Println(timeout)
}
