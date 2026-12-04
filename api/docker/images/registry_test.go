package images

import (
	"testing"

	portainer "github.com/portainer/portainer/api"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindBestMatchNeedAuthRegistry(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	t.Run("", func(t *testing.T) {
		image := "USERNAME/nginx:latest"
		registries := []portainer.Registry{createNewRegistry("docker.io", "USERNAME", false),
			createNewRegistry("hub-mirror.c.163.com", "", false)}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.False(r.Authentication)
		is.Equal("docker.io", r.URL)
	})

	t.Run("", func(t *testing.T) {
		image := "USERNAME/nginx:latest"
		registries := []portainer.Registry{createNewRegistry("docker.io", "", false),
			createNewRegistry("hub-mirror.c.163.com", "USERNAME", false)}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.False(r.Authentication)
		is.Equal("docker.io", r.URL)
	})

	t.Run("", func(t *testing.T) {
		image := "docker.io/<USERNAME>/nginx:latest"
		registries := []portainer.Registry{createNewRegistry("docker.io", "USERNAME", true),
			createNewRegistry("hub-mirror.c.163.com", "", false)}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.True(r.Authentication)
		is.Equal("docker.io", r.URL)
	})

	t.Run("", func(t *testing.T) {
		image := "portainer/portainer-ee:latest"
		registries := []portainer.Registry{createNewRegistry("docker.io", "", true)}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.True(r.Authentication)
		is.Equal("docker.io", r.URL)
	})
}

func TestFindBestMatchRegistryCachesResult(t *testing.T) {
	t.Parallel()

	repository := "caching-test/nginx:latest"
	registries := []portainer.Registry{createNewRegistry("docker.io", "", true)}

	r, err := findBestMatchRegistry(repository, registries)
	require.NoError(t, err)

	cached, err := cachedRegistry(repository)
	require.NoError(t, err)
	require.Equal(t, r.URL, cached.URL)
	require.Equal(t, r.Authentication, cached.Authentication)
}

func TestFindBestMatchRegistryGithubOrganisation(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	t.Run("organisation registry listed first wins over personal registry", func(t *testing.T) {
		image := "ghcr.io/org-a/issue-app:latest"
		registries := []portainer.Registry{createNewGithubRegistry("org-a"), createNewGithubRegistry("")}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.True(r.Github.UseOrganisation)
		is.Equal("org-a", r.Github.OrganisationName)
	})

	t.Run("organisation registry listed last wins over personal registry", func(t *testing.T) {
		image := "ghcr.io/org-a/reverse-app:latest"
		registries := []portainer.Registry{createNewGithubRegistry(""), createNewGithubRegistry("org-a")}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.True(r.Github.UseOrganisation)
		is.Equal("org-a", r.Github.OrganisationName)
	})

	t.Run("organisation is compared case-insensitively", func(t *testing.T) {
		image := "ghcr.io/org-a/case-app:latest"
		registries := []portainer.Registry{createNewGithubRegistry("Org-A"), createNewGithubRegistry("")}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.True(r.Github.UseOrganisation)
		is.Equal("Org-A", r.Github.OrganisationName)
	})

	t.Run("organisation must match a whole path segment", func(t *testing.T) {
		image := "ghcr.io/org-a/segment-app:latest"
		registries := []portainer.Registry{createNewGithubRegistry("org"), createNewGithubRegistry("")}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.False(r.Github.UseOrganisation)
	})

	t.Run("organisation registry is not chosen by URL alone when no organisation matches", func(t *testing.T) {
		image := "ghcr.io/someone-else/fallback-app:latest"
		registries := []portainer.Registry{createNewGithubRegistry("org-a"), createNewGithubRegistry("")}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.False(r.Github.UseOrganisation)
	})

	t.Run("falls back to last URL match when all matching registries use other organisations", func(t *testing.T) {
		image := "ghcr.io/someone-else/other-orgs-app:latest"
		registries := []portainer.Registry{createNewGithubRegistry("org-a"), createNewGithubRegistry("org-b")}
		r, err := findBestMatchRegistry(image, registries)
		require.NoError(t, err)
		is.NotNil(r)
		is.Equal("org-b", r.Github.OrganisationName)
	})
}

func createNewGithubRegistry(organisation string) portainer.Registry {
	registry := portainer.Registry{
		URL:  "ghcr.io",
		Type: portainer.GithubRegistry,
	}

	if organisation != "" {
		registry.Github = portainer.GithubRegistryData{
			UseOrganisation:  true,
			OrganisationName: organisation,
		}
	}

	return registry
}

func createNewRegistry(domain, username string, auth bool) portainer.Registry {
	registry := portainer.Registry{
		URL:            domain,
		Authentication: auth,
		Username:       username,
	}

	if domain == "docker.io" {
		registry.Type = portainer.DockerHubRegistry
	}

	return registry
}
