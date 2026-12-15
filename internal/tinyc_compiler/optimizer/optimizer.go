package optimizer

import "x16/internal/tinyc_compiler/ast"

type Optimizer struct {
	Program ast.Program
}

func New(program ast.Program) *Optimizer {
	return &Optimizer{
		Program: program,
	}
}

func (o *Optimizer) Optimize() (*ast.Program, error) {
	for _, decl := range o.Program.Declarations {
		o.optimize_declaration(decl)
	}
	return &o.Program, nil
}

func (o *Optimizer) optimize_declaration(decl ast.Declaration) {
	switch d := decl.(type) {
	case *ast.FunctionDeclaration:
		o.optimize_block(d.Body)
	case *ast.VariableDeclaration:
		d.Value = o.optimize_expression(d.Value)
	}
}

func (o *Optimizer) optimize_block(block *ast.BlockStatement) {
	for _, stmnt := range block.Statements {
		o.optimize_statement(stmnt)
	}
}

func (o *Optimizer) optimize_statement(stmnt ast.Statement) {
	switch s := stmnt.(type) {
	case *ast.BlockStatement:
		o.optimize_block(s)
	case *ast.AssignmentStatement:
		s.Variable = o.optimize_expression(s.Variable)
		s.Value = o.optimize_expression(s.Value)
	case *ast.DeclarationStatement:
		o.optimize_declaration(s.Declaration)
	case *ast.ExpressionStatement:
		s.Expression = o.optimize_expression(s.Expression)
	case *ast.IfStatement:
		s.Condition = o.optimize_expression(s.Condition)
		o.optimize_statement(s.Then)
		o.optimize_statement(s.Else)
	case *ast.WhileStatement:
		s.Condition = o.optimize_expression(s.Condition)
		o.optimize_statement(s.Body)
	case *ast.ReturnStatement:
		s.Value = o.optimize_expression(s.Value)
	}
}

func (o *Optimizer) optimize_expression(expr ast.Expression) ast.Expression {
	return o.perform_constant_fold(expr)
}
