package repository

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPypiProxyRepositoryPypiFieldOmitted(t *testing.T) {
	repo := PypiProxyRepository{
		Name:   "pypi-proxy",
		Online: true,
		Proxy: Proxy{
			RemoteURL: "https://pypi.org/",
		},
	}

	payload, err := json.Marshal(repo)
	assert.Nil(t, err)

	var body map[string]interface{}
	assert.Nil(t, json.Unmarshal(payload, &body))
	assert.NotContains(t, body, "pypi")
}

func TestPypiProxyRepositoryPypiIndexPathEmptyString(t *testing.T) {
	indexPath := ""
	repo := PypiProxyRepository{
		Name:   "flashinfer-proxy",
		Online: true,
		Proxy: Proxy{
			RemoteURL: "https://flashinfer.ai/whl",
		},
		Pypi: &PyPiProxyAPIRepository{
			IndexPath: &indexPath,
		},
	}

	payload, err := json.Marshal(repo)
	assert.Nil(t, err)

	var body map[string]interface{}
	assert.Nil(t, json.Unmarshal(payload, &body))
	pypi, ok := body["pypi"].(map[string]interface{})
	assert.True(t, ok, "pypi block must be present in the payload")
	assert.Contains(t, pypi, "indexPath")
	assert.Equal(t, "", pypi["indexPath"])
}

func TestPypiProxyRepositoryPypiIndexPathCustomPath(t *testing.T) {
	indexPath := "/custom/simple"
	repo := PypiProxyRepository{
		Name:   "custom-proxy",
		Online: true,
		Proxy: Proxy{
			RemoteURL: "https://example.com",
		},
		Pypi: &PyPiProxyAPIRepository{
			IndexPath: &indexPath,
		},
	}

	payload, err := json.Marshal(repo)
	assert.Nil(t, err)

	var body map[string]interface{}
	assert.Nil(t, json.Unmarshal(payload, &body))
	pypi := body["pypi"].(map[string]interface{})
	assert.Equal(t, "/custom/simple", pypi["indexPath"])
}

func TestPypiProxyRepositoryPypiSuffixRoundTrip(t *testing.T) {
	var repo PypiProxyRepository
	assert.Nil(t, json.Unmarshal([]byte(`{"name":"root-index","pypi":{"suffix":"","removeQuarantinedVersions":false}}`), &repo))
	assert.NotNil(t, repo.Pypi)
	assert.Equal(t, "", *repo.Pypi.GetIndexPath())

	payload, err := json.Marshal(repo)
	assert.Nil(t, err)

	var body map[string]interface{}
	assert.Nil(t, json.Unmarshal(payload, &body))
	pypi := body["pypi"].(map[string]interface{})
	assert.Equal(t, "", pypi["indexPath"])
	assert.NotContains(t, pypi, "suffix")
}

func TestPypiProxyRepositoryPypiIndexPathUnmarshal(t *testing.T) {
	var repo PypiProxyRepository
	assert.Nil(t, json.Unmarshal([]byte(`{"name":"default","pypi":{"indexPath":"/simple","removeQuarantined":false}}`), &repo))
	assert.Equal(t, "/simple", *repo.Pypi.GetIndexPath())
}
