package commons

// @tpm-schematics:start-region("top-file-section")
import (
	"errors"
	"fmt"
	"strings"
)

const (
	HrefModeExternal = "external"
	HrefModeInternal = "internal"
	HrefModeNone     = "none"
)

// @tpm-schematics:end-region("top-file-section")

type Href struct {
	Caption     string          `json:"caption,omitempty" bson:"caption,omitempty" yaml:"caption,omitempty"`
	Mode        string          `json:"mode,omitempty" bson:"mode,omitempty" yaml:"mode,omitempty"`
	Route       string          `json:"route,omitempty" bson:"route,omitempty" yaml:"route,omitempty"`
	Url         string          `json:"url,omitempty" bson:"url,omitempty" yaml:"url,omitempty"`
	QueryParams []NameValuePair `json:"query_params,omitempty" bson:"query_params,omitempty" yaml:"query_params,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s Href) IsZero() bool {
	return s.Caption == "" && s.Mode == "" && s.Route == "" && s.Url == "" && len(s.QueryParams) == 0
}

// @tpm-schematics:start-region("bottom-file-section")

func NewHref(caption, mode, route, url string, queryParams []NameValuePair) (Href, error) {
	var err error
	hr := Href{Caption: caption, Mode: mode, Route: route, Url: url}

	switch hr.Mode {
	case HrefModeNone:
		hr.Route = ""
		hr.Url = ""
		hr.Caption = ""
		hr.QueryParams = nil
	case HrefModeInternal:
		if route == "" {
			err = errors.New("no route for internal link")
		}
		hr.Url = route
		var sb strings.Builder
		sb.WriteString(route)
		for i, param := range queryParams {
			if param.Name == "" || param.Value == "" {
				continue
			}

			hr.QueryParams = append(hr.QueryParams, param)
			if i == 0 {
				sb.WriteString("?")
			} else {
				sb.WriteString("&")
			}

			sb.WriteString(fmt.Sprintf("%s=%s", param.Name, param.Value))
		}
		hr.Url = sb.String()
	case HrefModeExternal:
		hr.Route = ""
		hr.QueryParams = nil
		if url == "" {
			err = errors.New("no url for external link")
		}
	default:
		err = errors.New("invalid link mode")
	}

	return hr, err
}

// @tpm-schematics:end-region("bottom-file-section")
