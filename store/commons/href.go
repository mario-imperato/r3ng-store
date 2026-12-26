package commons

// @tpm-schematics:start-region("top-file-section")
const (
	ModeExternal = "external"
	ModeInternal = "internal"
	ModeNone     = "none"
)

// @tpm-schematics:end-region("top-file-section")

type Href struct {
	Caption string `json:"caption,omitempty" bson:"caption,omitempty" yaml:"caption,omitempty"`
	Mode    string `json:"mode,omitempty" bson:"mode,omitempty" yaml:"mode,omitempty"`
	PageBid string `json:"page_bid,omitempty" bson:"page_bid,omitempty" yaml:"page_bid,omitempty"`
	Url     string `json:"url,omitempty" bson:"url,omitempty" yaml:"url,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s Href) IsZero() bool {
	return s.Caption == "" && s.Mode == "" && s.PageBid == "" && s.Url == ""
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
