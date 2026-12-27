package commons

import (
	"errors"
)

// @tpm-schematics:start-region("top-file-section")
const (
	HrefModeExternal = "external"
	HrefModeInternal = "internal"
	HrefModeNone     = "none"
)

// @tpm-schematics:end-region("top-file-section")

type Href struct {
	Caption string `json:"caption,omitempty" bson:"caption,omitempty" yaml:"caption,omitempty"`
	Mode    string `json:"mode,omitempty" bson:"mode,omitempty" yaml:"mode,omitempty"`
	Route   string `json:"route,omitempty" bson:"route,omitempty" yaml:"route,omitempty"`
	Url     string `json:"url,omitempty" bson:"url,omitempty" yaml:"url,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s Href) IsZero() bool {
	return s.Caption == "" && s.Mode == "" && s.Route == "" && s.Url == ""
}

// @tpm-schematics:start-region("bottom-file-section")

func NewHref(caption, mode, route, url string) (Href, error) {
	var err error
	hr := Href{Caption: caption, Mode: mode, Route: route, Url: url}

	switch hr.Mode {
	case HrefModeNone:
		hr.Route = ""
		hr.Url = ""
		hr.Caption = ""
	case HrefModeInternal:
		hr.Url = route
		if route == "" {
			err = errors.New("no route for internal link")
		}
	case HrefModeExternal:
		hr.Route = ""
		if url == "" {
			err = errors.New("no url for external link")
		}
	default:
		err = errors.New("invalid link mode")
	}

	return hr, err
}

// @tpm-schematics:end-region("bottom-file-section")
