package update

import "regexp"

// build/config.yml holds the version as info.version, the only key indented
// once that is called "version" (the top-level one is the file format).
var configVersionRe = regexp.MustCompile(`(?m)^(  version:\s*)"([^"]*)"`)

// ConfigVersion returns info.version from build/config.yml, "" if missing.
func ConfigVersion(config []byte) string {
	m := configVersionRe.FindSubmatch(config)
	if m == nil {
		return ""
	}
	return string(m[2])
}

// SetConfigVersion returns config with info.version set to version.
func SetConfigVersion(config []byte, version string) []byte {
	return configVersionRe.ReplaceAll(config, []byte(`${1}"`+version+`"`))
}
