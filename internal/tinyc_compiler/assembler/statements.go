package assembler

import (
	"fmt"

	"x16/internal/tinyc_compiler/ast"
)

func (a *Assembler) assembleBlock(block *ast.BlockStatement) error {
	a.enterScope()
	defer a.exitScope()

	for _, statement := range block.Statements {
		if err := a.assembleStatement(statement); err != nil {
			return err
		}
	}
	return nil
}

func (a *Assembler) assembleStatement(statement ast.Statement) error {
	switch s := statement.(type) {
	case *ast.BlockStatement:
		return a.assembleBlock(s)
	case *ast.DeclarationStatement:
		return a.assembleDeclaration(s.Declaration)
	case *ast.ExpressionStatement:
		return a.assembleExpression(s.Expression)
	case *ast.AssignmentStatement:
		return a.assembleAssignmentStatement(s)
	case *ast.IfStatement:
		return a.assembleIfStatement(s)
	case *ast.WhileStatement:
		return a.assembleWhileStatement(s)
	case *ast.ReturnStatement:
		return a.assembleReturnStatement(s)
	case *ast.BreakStatement:
		return a.assembleBreakStatement(s)
	case *ast.ContinueStatement:
		return a.assembleContinueStatement(s)
	default:
		return fmt.Errorf("cannot assemble statement of type %T", statement)
	}
}

func (a *Assembler) assembleAssignmentStatement(*ast.AssignmentStatement) error {
	return fmt.Errorf("%w: assignment statement", errNotImplemented)
}

func (a *Assembler) assembleIfStatement(*ast.IfStatement) error {
	return fmt.Errorf("%w: if statement", errNotImplemented)
}

func (a *Assembler) assembleWhileStatement(*ast.WhileStatement) error {
	return fmt.Errorf("%w: while statement", errNotImplemented)
}

func (a *Assembler) assembleReturnStatement(*ast.ReturnStatement) error {
	return fmt.Errorf("%w: return statement", errNotImplemented)
}

func (a *Assembler) assembleBreakStatement(*ast.BreakStatement) error {
	return fmt.Errorf("%w: break statement", errNotImplemented)
}

func (a *Assembler) assembleContinueStatement(*ast.ContinueStatement) error {
	return fmt.Errorf("%w: continue statement", errNotImplemented)
}
