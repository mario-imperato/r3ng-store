package commons

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

type OrgInfo struct {
	Name             string    `json:"name,omitempty" bson:"name,omitempty" yaml:"name,omitempty"`
	Info             string    `json:"info,omitempty" bson:"info,omitempty" yaml:"info,omitempty"`
	Copyright        string    `json:"copyright,omitempty" bson:"copyright,omitempty" yaml:"copyright,omitempty"`
	PointsOfInterest ListOfPoi `json:"points_of_interest,omitempty" bson:"points_of_interest,omitempty" yaml:"points_of_interest,omitempty"`
	Contacts         []Contact `json:"contacts,omitempty" bson:"contacts,omitempty" yaml:"contacts,omitempty"`
	Pennant          string    `json:"pennant,omitempty" bson:"pennant,omitempty" yaml:"pennant,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s OrgInfo) IsZero() bool {
	return s.Name == "" && s.Info == "" && s.Copyright == "" && len(s.PointsOfInterest) == 0 && len(s.Contacts) == 0 && s.Pennant == ""
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
