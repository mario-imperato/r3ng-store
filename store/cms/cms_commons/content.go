package cms_commons

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

type Content struct {
	Lang     string `json:"lang,omitempty" bson:"lang,omitempty" yaml:"lang,omitempty"`
	Title    string `json:"title,omitempty" bson:"title,omitempty" yaml:"title,omitempty"`
	SubTitle string `json:"sub_title,omitempty" bson:"sub_title,omitempty" yaml:"sub_title,omitempty"`
	Excerpt  string `json:"excerpt,omitempty" bson:"excerpt,omitempty" yaml:"excerpt,omitempty"`
	Text     string `json:"text,omitempty" bson:"text,omitempty" yaml:"text,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s Content) IsZero() bool {
	return s.Lang == "" && s.Title == "" && s.SubTitle == "" && s.Excerpt == "" && s.Text == ""
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
