ORG 0
BUN _Start
VIRT_REG: HEX 0000

CONST_CHAR_NEG: HEX 2d
CONST_CHAR_0: HEX 30 ; '0' = 0x30, '9' = 0x39, therefor 0x30 + # = '#'
CONST_10: DEC 10
CONST_NEG_1: DEC -1

; FUNCTION: DIVIDE
; PARAMS: AC = Value, PARAM_DIVIDE_DIVISOR = Divisor
; RESULT: AC = Result, RESULT_DIVIDE_REMAINDER = Remainder
divide_result: DEC 0
RESULT_DIVIDE_REMAINDER: DEC 0
PARAM_DIVIDE_DIVISOR: DEC 0
FUNC_DIVIDE: HEX 0000
    STA RESULT_DIVIDE_REMAINDER
    CLA
    STA divide_result

    divide_loop:
        LDA PARAM_DIVIDE_DIVISOR
        CMA
        INC
        ADD RESULT_DIVIDE_REMAINDER

        SPA ; Skip next if > 0
        BUN divide_loop_end
        BUN divide_loop_cont

    divide_loop_cont:
        STA RESULT_DIVIDE_REMAINDER
        ISZ divide_result
        BUN divide_loop
    
    divide_loop_end:
        LDA divide_result
        BUN FUNC_DIVIDE I

; FUNCTION: PRINT
; PARAMS: AC = Value
; RESULT: void
print_value: HEX 0000
print_stack_size: DEC 0
print_stack_adr: ADR print_stack
print_stack:
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
PRINT: HEX 0000
    SNA
    BUN print_pos
    ;BUN print_neg

    ;print_neg:
        CMA
        INC
        STA print_value
        LDA CONST_CHAR_NEG
        OUT
        BUN print_cont

    print_pos:
        STA print_value
        BUN print_cont
    
    print_cont:
        LDA CONST_10
        STA PARAM_DIVIDE_DIVISOR
        CLA
        STA print_stack_size ; Clear Stack

        print_save_char:
            LDA print_value
            BSA FUNC_DIVIDE
            STA print_value

            LDA print_stack_adr
            ADD print_stack_size
            STA VIRT_REG

            LDA RESULT_DIVIDE_REMAINDER
            ADD CONST_CHAR_0
            STA VIRT_REG I
            ISZ print_stack_size

            LDA print_value
            SZA
            BUN print_save_char

        ; Print Cached Text
    print_cached_char:
        LDA print_stack_size
        ADD CONST_NEG_1
        STA print_stack_size
        ADD print_stack_adr
        STA VIRT_REG
        
        LDA VIRT_REG I
        OUT

        LDA print_stack_size
        SZA
        BUN print_cached_char
    
    BUN PRINT I

CONST_X: DEC -4251

_Start:
    LDA CONST_X
    BSA PRINT
    HLT