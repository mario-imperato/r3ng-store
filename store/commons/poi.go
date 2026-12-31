package commons

import "github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/geojson"

// @tpm-schematics:start-region("top-file-section")

type ListOfPoi []Poi

// @tpm-schematics:end-region("top-file-section")

type Poi struct {
	Type     string           `json:"type,omitempty" bson:"type,omitempty" yaml:"type,omitempty"`
	Country  BidTextPair      `json:"country" bson:"country,omitempty" yaml:"country,omitempty"`
	ZipCode  string           `json:"zip_code,omitempty" bson:"zip_code,omitempty" yaml:"zip_code,omitempty"`
	Townhall BidTextPair      `json:"townhall" bson:"townhall,omitempty" yaml:"townhall,omitempty"`
	County   BidTextPair      `json:"county" bson:"county,omitempty" yaml:"county,omitempty"`
	Address  string           `json:"address,omitempty" bson:"address,omitempty" yaml:"address,omitempty"`
	Location geojson.GeoPoint `json:"location" bson:"location,omitempty" yaml:"location,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s Poi) IsZero() bool {
	return s.Type == "" && s.Country.IsZero() && s.ZipCode == "" && s.Townhall.IsZero() && s.County.IsZero() && s.Address == "" && s.Location.IsZero()
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
