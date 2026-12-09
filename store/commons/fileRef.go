package commons

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

type FileRef struct {
	Caption     string `json:"caption,omitempty" bson:"caption,omitempty" yaml:"caption,omitempty"`
	Ct          string `json:"ct,omitempty" bson:"ct,omitempty" yaml:"ct,omitempty"`
	PrimaryUrl  string `json:"primary_url,omitempty" bson:"primary_url,omitempty" yaml:"primary_url,omitempty"`
	Role        string `json:"role,omitempty" bson:"role,omitempty" yaml:"role,omitempty"`
	FileSetId   string `json:"file_set_id,omitempty" bson:"file_set_id,omitempty" yaml:"file_set_id,omitempty"`
	NumVariants int32  `json:"num_variants,omitempty" bson:"num_variants,omitempty" yaml:"num_variants,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s FileRef) IsZero() bool {
	return s.Caption == "" && s.Ct == "" && s.PrimaryUrl == "" && s.Role == "" && s.FileSetId == "" && s.NumVariants == 0
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
