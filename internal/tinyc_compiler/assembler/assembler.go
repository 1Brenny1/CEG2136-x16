package assembler

import (
	"fmt"
	"strings"

	"x16/internal/tinyc_compiler/ast"
)

type Assembler struct {
	program ast.Program
	symbols map[string]symbol
	scopes  []scopeFrame

	nextLabel uint64
	output    outputSections
}

func New(program ast.Program) *Assembler {
	return &Assembler{
		program: program,
		symbols: make(map[string]symbol),
	}
}

func (a *Assembler) Assemble() (string, error) {
	if err := a.indexDeclarations(); err != nil {
		return "", err
	}

	for _, decl := range a.program.Declarations {
		if err := a.assembleDeclaration(decl); err != nil {
			return "", err
		}
	}

	return a.output.String(), nil
}

func (a *Assembler) indexDeclarations() error {
	for _, decl := range a.program.Declarations {
		var name string
		var entry symbol

		switch d := decl.(type) {
		case *ast.VariableDeclaration:
			name = d.Name
			entry = symbol{label: "VAR_" + name, kind: globalSymbol}
		case *ast.FunctionDeclaration:
			name = d.Name
			entry = symbol{
				label: "FUNC_" + name,
				kind:  functionSymbol,
				arity: len(d.Parameters),
			}
		default:
			return fmt.Errorf("cannot index declaration of type %T", decl)
		}

		if _, exists := a.symbols[name]; exists {
			return fmt.Errorf("duplicate top-level declaration %q", name)
		}
		a.symbols[name] = entry
	}
	return nil
}

func (a *Assembler) newLabel(prefix string) string {
	label := fmt.Sprintf("%s_%d", prefix, a.nextLabel)
	a.nextLabel++
	return label
}

type outputSections struct {
	prologue strings.Builder
	text     strings.Builder
	runtime  strings.Builder
	data     strings.Builder
}

func (s *outputSections) String() string {
	var out strings.Builder
	for _, section := range []*strings.Builder{
		&s.prologue,
		&s.text,
		&s.runtime,
		&s.data,
	} {
		if section.Len() == 0 {
			continue
		}
		out.WriteString(section.String())
		if !strings.HasSuffix(section.String(), "\n") {
			out.WriteByte('\n')
		}
	}
	return out.String()
}
