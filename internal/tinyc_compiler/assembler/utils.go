package assembler

import (
	"errors"
	"fmt"
)

var errNotImplemented = errors.New("assembly emission not implemented")

type symbolKind uint8

const (
	globalSymbol symbolKind = iota
	functionSymbol
)

type symbol struct {
	label string
	kind  symbolKind
	arity int
}

type scopeFrame struct {
	locals map[string]localSymbol
}

type localSymbol struct {
	stackDepth int
}

func (a *Assembler) enterScope() {
	a.scopes = append(a.scopes, scopeFrame{
		locals: make(map[string]localSymbol),
	})
}

func (a *Assembler) exitScope() {
	a.scopes = a.scopes[:len(a.scopes)-1]
}

func (a *Assembler) appendText(format string, args ...any) {
	fmt.Fprintf(&a.output.text, format+"\n", args...)
}

func (a *Assembler) appendRuntime(format string, args ...any) {
	fmt.Fprintf(&a.output.runtime, format+"\n", args...)
}

func (a *Assembler) appendData(format string, args ...any) {
	fmt.Fprintf(&a.output.data, format+"\n", args...)
}

func (a *Assembler) appendPrologue(format string, args ...any) {
	fmt.Fprintf(&a.output.prologue, format+"\n", args...)
}

func (a *Assembler) lookupSymbol(name string) (symbol, bool) {
	entry, ok := a.symbols[name]
	return entry, ok
}

func (a *Assembler) declareLocal(name string, local localSymbol) error {
	if len(a.scopes) == 0 {
		return fmt.Errorf("cannot declare local %q outside a scope", name)
	}

	current := &a.scopes[len(a.scopes)-1]
	if _, exists := current.locals[name]; exists {
		return fmt.Errorf("duplicate local declaration %q", name)
	}
	current.locals[name] = local
	return nil
}

func (a *Assembler) lookupLocal(name string) (localSymbol, bool) {
	for i := len(a.scopes) - 1; i >= 0; i-- {
		if local, ok := a.scopes[i].locals[name]; ok {
			return local, true
		}
	}
	return localSymbol{}, false
}
