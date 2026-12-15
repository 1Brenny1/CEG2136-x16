package snippets

import _ "embed"

//go:embed "EntryPoint.x16asm"
var EntryPoint string

//go:embed "Stack.x16asm"
var Stack string
