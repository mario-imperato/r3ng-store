package commons

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

type FileRef struct {
	Caption     string `json:"caption,omitempty" bson:"caption,omitempty" yaml:"caption,omitempty"`
	Info        string `json:"info,omitempty" bson:"info,omitempty" yaml:"info,omitempty"`
	Ct          string `json:"ct,omitempty" bson:"ct,omitempty" yaml:"ct,omitempty"`
	Url         string `json:"url,omitempty" bson:"url,omitempty" yaml:"url,omitempty"`
	Role        string `json:"role,omitempty" bson:"role,omitempty" yaml:"role,omitempty"`
	FileSetId   string `json:"file_set_id,omitempty" bson:"file_set_id,omitempty" yaml:"file_set_id,omitempty"`
	NumVariants int32  `json:"num_variants,omitempty" bson:"num_variants,omitempty" yaml:"num_variants,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s FileRef) IsZero() bool {
	return s.Caption == "" && s.Info == "" && s.Ct == "" && s.Url == "" && s.Role == "" && s.FileSetId == "" && s.NumVariants == 0
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
