package assembler

import (
	"fmt"

	"x16/internal/tinyc_compiler/ast"
)

func (a *Assembler) assembleDeclaration(decl ast.Declaration) error {
	switch d := decl.(type) {
	case *ast.VariableDeclaration:
		return a.assembleVariableDeclaration(d)
	case *ast.FunctionDeclaration:
		return a.assembleFunctionDeclaration(d)
	default:
		return fmt.Errorf("cannot assemble declaration of type %T", decl)
	}
}

func (a *Assembler) assembleVariableDeclaration(decl *ast.VariableDeclaration) error {
	return fmt.Errorf("%w: global variable %q", errNotImplemented, decl.Name)
}

func (a *Assembler) assembleFunctionDeclaration(decl *ast.FunctionDeclaration) error {
	if decl.Body == nil {
		return fmt.Errorf("function %q has no body", decl.Name)
	}
	if err := a.assembleBlock(decl.Body); err != nil {
		return err
	}
	return fmt.Errorf("%w: function %q", errNotImplemented, decl.Name)
}
