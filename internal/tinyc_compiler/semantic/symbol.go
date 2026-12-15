package semantic

type SymbolKind uint8

const (
	SYMBOL_VARIABLE SymbolKind = iota
	SYMBOL_CONSTANT
	SYMBOL_FUNCTION
)

type Symbol struct {
	Name string
	Kind SymbolKind
}
