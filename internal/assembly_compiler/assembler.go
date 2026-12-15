package assembly_compiler

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

type Assembler struct {
	Nodes   []Node
	Symbols map[string]uint16
	Memory  [4096]uint16
	Address uint16
}

func (a *Assembler) Assemble() ([]byte, error) {
	err := a.BuildSymbols()
	if err != nil {
		return nil, err
	}

	err = a.Generate()
	if err != nil {
		return nil, err
	}

	bytes := make([]byte, len(a.Memory)*2)
	for i, word := range a.Memory {
		binary.BigEndian.PutUint16(bytes[i*2:], word)
	}

	return bytes, nil
}

func (a *Assembler) BuildSymbols() error {
	a.Address = uint16(0)

	for _, node := range a.Nodes {
		switch n := node.(type) {

		case DirectiveNode:
			switch n.Directive {
			case "ORG":
				val, err := strconv.ParseInt(n.Value, 10, 16)
				if err != nil {
					return err
				}
				a.Address = uint16(val)

			case "DEC", "HEX", "ADR":
				a.Address++
			}

		case InstructionNode:
			a.Address++

		case LabelNode:
			a.Symbols[n.Name] = a.Address
		}
	}

	return nil
}

func (a *Assembler) Generate() error {
	a.Address = uint16(0)

	for _, node := range a.Nodes {
		switch n := node.(type) {
		case DirectiveNode:
			switch n.Directive {
			case "ORG":
				val, err := strconv.ParseInt(n.Value, 10, 16)
				if err != nil {
					return err
				}
				a.Address = uint16(val)

			case "DEC":
				val, err := strconv.ParseInt(n.Value, 10, 16)
				if err != nil {
					return err
				}
				a.Memory[a.Address] = uint16(val)
				a.Address++

			case "HEX":
				val, err := strconv.ParseUint(n.Value, 16, 16)
				if err != nil {
					return err
				}
				a.Memory[a.Address] = uint16(val)
				a.Address++

			case "ADR":
				addr, ok := a.Symbols[n.Value]
				if !ok {
					return fmt.Errorf("Undefined symbol: %s", n.Value)
				}
				a.Memory[a.Address] = addr
				a.Address++
			}

		case InstructionNode:
			if opcode, ok := registerInstructions[n.Opcode]; ok {
				a.Memory[a.Address] = opcode
				a.Address++
				break
			}

			if opcode, ok := ioInstructions[n.Opcode]; ok {
				a.Memory[a.Address] = opcode
				a.Address++
				break
			}

			opcode, ok := memoryInstructions[n.Opcode]
			if !ok {
				return fmt.Errorf("Unknown Instruction: %s", n.Opcode)
			}

			addr, ok := a.Symbols[n.Operand]
			if !ok {
				return fmt.Errorf("Undefined symbol: %s", n.Operand)
			}

			word := (opcode << 12) | addr

			if n.Indirect {
				word |= 0x8000
			}

			a.Memory[a.Address] = word
			a.Address++
		}
	}

	return nil
}
