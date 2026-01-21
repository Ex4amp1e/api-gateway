package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	ListenOn          string        `default:"8080" desc:"http port to listen and serve" required:"true" split_words:"true"`
	GatewayTimeout    time.Duration `default:"60s" desc:"504 gateway timeout for all server requests" required:"true" split_words:"true"`
	ReadHeaderTimeout time.Duration `default:"5s" desc:"read header timeout for http server" required:"true" split_words:"true"`
	ShutdownTimeout   time.Duration `default:"10s" desc:"graceful shutdown timeout to stop http server" required:"true" split_words:"true"`
}

func (c *Config) Process() error {
	if err := envconfig.Usage("", c); err != nil {
		return err
	}
	return envconfig.Process("", c)
}
