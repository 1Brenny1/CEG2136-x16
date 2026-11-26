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

CONST_VALUE: DEC 10
HEX FFFF
HEX FFFF
RESULT: HEX 0000
HEX FFFF
HEX FFFF

CHAR: HEX 67

temp: HEX 0000
RIEMANN_SUM: HEX 0000
    STA temp ; Drop Argument In temporary Value

    LDA RIEMANN_SUM
    BSA STACK_PUSH ; 1

    LDA temp
    BSA STACK_PUSH ; 2 - place argument in the stack

    CLA
    BSA STACK_GET ; Get Argument

    ADD CONST_NEG_1
    SZA
    BSA RIEMANN_SUM ; temp cannot be used past this point

    LDA CHAR
    OUT

    BSA STACK_POP ; Remove 2
    ADD RESULT
    STA RESULT

    BSA STACK_POP ; Remove 1
    STA RIEMANN_SUM
    BUN RIEMANN_SUM I


_Start:
    LDA CONST_VALUE
    BSA RIEMANN_SUM
    HLT

STACK_ADDRESS: ADR STACK
STACK_SIZE: DEC 0
STACK:
    HEX 0000