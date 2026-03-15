package main

import (
	"flag"
	"os"

	"github.com/edwardsung/shipwright/daemon"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg := daemon.DefaultConfig()

	flag.StringVar(&cfg.SocketPath, "socket", cfg.SocketPath, "daemon Unix socket path")
	flag.StringVar(&cfg.ContainerdSocket, "containerd", cfg.ContainerdSocket, "containerd socket path")
	flag.StringVar(&cfg.DataRoot, "data-root", cfg.DataRoot, "daemon data directory")
	flag.BoolVar(&cfg.Debug, "debug", false, "enable debug logging")
	flag.Parse()

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	d, err := daemon.New(cfg)
	if err != nil {
		logrus.WithError(err).Fatal("failed to initialize daemon")
	}

	logrus.Info("starting shipwrightd")
	if err := d.Run(); err != nil {
		logrus.WithError(err).Fatal("daemon exited with error")
		os.Exit(1)
	}
}
