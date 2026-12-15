ORG 0
BUN _Start

VIRT_REG: HEX 0000

CONST_1: DEC 1
CONST_NEG_1: DEC -1

; 16 * 16 = 256 Dynamically Allocatable Words
HEAP_CAPACITY: DEC 256
HEAP_MAP_SIZE: DEC 16
HEAP_MAP_ADR: ADR HEAP_MAP
HEAP_MAP:
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000
    HEX 0000

; FUNCTION: Malloc
; Description: Dynamically Allocates a section of memory
; Arguments: AC = size of memory to allocate
; Returns: AC = address of first allocated address or 0 on failure

malloc_start_pointer: HEX 0000
malloc_word_count: DEC 0
malloc_target_word_count: DEC 0

malloc_map_pointer: DEC 0 ; MAP Pointer: 0->15
malloc_word_pointer: DEC 0 ; Word Memory Pointer: 0->257
malloc_mask: HEX 0000
MALLOC: HEX 0000
    SPA ; AC > 0
    BUN malloc_failed

    STA malloc_target_word_count ; Store Target Size in malloc_target_word_count
    
    CLA ; Set malloc_map_pointer to 0
    STA malloc_map_pointer

malloc_search_map:
    LDA malloc_map_pointer
    ADD HEAP_MAP_ADR
    STA VIRT_REG ; Set Virtual Register to target map address

    LDA CONST_1
    STA malloc_mask ; Set malloc_mask to 0000...0001

    malloc_search_map_loop:
        LDA malloc_mask
        AND VIRT_REG I ; Apply Mask to Map
        SZA ; If Address Free skip next line
        BUN malloc_search_map_if_not_free
        BUN malloc_search_map_if_free

        malloc_search_map_if_free:
            LDA malloc_word_count
            SZA ; If found words == 0, skip next line
            BUN malloc_search_map_if_free_continue

            LDA malloc_word_pointer
            STA malloc_start_pointer

            malloc_search_map_if_free_continue:
                ISZ malloc_word_count
                
                ; Load malloc_word_count as 2's complement (negative)
                LDA malloc_word_count
                CMA
                ADD CONST_1
                
                ADD malloc_target_word_count ; Subtract word count from target word count
                SZA ; Skip next if Word Count != Target Word Count
                BUN malloc_search_map_continue
                BUN malloc_found_allocation

        malloc_search_map_if_not_free:
            CLA
            STA malloc_word_count
            STA malloc_start_pointer
            ; BUN malloc_search_map_continue
    
        malloc_search_map_continue:
            ISZ malloc_word_pointer ; increment word pointer

            LDA malloc_mask
            CLE
            CIL
            SZE ; If not overflowed, skip next line
            BUN malloc_search_map_next_map_address
            BUN malloc_search_map_loop
    
    malloc_search_map_next_map_address:
        LDA CONST_1 ; Reset Mask to 0000...0001
        STA malloc_mask

        LDA malloc_map_pointer
        ADD CONST_1
        STA malloc_map_pointer
        
        CMA
        ADD CONST_1
        ADD HEAP_MAP_SIZE
        SZA
        BUN malloc_failed

        LDA malloc_map_pointer
        ADD HEAP_MAP_ADR
        STA VIRT_REG

        BUN malloc_search_map_loop

    BUN MALLOC I

malloc_found_allocation:
    ; TODO: Mark Allocation as allocated in HEAP_MAP

    LDA malloc_start_pointer
    ADD HEAP_ADR
    BUN MALLOC I

malloc_failed:
    CLA ; Return 0x0000
    BUN MALLOC I

; FUNCTION: Free
; Description: Frees dynamically allocated memory, so it can be reallocated with malloc
; Arguments: AC = size of memory to free, FREE_ADDRESS = address of the first allocated word
; Returns: void
FREE_ADDRESS: HEX 0000
FREE: HEX 0000

    BUN FREE I

_Start:
    HLT

; Heap Memory Space, Next 256 words should be left blank for the allocated space.
; This can be defined manually through `HEX 0000` * 256 or left empty with no code below,
; or it can be manually mapped to the last 256 words of memory
HEAP_ADR: ADR HEAP
HEAP:
    HEX 0000