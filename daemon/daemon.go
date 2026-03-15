package daemon

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	containerd "github.com/containerd/containerd/v2/client"
	"github.com/edwardsung/shipwright/container"
	"github.com/edwardsung/shipwright/image"
	"github.com/sirupsen/logrus"
	bolt "go.etcd.io/bbolt"
)

// Daemon is the main Shipwright daemon.
type Daemon struct {
	Config     *Config
	Client     *containerd.Client
	DB         *bolt.DB
	Containers *container.Manager
	Images     *image.Manager
	server     *http.Server
	log        *logrus.Entry
}

// New creates and initializes a new Daemon.
func New(cfg *Config) (*Daemon, error) {
	log := logrus.WithField("component", "daemon")

	if cfg.Debug {
		logrus.SetLevel(logrus.DebugLevel)
	}

	// Ensure data root exists.
	if err := os.MkdirAll(cfg.DataRoot, 0700); err != nil {
		return nil, fmt.Errorf("create data root: %w", err)
	}

	// Connect to containerd.
	log.WithField("socket", cfg.ContainerdSocket).Info("connecting to containerd")
	client, err := containerd.New(cfg.ContainerdSocket, containerd.WithDefaultNamespace(DefaultNamespace))
	if err != nil {
		return nil, fmt.Errorf("connect to containerd: %w", err)
	}

	// Open BoltDB.
	dbPath := filepath.Join(cfg.DataRoot, "shipwright.db")
	db, err := bolt.Open(dbPath, 0600, nil)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}

	// Initialize stores and managers.
	containerStore, err := container.NewStore(db)
	if err != nil {
		db.Close()
		client.Close()
		return nil, fmt.Errorf("init container store: %w", err)
	}

	d := &Daemon{
		Config:     cfg,
		Client:     client,
		DB:         db,
		Containers: container.NewManager(client, containerStore),
		Images:     image.NewManager(client, DefaultNamespace),
		log:        log,
	}

	return d, nil
}

// Run starts the daemon and blocks until shutdown.
func (d *Daemon) Run() error {
	// Remove stale socket file.
	os.Remove(d.Config.SocketPath)

	// Create Unix socket listener.
	listener, err := net.Listen("unix", d.Config.SocketPath)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", d.Config.SocketPath, err)
	}
	defer listener.Close()

	// Set socket permissions.
	if err := os.Chmod(d.Config.SocketPath, 0660); err != nil {
		return fmt.Errorf("chmod socket: %w", err)
	}

	router := d.setupRouter()
	d.server = &http.Server{Handler: router}

	// Graceful shutdown on SIGTERM/SIGINT.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	go func() {
		<-ctx.Done()
		d.log.Info("shutting down daemon")
		d.server.Close()
	}()

	d.log.WithField("socket", d.Config.SocketPath).Info("daemon listening")

	if err := d.server.Serve(listener); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("serve: %w", err)
	}

	return d.shutdown()
}

func (d *Daemon) shutdown() error {
	d.log.Info("cleaning up")
	d.DB.Close()
	d.Client.Close()
	return nil
}
