package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"rpi-server/rpi"
)

func main() {
	if err := run(os.Args); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

type Config struct {
	path string
	dev  bool
}

func parse(args []string) (Config, error) {
	var cfg Config

	flags := flag.NewFlagSet(args[0], flag.ExitOnError)

	flags.StringVar(&cfg.path, "path", "/dev/input/event0", "path to the event device")
	flags.BoolVar(&cfg.dev, "dev", false, "run locally without Raspberry Pi hardware, using simulated data")

	return cfg, flags.Parse(args[1:])
}

func run(args []string) error {
	cfg, err := parse(args)
	if err != nil {
		return err
	}

	logger := log.New(os.Stdout, "", 0)

	return rpi.Run(cfg.path, cfg.dev, logger)
}
