ORG 0
BUN _Start

CONST_1: DEC 1
VAR: DEC 15

_Start:
    LDA CONST_1
    CMA ; Complement CONST_1 
    ADD CONST_1 ; +1 for 2's Complement
    
    ADD VAR
    STA DISPLAY

    HLT

; MEMORY MARKER - so it can be found and read in the hex dump (x16emu -dump dump.hex subtraction.x16)
HEX FFFF
DISPLAY: HEX 0000
HEX FFFF