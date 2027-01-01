# The pinned PE uses file offset VA-0x400000 throughout .text.
# Keep the reviewed routines at their original addresses, including switch tables.
.section .original,"ax"
.macro original addr, end
    .org \addr-0x400000, 0xcc
    .incbin "game.bin", \addr-0x400000, \end-\addr
.endm
original 0x406780, 0x4068e0 # strncpy
original 0x407b00, 0x407bd0 # ASCII comparison, default locale
original 0x409d70, 0x409e02 # set map path
original 0x415f50, 0x415f65 # read logic RNG index
original 0x417090, 0x4170c1 # player lookup
# Replace menu and process shutdown with a recorded exit request.
.org 0x43ddd0-0x400000, 0xcc
    ret
.org 0x43de60-0x400000, 0xcc
    movl $1, exited
    ret
original 0x4d3580, 0x4d38c9 # playback dispatcher, switch table and player options
original 0x51bad0, 0x51bbc2 # packet dispatch
original 0x51bc28, 0x51bc48 # MSG_MOUSE
original 0x51ce44, 0x51ce9c # packet loop, last frame and keepalive
original 0x51cee0, 0x51d050 # packet jump and index tables
original 0x565c00, 0x565c27 # strrchr

# Substitute an in-memory read for the Windows CRT file descriptor.
.org 0x566df3-0x400000, 0xcc
    push %esi
    push %edi
    mov cursor, %esi
    mov 16(%esp), %edi
    mov 20(%esp), %ecx
    xor %eax, %eax
    cmp $end, %esi
    je 1f
    mov $end, %eax
    sub %esi, %eax
    cmp %ecx, %eax
    jb failed
    mov %ecx, %eax
    rep movsb
    mov %esi, cursor
1:  pop %edi
    pop %esi
    ret

.section .globals,"aw",@nobits
    .space 0x85c000-0x5b7000
.section .rodata
input: .incbin "input.rep"
end:
.data
cursor: .long input
exited: .long 0
.bss
options: .space 153
unit: .space 800
snapshot: .space 124

.set frame, 0x84ea04
.set player, 0x62f1d8
.set stride, 4828
.text
.global _start
_start:
    cld
    movl $0x400000, 0x85b7a0 # EngineReplayRead
    .irp index,0,1
        movl $1, player+stride*\index+2092
        movl $unit, player+stride*\index+2056
    .endr
    push $options
    call 0x4d3860
    add $4, %esp
next:
    push $0
    call 0x4d3580
    add $4, %esp
    mov $snapshot, %edi
    mov frame, %eax
    stosl
    mov 0x62efd0, %eax
    stosl
    mov options+97, %eax
    stosl
    mov options+101, %eax
    stosl
    mov exited, %eax
    stosl
    mov $0x84eac0, %esi
    mov $80, %ecx
    rep movsb
    .irp index,0,1
        mov player+stride*\index+2284, %eax
        stosl
        mov player+stride*\index+2288, %eax
        stosl
        mov player+stride*\index+3596, %eax
        stosl
    .endr
    mov $4, %eax
    mov $1, %ebx
    mov $snapshot, %ecx
    mov $124, %edx
    int $0x80
    cmp $124, %eax
    jne failed
    cmpl $0, exited
    jne done
    incl frame
    cmpl $last, frame
    jbe next
failed:
    mov $1, %ebx
    jmp exit
done:
    cmpl $end, cursor
    jne failed
    xor %ebx, %ebx
exit:
    mov $1, %eax
    int $0x80
.section .note.GNU-stack,"",@progbits
