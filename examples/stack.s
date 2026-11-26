ORG 0
BUN _Start

VIRT_REG: HEX 0000

CONST_1: DEC 1
CONST_NEG_1: DEC -1

; FUNCTION: Stack_Push
; Description: Pushes the value in AR to the top of the stack
; Arguments: AR = Value to Push
; Returns: VIRT_REG = Stack Value Address
STACK_PUSH_value: HEX 0000
STACK_PUSH: HEX 0000
    STA STACK_PUSH_value

    LDA STACK_ADDRESS
    ADD STACK_SIZE
    STA VIRT_REG

    ISZ STACK_SIZE

    LDA STACK_PUSH_value
    STA VIRT_REG I

    BUN STACK_PUSH I

; FUNCTION: Stack_Pop
; Description: Removes the last element from the stack and returns its value
; Arguments: None
; Returns: AR = Value Removed, VIRT_REG = Stack Value Address
STACK_POP_value: HEX 0000
STACK_POP: HEX 0000
    LDA STACK_SIZE
    ADD CONST_NEG_1
    STA STACK_SIZE

    ADD STACK_ADDRESS
    STA VIRT_REG

    LDA VIRT_REG I

    BUN STACK_POP I


; FUNCTION: Stack_Get
; Description: Loads the value in the stack located at (STACK_SIZE - AR)
; Arguments: AR = Stack Fetch Depth
; Returns: AR = Value In The Stack Location
STACK_GET: HEX 0000
    CMA ; AR = depth
    ; ADD CONST_1 ; 2's Complement ; Omit since we are subtracting 1
    ADD STACK_SIZE
    ADD STACK_ADDRESS
    STA VIRT_REG
    
    LDA VIRT_REG I ; Load Value

    BUN STACK_GET I

; FUNCTION: Stack_Set
; Description: Sets the value in the stack located at (STACK_SIZE - AR) to STACK_SET_value
; Arguments: AR = Stack Fetch Depth, STACK_SET_value = value to set
; Returns: void
STACK_SET_value: HEX 0000
STACK_SET: HEX 0000
    CMA ; AR = depth
    ; ADD CONST_1 ; 2's Complement ; Omit since we are subtracting 1
    ADD STACK_SIZE
    ADD STACK_ADDRESS
    STA VIRT_REG

    LDA STACK_SET_value
    STA VIRT_REG I

    BUN STACK_SET I

CONST_H: HEX 48
CONST_E: HEX 65
CONST_L: HEX 6C
CONST_O: HEX 6F
CONST_NL: HEX 0A

PRINT_HELLO: HEX 0000
    LDA CONST_NL
    BSA STACK_PUSH
    LDA CONST_O
    BSA STACK_PUSH
    LDA CONST_L
    BSA STACK_PUSH
    LDA CONST_L
    BSA STACK_PUSH
    LDA CONST_E
    BSA STACK_PUSH
    LDA CONST_H
    BSA STACK_PUSH

    BSA PRINT_STACK
    BUN PRINT_HELLO I

PRINT_STACK: HEX 0000
PRINT_STACK_loop:
    BSA STACK_POP
    OUT

    LDA STACK_SIZE
    SZA
    BUN PRINT_STACK_loop
    BUN PRINT_STACK I

_Start:
    BSA PRINT_HELLO

    LDA CONST_H
    BSA STACK_PUSH
    LDA CONST_O
    BSA STACK_PUSH

    LDA CONST_1
    BSA STACK_GET
    OUT

    BSA PRINT_STACK

    HLT

STACK_ADDRESS: ADR STACK
STACK_SIZE: DEC 0
STACK:
    HEX 0000