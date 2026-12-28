package wsaa

// IsProduction reports whether the environment is Production.
// It returns false for Testing and for an unknown environment.
func (e Environment) IsProduction() bool {
	return e == Production
}
