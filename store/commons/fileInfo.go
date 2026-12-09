package commons

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

type FileInfo struct {
	Ct        string        `json:"ct,omitempty" bson:"ct,omitempty" yaml:"ct,omitempty"`
	Wd        int32         `json:"wd,omitempty" bson:"wd,omitempty" yaml:"wd,omitempty"`
	Ht        int32         `json:"ht,omitempty" bson:"ht,omitempty" yaml:"ht,omitempty"`
	BucketKey BucketKeyPair `json:"bucket_key,omitempty" bson:"bucket_key,omitempty" yaml:"bucket_key,omitempty"`
	Url       string        `json:"url,omitempty" bson:"url,omitempty" yaml:"url,omitempty"`
	Role      string        `json:"role,omitempty" bson:"role,omitempty" yaml:"role,omitempty"`
	FileId    string        `json:"file_id,omitempty" bson:"file_id,omitempty" yaml:"file_id,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s FileInfo) IsZero() bool {
	return s.Ct == "" && s.Wd == 0 && s.Ht == 0 && s.BucketKey.IsZero() && s.Url == "" && s.Role == "" && s.FileId == ""
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
