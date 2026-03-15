package daemon

const (
	// DefaultSocketPath is the default Unix socket path for the daemon.
	DefaultSocketPath = "/var/run/shipwright.sock"
	// DefaultContainerdSocket is the default containerd socket path.
	DefaultContainerdSocket = "/run/containerd/containerd.sock"
	// DefaultDataRoot is the default data directory.
	DefaultDataRoot = "/var/lib/shipwright"
	// DefaultNamespace is the containerd namespace used by Shipwright.
	DefaultNamespace = "shipwright"
)

// Config holds daemon configuration.
type Config struct {
	SocketPath       string
	ContainerdSocket string
	DataRoot         string
	Debug            bool
}

// DefaultConfig returns a Config with default values.
func DefaultConfig() *Config {
	return &Config{
		SocketPath:       DefaultSocketPath,
		ContainerdSocket: DefaultContainerdSocket,
		DataRoot:         DefaultDataRoot,
	}
}
