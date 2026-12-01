package repository

import "encoding/json"

type PypiGroupRepository struct {
	Name    string `json:"name"`
	Online  bool   `json:"online"`
	Group   `json:"group"`
	Storage `json:"storage"`
}

type PypiHostedRepository struct {
	Name    string        `json:"name"`
	Online  bool          `json:"online"`
	Storage HostedStorage `json:"storage"`

	*Cleanup   `json:"cleanup,omitempty"`
	*Component `json:"component,omitempty"`
}

type PypiProxyRepository struct {
	Name          string `json:"name"`
	Online        bool   `json:"online"`
	Storage       `json:"storage"`
	Proxy         `json:"proxy"`
	NegativeCache `json:"negativeCache"`
	HTTPClient    `json:"httpClient"`

	RoutingRule     *string                 `json:"routingRule,omitempty"`
	RoutingRuleName *string                 `json:"routingRuleName,omitempty"`
	Pypi            *PyPiProxyAPIRepository `json:"pypi,omitempty"`
	*Cleanup        `json:"cleanup,omitempty"`
}

// PyPiProxyAPIRepository contains data of proxy repositories of format PyPI
type PyPiProxyAPIRepository struct {
	// Path of the index on the remote, empty when served from the root URL
	IndexPath *string `json:"indexPath,omitempty"`
	// Same setting as IndexPath, returned under this name by newer Nexus versions (e.g. 3.98)
	Suffix *string `json:"suffix,omitempty"`
}

// GetIndexPath returns the configured index path, whichever field Nexus returned it in
func (p PyPiProxyAPIRepository) GetIndexPath() *string {
	if p.IndexPath != nil {
		return p.IndexPath
	}
	return p.Suffix
}

// MarshalJSON always sends indexPath: older Nexus versions ignore suffix and newer
// versions normalize an empty suffix to "/simple", while both accept indexPath
func (p PyPiProxyAPIRepository) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		IndexPath *string `json:"indexPath,omitempty"`
	}{p.GetIndexPath()})
}
