# Linux i386 batch driver. The linker preserves the original routine VA
# and the read-only constants it uses. Each output is EAX plus the record.
.section .original,"ax"
routine:
    .incbin "routine.bin"
.section .constants,"a"
    .incbin "constants.bin"
.section .text
.global _start
_start:
    finit
    cld
    mov $inputs, %esi
    mov $outputs, %edi
next:
    PREPARE_ARGS
    call routine
    FINISH_CALL
    stosl
    mov $stride, %ecx
    rep movsb
    cmp $inputs_end, %esi
    jb next
    mov $outputs, %ecx
    mov $output_size, %edx
write:
    mov $4, %eax
    mov $1, %ebx
    int $0x80
    test %eax, %eax
    jle failed
    add %eax, %ecx
    sub %eax, %edx
    jnz write
    xor %ebx, %ebx
    jmp exit
failed:
    mov $1, %ebx
exit:
    mov $1, %eax
    int $0x80
.section .data
inputs:
    .incbin "inputs.bin"
inputs_end:
.set output_size, (inputs_end-inputs)/stride*(stride+4)
.section .bss
outputs:
    .space output_size
.section .note.GNU-stack,"",@progbits
