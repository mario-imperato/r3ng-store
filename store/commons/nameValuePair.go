package commons

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

type NameValuePair struct {
	Name  string `json:"name,omitempty" bson:"name,omitempty" yaml:"name,omitempty"`
	Value string `json:"value,omitempty" bson:"value,omitempty" yaml:"value,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s NameValuePair) IsZero() bool {
	return s.Name == "" && s.Value == ""
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
