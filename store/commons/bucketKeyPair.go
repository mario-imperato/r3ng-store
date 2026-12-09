package commons

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

type BucketKeyPair struct {
	Bucket string `json:"bucket,omitempty" bson:"bucket,omitempty" yaml:"bucket,omitempty"`
	Key    string `json:"key,omitempty" bson:"key,omitempty" yaml:"key,omitempty"`
	CType  string `json:"c_type,omitempty" bson:"c_type,omitempty" yaml:"c_type,omitempty"`
	AType  string `json:"a_type,omitempty" bson:"a_type,omitempty" yaml:"a_type,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s BucketKeyPair) IsZero() bool {
	return s.Bucket == "" && s.Key == "" && s.CType == "" && s.AType == ""
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
