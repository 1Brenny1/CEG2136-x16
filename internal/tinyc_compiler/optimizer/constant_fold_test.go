package optimizer

import (
	"testing"

	"x16/internal/tinyc_compiler/ast"
	"x16/internal/tinyc_compiler/lexer"
)

func TestConstantFoldNestedExpression(t *testing.T) {
	expr := &ast.BinaryExpression{
		Left:     &ast.IntegerLiteral{Value: 10},
		Operator: lexer.TOKEN_PLUS,
		Right: &ast.BinaryExpression{
			Left:     &ast.IntegerLiteral{Value: 1},
			Operator: lexer.TOKEN_PLUS,
			Right:    &ast.IntegerLiteral{Value: 2},
		},
	}

	program := ast.Program{
		Declarations: []ast.Declaration{
			&ast.VariableDeclaration{Value: expr},
		},
	}
	optimized, err := New(program).Optimize()
	if err != nil {
		t.Fatal(err)
	}
	literal, ok := optimized.Declarations[0].(*ast.VariableDeclaration).Value.(*ast.IntegerLiteral)
	if !ok || literal.Value != 13 {
		t.Fatalf("expected folded integer 13, got %#v", optimized.Declarations[0])
	}
}

func TestConstantFoldNestedNonConstantExpression(t *testing.T) {
	opt := New(ast.Program{})
	expr := &ast.BinaryExpression{
		Left:     &ast.Identifier{Name: "value"},
		Operator: lexer.TOKEN_PLUS,
		Right: &ast.BinaryExpression{
			Left:     &ast.IntegerLiteral{Value: 2},
			Operator: lexer.TOKEN_PLUS,
			Right:    &ast.IntegerLiteral{Value: 3},
		},
	}

	folded := opt.optimize_expression(expr)
	binary, ok := folded.(*ast.BinaryExpression)
	if !ok {
		t.Fatalf("expected binary expression, got %#v", folded)
	}
	literal, ok := binary.Right.(*ast.IntegerLiteral)
	if !ok || literal.Value != 5 {
		t.Fatalf("expected right operand folded to 5, got %#v", binary.Right)
	}
}

func TestConstantFoldIntegerOperators(t *testing.T) {
	tests := []struct {
		name     string
		left     uint16
		operator lexer.TokenType
		right    uint16
		want     uint16
	}{
		{"addition wraps", 65535, lexer.TOKEN_PLUS, 2, 1},
		{"subtraction", 3, lexer.TOKEN_MINUS, 5, 65534},
		{"equality", 4, lexer.TOKEN_EQUAL, 4, 1},
		{"inequality", 4, lexer.TOKEN_NOTEQUAL, 3, 1},
		{"less than", 2, lexer.TOKEN_LESS, 3, 1},
		{"less than or equal", 3, lexer.TOKEN_LESS_EQUAL, 3, 1},
		{"greater than", 4, lexer.TOKEN_GREATER, 3, 1},
		{"greater than or equal", 3, lexer.TOKEN_GREATER_EQUAL, 3, 1},
		{"logical and", 2, lexer.TOKEN_LOGICAL_AND, 3, 1},
		{"logical or", 0, lexer.TOKEN_LOGICAL_OR, 3, 1},
		{"bitwise and", 6, lexer.TOKEN_AMPERSAND, 3, 2},
		{"bitwise or", 4, lexer.TOKEN_BITWISE_OR, 3, 7},
		{"bitwise xor", 6, lexer.TOKEN_BITWISE_XOR, 3, 5},
		{"shift left", 3, lexer.TOKEN_SHIFT_LEFT, 2, 12},
		{"shift right", 12, lexer.TOKEN_SHIFT_RIGHT, 2, 3},
	}

	opt := New(ast.Program{})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr := &ast.BinaryExpression{
				Left:     &ast.IntegerLiteral{Value: tt.left},
				Operator: tt.operator,
				Right:    &ast.IntegerLiteral{Value: tt.right},
			}
			folded := opt.constant_fold(expr)
			literal, ok := folded.(*ast.IntegerLiteral)
			if !ok || literal.Value != tt.want {
				t.Fatalf("expected %d, got %#v", tt.want, folded)
			}
		})
	}
}

func TestConstantFoldUnaryOperators(t *testing.T) {
	tests := []struct {
		name     string
		operator lexer.TokenType
		operand  uint16
		want     uint16
	}{
		{"negation wraps", lexer.TOKEN_MINUS, 2, 65534},
		{"logical not", lexer.TOKEN_LOGICAL_NOT, 0, 1},
		{"bitwise not", lexer.TOKEN_BITWISE_NOT, 0, 65535},
	}

	opt := New(ast.Program{})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr := &ast.UnaryExpression{
				Operator: tt.operator,
				Operand:  &ast.IntegerLiteral{Value: tt.operand},
			}
			folded := opt.constant_fold(expr)
			literal, ok := folded.(*ast.IntegerLiteral)
			if !ok || literal.Value != tt.want {
				t.Fatalf("expected %d, got %#v", tt.want, folded)
			}
		})
	}
}
