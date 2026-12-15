package optimizer

import (
	"x16/internal/tinyc_compiler/ast"
	"x16/internal/tinyc_compiler/lexer"
)

func (o *Optimizer) perform_constant_fold(expr ast.Expression) ast.Expression {
	return o.constant_fold(expr)
}

func (o *Optimizer) constant_fold(expr ast.Expression) ast.Expression {
	switch e := expr.(type) {
	case *ast.BinaryExpression:
		e.Left = o.constant_fold(e.Left)
		e.Right = o.constant_fold(e.Right)

		left, leftOK := integer_value(e.Left)
		right, rightOK := integer_value(e.Right)
		if !leftOK || !rightOK {
			return e
		}

		var value uint16
		switch e.Operator {
		case lexer.TOKEN_PLUS:
			value = left + right
		case lexer.TOKEN_MINUS:
			value = left - right
		case lexer.TOKEN_EQUAL:
			value = bool_value(left == right)
		case lexer.TOKEN_NOTEQUAL:
			value = bool_value(left != right)
		case lexer.TOKEN_LESS:
			value = bool_value(left < right)
		case lexer.TOKEN_LESS_EQUAL:
			value = bool_value(left <= right)
		case lexer.TOKEN_GREATER:
			value = bool_value(left > right)
		case lexer.TOKEN_GREATER_EQUAL:
			value = bool_value(left >= right)
		case lexer.TOKEN_LOGICAL_AND:
			value = bool_value(left != 0 && right != 0)
		case lexer.TOKEN_LOGICAL_OR:
			value = bool_value(left != 0 || right != 0)
		case lexer.TOKEN_AMPERSAND:
			value = left & right
		case lexer.TOKEN_BITWISE_OR:
			value = left | right
		case lexer.TOKEN_BITWISE_XOR:
			value = left ^ right
		case lexer.TOKEN_SHIFT_LEFT:
			value = left << right
		case lexer.TOKEN_SHIFT_RIGHT:
			value = left >> right
		default:
			return e
		}
		return &ast.IntegerLiteral{Value: value}
	case *ast.UnaryExpression:
		e.Operand = o.constant_fold(e.Operand)
		val, ok := integer_value(e.Operand)
		if !ok {
			return e
		}

		switch e.Operator {
		case lexer.TOKEN_MINUS:
			return &ast.IntegerLiteral{Value: 0 - val}
		case lexer.TOKEN_LOGICAL_NOT:
			return &ast.IntegerLiteral{Value: bool_value(val == 0)}
		case lexer.TOKEN_BITWISE_NOT:
			return &ast.IntegerLiteral{Value: ^val}
		}
	case *ast.CallExpression:
		e.Function = o.constant_fold(e.Function)
		for i, arg := range e.Arguments {
			e.Arguments[i] = o.constant_fold(arg)
		}
	case *ast.IndexExpression:
		e.Object = o.constant_fold(e.Object)
		e.Index = o.constant_fold(e.Index)
	}
	return expr
}

func integer_value(expr ast.Expression) (uint16, bool) {
	switch literal := expr.(type) {
	case *ast.IntegerLiteral:
		return literal.Value, true
	case ast.IntegerLiteral:
		return literal.Value, true
	default:
		return 0, false
	}
}

func bool_value(value bool) uint16 {
	if value {
		return 1
	}
	return 0
}
