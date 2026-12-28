package wsaa

import "fmt"

// ParseEnvironment returns the Environment that has the given name.
// It accepts "testing" and "production". Any other name gives an error.
func ParseEnvironment(name string) (Environment, error) {
	switch name {
	case "testing":
		return Testing, nil
	case "production":
		return Production, nil
	default:
		return 0, fmt.Errorf("wsaa: unknown environment %q", name)
	}
}
