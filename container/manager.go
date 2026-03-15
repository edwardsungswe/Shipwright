package container

import (
	"context"
	"fmt"
	"syscall"
	"time"

	containerd "github.com/containerd/containerd/v2/client"
	"github.com/containerd/containerd/v2/pkg/cio"
	"github.com/containerd/containerd/v2/pkg/oci"
	"github.com/edwardsung/shipwright/api/types"
	"github.com/edwardsung/shipwright/image"
	"github.com/edwardsung/shipwright/pkg/idgen"
	"github.com/edwardsung/shipwright/pkg/namesgenerator"
	"github.com/sirupsen/logrus"
)

// Manager handles container lifecycle operations.
type Manager struct {
	client *containerd.Client
	store  *Store
	log    *logrus.Entry
}

// NewManager creates a new container manager.
func NewManager(client *containerd.Client, store *Store) *Manager {
	return &Manager{
		client: client,
		store:  store,
		log:    logrus.WithField("component", "container-manager"),
	}
}

// Create creates a new container without starting it.
func (m *Manager) Create(ctx context.Context, req *types.ContainerCreateRequest) (*types.ContainerInfo, error) {
	id := idgen.Generate()
	name := req.Name
	if name == "" {
		name = namesgenerator.Random()
	}

	// Resolve the image.
	ref := image.NormalizeRef(req.Image)
	img, err := m.client.GetImage(ctx, ref)
	if err != nil {
		return nil, fmt.Errorf("image not found: %s: %w", req.Image, err)
	}

	// Build OCI spec options.
	specOpts := []oci.SpecOpts{
		oci.WithImageConfig(img),
		oci.WithDefaultPathEnv,
	}

	if len(req.Command) > 0 {
		specOpts = append(specOpts, oci.WithProcessArgs(req.Command...))
	}

	if len(req.Env) > 0 {
		specOpts = append(specOpts, oci.WithEnv(req.Env))
	}

	if req.Tty {
		specOpts = append(specOpts, oci.WithTTY)
	}

	// Create the containerd container.
	container, err := m.client.NewContainer(ctx, id,
		containerd.WithImage(img),
		containerd.WithNewSnapshot(id+"-rootfs", img),
		containerd.WithNewSpec(specOpts...),
	)
	if err != nil {
		return nil, fmt.Errorf("create container: %w", err)
	}

	now := time.Now()
	info := &types.ContainerInfo{
		ID:        container.ID(),
		Name:      name,
		Image:     req.Image,
		Command:   req.Command,
		State:     "created",
		Env:       req.Env,
		Volumes:   req.Volumes,
		Ports:     req.Ports,
		Labels:    req.Labels,
		CreatedAt: now,
	}

	if err := m.store.Put(info); err != nil {
		// Clean up the containerd container if store fails.
		container.Delete(ctx)
		return nil, fmt.Errorf("store container metadata: %w", err)
	}

	m.log.WithFields(logrus.Fields{"id": idgen.Truncate(id), "name": name}).Info("container created")
	return info, nil
}

// Start starts a created or stopped container.
func (m *Manager) Start(ctx context.Context, idOrName string) error {
	info, err := m.store.Get(idOrName)
	if err != nil {
		return err
	}

	if info.State == "running" {
		return fmt.Errorf("container %s is already running", idOrName)
	}

	container, err := m.client.LoadContainer(ctx, info.ID)
	if err != nil {
		return fmt.Errorf("load container: %w", err)
	}

	// Create and start the task.
	task, err := container.NewTask(ctx, cio.NewCreator(cio.WithStdio))
	if err != nil {
		return fmt.Errorf("create task: %w", err)
	}

	if err := task.Start(ctx); err != nil {
		task.Delete(ctx)
		return fmt.Errorf("start task: %w", err)
	}

	now := time.Now()
	info.State = "running"
	info.StartedAt = &now
	info.Pid = task.Pid()
	if err := m.store.Put(info); err != nil {
		return fmt.Errorf("update container state: %w", err)
	}

	m.log.WithField("id", idgen.Truncate(info.ID)).Info("container started")
	return nil
}

// Stop stops a running container.
func (m *Manager) Stop(ctx context.Context, idOrName string, timeout int) error {
	info, err := m.store.Get(idOrName)
	if err != nil {
		return err
	}

	if info.State != "running" {
		return fmt.Errorf("container %s is not running", idOrName)
	}

	container, err := m.client.LoadContainer(ctx, info.ID)
	if err != nil {
		return fmt.Errorf("load container: %w", err)
	}

	task, err := container.Task(ctx, nil)
	if err != nil {
		return fmt.Errorf("get task: %w", err)
	}

	// Wait channel for task exit.
	exitCh, err := task.Wait(ctx)
	if err != nil {
		return fmt.Errorf("wait task: %w", err)
	}

	// Send SIGTERM.
	if err := task.Kill(ctx, syscall.SIGTERM); err != nil {
		m.log.WithError(err).Warn("failed to send SIGTERM, trying SIGKILL")
	}

	// Wait for graceful exit or force kill after timeout.
	if timeout <= 0 {
		timeout = 10
	}
	select {
	case <-exitCh:
		// Exited gracefully.
	case <-time.After(time.Duration(timeout) * time.Second):
		m.log.WithField("id", idgen.Truncate(info.ID)).Warn("timeout reached, sending SIGKILL")
		if err := task.Kill(ctx, syscall.SIGKILL); err != nil {
			return fmt.Errorf("kill task: %w", err)
		}
		<-exitCh
	}

	// Delete the task (not the container).
	if _, err := task.Delete(ctx); err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	now := time.Now()
	info.State = "stopped"
	info.StoppedAt = &now
	info.Pid = 0
	if err := m.store.Put(info); err != nil {
		return fmt.Errorf("update container state: %w", err)
	}

	m.log.WithField("id", idgen.Truncate(info.ID)).Info("container stopped")
	return nil
}

// Remove removes a container.
func (m *Manager) Remove(ctx context.Context, idOrName string, force bool) error {
	info, err := m.store.Get(idOrName)
	if err != nil {
		return err
	}

	if info.State == "running" {
		if !force {
			return fmt.Errorf("container %s is running, use force to remove", idOrName)
		}
		if err := m.Stop(ctx, info.ID, 5); err != nil {
			m.log.WithError(err).Warn("failed to stop container during force remove")
		}
	}

	container, err := m.client.LoadContainer(ctx, info.ID)
	if err != nil {
		// Container might not exist in containerd, just clean up store.
		m.log.WithError(err).Warn("container not found in containerd, cleaning up metadata")
	} else {
		if err := container.Delete(ctx, containerd.WithSnapshotCleanup); err != nil {
			m.log.WithError(err).Warn("failed to delete containerd container")
		}
	}

	if err := m.store.Delete(info.ID); err != nil {
		return fmt.Errorf("delete container metadata: %w", err)
	}

	m.log.WithField("id", idgen.Truncate(info.ID)).Info("container removed")
	return nil
}

// List returns containers.
func (m *Manager) List(ctx context.Context, all bool) ([]types.ContainerInfo, error) {
	return m.store.List(all)
}

// Inspect returns detailed info about a container.
func (m *Manager) Inspect(ctx context.Context, idOrName string) (*types.ContainerInfo, error) {
	return m.store.Get(idOrName)
}

// Run creates and starts a container, optionally waiting for it to exit.
func (m *Manager) Run(ctx context.Context, req *types.ContainerCreateRequest, detach bool) (*types.ContainerInfo, error) {
	info, err := m.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	if err := m.Start(ctx, info.ID); err != nil {
		m.Remove(ctx, info.ID, true)
		return nil, err
	}

	// Re-fetch to get updated state.
	info, err = m.store.Get(info.ID)
	if err != nil {
		return nil, err
	}

	if !detach {
		// Wait for container to exit.
		container, err := m.client.LoadContainer(ctx, info.ID)
		if err != nil {
			return info, nil
		}
		task, err := container.Task(ctx, nil)
		if err != nil {
			return info, nil
		}
		exitCh, err := task.Wait(ctx)
		if err != nil {
			return info, nil
		}
		status := <-exitCh
		exitCode := int(status.ExitCode())

		task.Delete(ctx)

		now := time.Now()
		info.State = "stopped"
		info.StoppedAt = &now
		info.ExitCode = exitCode
		info.Pid = 0
		m.store.Put(info)
	}

	return info, nil
}
