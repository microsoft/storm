package devops

import "strings"

var (
	dataEscapes     = strings.NewReplacer("%", "%AZP25", "\r", "%0D", "\n", "%0A")
	propertyEscapes = strings.NewReplacer("%", "%AZP25", "\r", "%0D", "\n", "%0A", ";", "%3B", "]", "%5D")
	groupEscapes    = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ", "##vso[", "##vso [", "##[", "## [")
)

func escapeData(value string) string {
	return dataEscapes.Replace(value)
}

func escapeProperty(value string) string {
	return propertyEscapes.Replace(value)
}

func formatGroupHeading(value string) string {
	return groupEscapes.Replace(value)
}
