package constants

// Gender is the child profile gender enum. Identity does not enforce an age
// limit; eligibility belongs to the Experience module.
type Gender string

const (
	GenderMale        Gender = "MALE"
	GenderFemale      Gender = "FEMALE"
	GenderOther       Gender = "OTHER"
	GenderUnspecified Gender = "UNSPECIFIED"
)

// IsValid reports whether the gender is one of the approved values.
func (g Gender) IsValid() bool {
	switch g {
	case GenderMale, GenderFemale, GenderOther, GenderUnspecified:
		return true
	default:
		return false
	}
}
