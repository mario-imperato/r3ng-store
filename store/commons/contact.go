package commons

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

type Contact struct {
	Type  string `json:"type,omitempty" bson:"type,omitempty" yaml:"type,omitempty"`
	Info  string `json:"info,omitempty" bson:"info,omitempty" yaml:"info,omitempty"`
	Notes string `json:"notes,omitempty" bson:"notes,omitempty" yaml:"notes,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s Contact) IsZero() bool {
	return s.Type == "" && s.Info == "" && s.Notes == ""
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
