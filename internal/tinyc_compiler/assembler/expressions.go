package assembler

import (
	"fmt"

	"x16/internal/tinyc_compiler/ast"
)

func (a *Assembler) assembleExpression(expr ast.Expression) error {
	switch e := expr.(type) {
	case *ast.Identifier:
		return a.assembleIdentifier(e)
	case *ast.IntegerLiteral:
		return a.assembleIntegerLiteral(e)
	case *ast.CharacterLiteral:
		return a.assembleCharacterLiteral(e)
	case *ast.StringLiteral:
		return a.assembleStringLiteral(e)
	case *ast.BinaryExpression:
		return a.assembleBinaryExpression(e)
	case *ast.UnaryExpression:
		return a.assembleUnaryExpression(e)
	case *ast.CallExpression:
		return a.assembleCallExpression(e)
	case *ast.IndexExpression:
		return a.assembleIndexExpression(e)
	default:
		return fmt.Errorf("cannot assemble expression of type %T", expr)
	}
}

// Expression emitters should leave their result in the accumulator.
func (a *Assembler) assembleIdentifier(*ast.Identifier) error {
	return fmt.Errorf("%w: identifier", errNotImplemented)
}

func (a *Assembler) assembleIntegerLiteral(*ast.IntegerLiteral) error {
	return fmt.Errorf("%w: integer literal", errNotImplemented)
}

func (a *Assembler) assembleCharacterLiteral(*ast.CharacterLiteral) error {
	return fmt.Errorf("%w: character literal", errNotImplemented)
}

func (a *Assembler) assembleStringLiteral(*ast.StringLiteral) error {
	return fmt.Errorf("%w: string literal", errNotImplemented)
}

func (a *Assembler) assembleBinaryExpression(*ast.BinaryExpression) error {
	return fmt.Errorf("%w: binary expression", errNotImplemented)
}

func (a *Assembler) assembleUnaryExpression(*ast.UnaryExpression) error {
	return fmt.Errorf("%w: unary expression", errNotImplemented)
}

func (a *Assembler) assembleCallExpression(*ast.CallExpression) error {
	return fmt.Errorf("%w: call expression", errNotImplemented)
}

func (a *Assembler) assembleIndexExpression(*ast.IndexExpression) error {
	return fmt.Errorf("%w: index expression", errNotImplemented)
}
