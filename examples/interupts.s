ORG 0
INTERUPT_RETURN_ADDRESS: ; Points to 0x0000
BUN _Start ; In Address 0x0000, will be overwritten on interupt
BUN _Interupt ; In Address 0x0001, Called when Interupted

VIRT_REG: HEX 0000


CHAR: HEX 69 ; 'i'

PRE_INTERUPT_AC: HEX 0000
_Interupt:
    STA PRE_INTERUPT_AC

    LDA CHAR
    OUT

    LDA PRE_INTERUPT_AC
    BUN INTERUPT_RETURN_ADDRESS I

_Start:
    ION
    HLT