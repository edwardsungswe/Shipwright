package types

import "time"

// ContainerCreateRequest is the request body for creating a container.
type ContainerCreateRequest struct {
	Image   string            `json:"image"`
	Name    string            `json:"name,omitempty"`
	Command []string          `json:"command,omitempty"`
	Env     []string          `json:"env,omitempty"`
	Volumes []string          `json:"volumes,omitempty"`
	Ports   []string          `json:"ports,omitempty"`
	Tty     bool              `json:"tty,omitempty"`
	Labels  map[string]string `json:"labels,omitempty"`
}

// ContainerCreateResponse is returned after creating a container.
type ContainerCreateResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ContainerInfo represents a container's metadata.
type ContainerInfo struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Image     string            `json:"image"`
	Command   []string          `json:"command,omitempty"`
	State     string            `json:"state"`
	Pid       uint32            `json:"pid,omitempty"`
	ExitCode  int               `json:"exit_code,omitempty"`
	Env       []string          `json:"env,omitempty"`
	Volumes   []string          `json:"volumes,omitempty"`
	Ports     []string          `json:"ports,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	StartedAt *time.Time        `json:"started_at,omitempty"`
	StoppedAt *time.Time        `json:"stopped_at,omitempty"`
}

// ContainerStopRequest contains options for stopping a container.
type ContainerStopRequest struct {
	Timeout int `json:"timeout,omitempty"`
}

// ContainerRemoveOptions contains options for removing a container.
type ContainerRemoveOptions struct {
	Force         bool `json:"force,omitempty"`
	RemoveVolumes bool `json:"remove_volumes,omitempty"`
}

// ContainerListOptions contains options for listing containers.
type ContainerListOptions struct {
	All bool `json:"all,omitempty"`
}
