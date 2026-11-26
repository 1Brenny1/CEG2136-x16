ORG 0
BUN _Start

CONST_1: DEC 1

VAR_A: DEC 10
VAR_B: DEC 10

CHAR_T: HEX 54
CHAR_F: HEX 46

_Start:

    ; VAR_A - VAR_B
    LDA VAR_B
    CMA
    ADD CONST_1
    ADD VAR_A

    ; (VAR_A - VAR_B) != 0
    SZA
    BUN TRUE
    BUN FALSE

TRUE:
    LDA CHAR_T
    OUT
    BUN _END

FALSE:
    LDA CHAR_F
    OUT
    BUN _END

_END:
    HLT