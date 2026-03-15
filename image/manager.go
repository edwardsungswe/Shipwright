package image

import (
	"context"
	"fmt"

	containerd "github.com/containerd/containerd/v2/client"
	"github.com/containerd/containerd/v2/pkg/namespaces"
	"github.com/edwardsung/shipwright/api/types"
	"github.com/sirupsen/logrus"
)

// Manager handles image operations via containerd.
type Manager struct {
	client    *containerd.Client
	namespace string
	log       *logrus.Entry
}

// NewManager creates a new image manager.
func NewManager(client *containerd.Client, namespace string) *Manager {
	return &Manager{
		client:    client,
		namespace: namespace,
		log:       logrus.WithField("component", "image-manager"),
	}
}

func (m *Manager) nsCtx(ctx context.Context) context.Context {
	return namespaces.WithNamespace(ctx, m.namespace)
}


// Pull downloads an image from a registry.
func (m *Manager) Pull(ctx context.Context, reference string) (*types.ImageInfo, error) {
	ref := NormalizeRef(reference)
	m.log.WithField("ref", ref).Info("pulling image")

	image, err := m.client.Pull(ctx, ref,
		containerd.WithPullUnpack,
	)
	if err != nil {
		return nil, fmt.Errorf("pull image %s: %w", ref, err)
	}

	size, err := image.Size(ctx)
	if err != nil {
		m.log.WithError(err).Warn("failed to get image size")
	}

	info := &types.ImageInfo{
		ID:        image.Target().Digest.String(),
		Reference: image.Name(),
		Size:      size,
		CreatedAt: image.Metadata().CreatedAt,
	}

	m.log.WithField("ref", ref).Info("image pulled")
	return info, nil
}

// List returns all local images.
func (m *Manager) List(ctx context.Context) ([]types.ImageInfo, error) {
	images, err := m.client.ListImages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list images: %w", err)
	}

	var result []types.ImageInfo
	for _, img := range images {
		size, _ := img.Size(ctx)
		result = append(result, types.ImageInfo{
			ID:        img.Target().Digest.String(),
			Reference: img.Name(),
			Size:      size,
			CreatedAt: img.Metadata().CreatedAt,
		})
	}
	return result, nil
}

// Remove deletes an image.
func (m *Manager) Remove(ctx context.Context, reference string) error {
	ref := NormalizeRef(reference)
	if err := m.client.ImageService().Delete(ctx, ref); err != nil {
		return fmt.Errorf("remove image %s: %w", ref, err)
	}
	m.log.WithField("ref", ref).Info("image removed")
	return nil
}

// Get retrieves an image by reference.
func (m *Manager) Get(ctx context.Context, reference string) (*types.ImageInfo, error) {
	ref := NormalizeRef(reference)
	image, err := m.client.GetImage(ctx, ref)
	if err != nil {
		return nil, fmt.Errorf("image not found: %s: %w", ref, err)
	}
	size, _ := image.Size(ctx)
	return &types.ImageInfo{
		ID:        image.Target().Digest.String(),
		Reference: image.Name(),
		Size:      size,
		CreatedAt: image.Metadata().CreatedAt,
	}, nil
}
