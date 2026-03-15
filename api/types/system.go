package types

// VersionResponse is returned by the version endpoint.
type VersionResponse struct {
	Version   string `json:"version"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

// InfoResponse is returned by the info endpoint.
type InfoResponse struct {
	Containers        int    `json:"containers"`
	ContainersRunning int    `json:"containers_running"`
	ContainersStopped int    `json:"containers_stopped"`
	Images            int    `json:"images"`
	ServerVersion     string `json:"server_version"`
	ContainerdVersion string `json:"containerd_version,omitempty"`
	DataRoot          string `json:"data_root"`
}
