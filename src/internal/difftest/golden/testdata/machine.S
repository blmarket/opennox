# Whole-image Linux i386 driver for the pinned Nox 1.2b executable.
#
# The PE file is mapped at its preferred base so every original routine,
# switch table, constant and initialized global keeps its address. The
# uninitialized .data tail and a fixture arena are zero-filled. Each import
# address table slot is redirected to a stub that reports the import and
# exits, unless a reviewed emulation replaces it. Reviewed patches replace
# individual routines (for example the CRT allocator). Nothing else is
# substituted.
#
# Commands arrive on stdin as little-endian words. Results go to stdout.
#   1 WRITE addr len bytes...      (padded to 4)
#   2 CALL  addr flags ecx edx n args...  -> 2 eax edx st0(lo) st0(hi)
#   3 READ  addr len               -> 3 len bytes... (padded to 4)
#   4 END                          -> 4
#   5 FILL  addr len byte
#   6 MARK  id                     -> 6 id
#  10 COPY  dst src len
#  11 SAVERET slot                 (saves last call's raw EAX into regs[slot])
#  12 READREG slot off len         -> 3 len bytes... (reads from regs[slot]+off)
#  13 WRITEREG slot off len bytes... (padded to 4, writes to regs[slot]+off)
# Faults: 7 import ret            (unsupported import, exit 3)
#         8 signal eip addr       (crash, exit 4)
.section .image,"awx"
    .incbin "game.exe", 0, 0x1d5000
.section .imagebss,"aw",@nobits
    .space 0x980000-0x5d5000
.section .arena,"aw",@nobits
    .space ARENA_SIZE
# Bump heap for the CRT allocator patches. Blocks are never reused, so a
# freed and reallocated object gets a new address; tests must not depend
# on allocation addresses.
.section .heap,"aw",@nobits
heap_start:
    .space HEAP_SIZE
heap_end:

PATCHES

.text
IMPORT_STUBS

import_trap:
    mov (%esp), %ecx
    mov $fault, %edi
    movl $7, (%edi)
    mov %eax, 4(%edi)
    mov %ecx, 8(%edi)
    mov $12, %edx
    call emit
    mov $3, %ebx
    jmp exit

on_signal:
    mov 4(%esp), %eax
    mov 8(%esp), %ebx
    mov 12(%esp), %ecx
    mov $fault, %edi
    movl $8, (%edi)
    mov %eax, 4(%edi)
    mov 76(%ecx), %eax
    mov %eax, 8(%edi)
    mov 12(%ebx), %eax
    mov %eax, 12(%edi)
    mov $16, %edx
    call emit
    mov $4, %ebx
    jmp exit

# emit writes %edx bytes at %edi to stdout.
emit:
    push %ebx
    mov %edi, %ecx
1:  mov $4, %eax
    mov $1, %ebx
    int $0x80
    test %eax, %eax
    jle 2f
    add %eax, %ecx
    sub %eax, %edx
    jnz 1b
    pop %ebx
    ret
2:  mov $1, %ebx
    jmp exit

.global _start
_start:
    cld
    # Alternate signal stack so stack faults are still reported.
    mov $186, %eax
    mov $altstack_desc, %ebx
    xor %ecx, %ecx
    int $0x80
    .irp sig,4,5,7,8,11
        mov $174, %eax
        mov $\sig, %ebx
        mov $sigact, %ecx
        xor %edx, %edx
        mov $8, %esi
        int $0x80
    .endr
IMPORT_INIT
    # Read all commands.
    mov $input, %ecx
    mov $INPUT_SIZE, %edx
3:  mov $3, %eax
    xor %ebx, %ebx
    int $0x80
    test %eax, %eax
    js failed
    jz 4f
    add %eax, %ecx
    sub %eax, %edx
    jnz 3b
    jmp failed
4:  mov %ecx, input_end
    mov $input, %esi
next:
    cmp input_end, %esi
    jae failed
    lodsl
    cmp $1, %eax
    je cmd_write
    cmp $2, %eax
    je cmd_call
    cmp $3, %eax
    je cmd_read
    cmp $4, %eax
    je cmd_end
    cmp $5, %eax
    je cmd_fill
    cmp $6, %eax
    je cmd_mark
    cmp $10, %eax
    je cmd_copy
    cmp $11, %eax
    je cmd_saveret
    cmp $12, %eax
    je cmd_readreg
    cmp $13, %eax
    je cmd_writereg
    jmp failed

cmd_saveret:
    lodsl
    and $15, %eax
    mov last_eax, %edx
    mov %edx, regs(,%eax,4)
    jmp next

cmd_readreg:
    lodsl
    and $15, %eax
    mov regs(,%eax,4), %ebx
    lodsl
    add %eax, %ebx
    lodsl
    jmp do_read

cmd_writereg:
    lodsl
    and $15, %eax
    mov regs(,%eax,4), %edi
    lodsl
    add %eax, %edi
    lodsl
    mov %eax, %ecx
    add $3, %eax
    and $-4, %eax
    mov %esi, %edx
    add %eax, %edx
    rep movsb
    mov %edx, %esi
    jmp next

cmd_copy:
    lodsl
    mov %eax, %edi
    lodsl
    mov %eax, %edx
    lodsl
    mov %eax, %ecx
    push %esi
    mov %edx, %esi
    rep movsb
    pop %esi
    jmp next

cmd_write:
    lodsl
    mov %eax, %edi
    lodsl
    mov %eax, %ecx
    add $3, %eax
    and $-4, %eax
    mov %esi, %edx
    add %eax, %edx
    rep movsb
    mov %edx, %esi
    jmp next

cmd_fill:
    lodsl
    mov %eax, %edi
    lodsl
    mov %eax, %ecx
    lodsl
    rep stosb
    jmp next

cmd_mark:
    lodsl
    mov $record, %edi
    movl $6, (%edi)
    mov %eax, 4(%edi)
    mov $8, %edx
    call emit
    jmp next

cmd_read:
    lodsl
    mov %eax, %ebx
    lodsl
do_read:
    mov $record, %edi
    movl $3, (%edi)
    mov %eax, 4(%edi)
    push %esi
    mov %ebx, %esi
    mov %eax, %ecx
    add $8, %edi
    rep movsb
    pop %esi
    mov $record, %edi
    mov 4(%edi), %edx
    add $11, %edx
    and $-4, %edx
    call emit
    jmp next

cmd_call:
    lodsl
    mov %eax, target
    lodsl
    mov %eax, callflags
    lodsl
    mov %eax, callecx
    lodsl
    mov %eax, calledx
    lodsl
    mov %eax, %ecx
    mov %esp, saved_esp
    lea (%esi,%ecx,4), %edx
    mov %edx, saved_esi
5:  test %ecx, %ecx
    jz 6f
    dec %ecx
    mov (%esi,%ecx,4), %eax
    mov %eax, %edx
    and $0xfffffff0, %edx
    cmp $0xffffff00, %edx
    jne 51f
    and $15, %eax
    mov regs(,%eax,4), %eax
51: push %eax
    jmp 5b
6:  finit
    fldcw fpucw
    cld
    mov callecx, %ecx
    mov calledx, %edx
    xor %ebx, %ebx
    xor %esi, %esi
    xor %edi, %edi
    xor %ebp, %ebp
    call *target
    mov saved_esp, %esp
    cld
    mov %eax, last_eax
    mov $record, %edi
    movl $2, (%edi)
    # Only the declared return registers are meaningful.
    testl $2, callflags
    jnz 8f
    xor %eax, %eax
8:  testl $8, callflags
    jz 10f
    movzbl %al, %eax
10: testl $4, callflags
    jnz 9f
    xor %edx, %edx
9:  mov %eax, 4(%edi)
    mov %edx, 8(%edi)
    movl $0, 12(%edi)
    movl $0, 16(%edi)
    testl $1, callflags
    jz 7f
    fstpl 12(%edi)
7:  mov $20, %edx
    call emit
    mov saved_esi, %esi
    jmp next

cmd_end:
    mov $record, %edi
    movl $4, (%edi)
    mov $4, %edx
    call emit
    xor %ebx, %ebx
    jmp exit
failed:
    mov $1, %ebx
exit:
    mov $1, %eax
    int $0x80

.data
# Nox sets _controlfp/_control87(_RC_CHOP, _MCW_RC) in WinMain (0x4014bf) and
# mainloop_43E290 (0x43e2cb) on top of MSVC CRT's 53-bit precision (0x4031fc):
# 53-bit x87 precision, round toward zero (chop), all exceptions masked.
fpucw: .word 0x0e7f
sigact:
    .long on_signal
    .long 0x08000004 # SA_ONSTACK | SA_SIGINFO
    .long 0
    .long 0, 0
altstack_desc:
    .long altstack
    .long 0
    .long 65536

.data
heap_ptr: .long heap_start
.bss
heap_frees: .long 0
last_eax: .long 0
regs: .space 64
target: .long 0
callflags: .long 0
callecx: .long 0
calledx: .long 0
saved_esp: .long 0
saved_esi: .long 0
input_end: .long 0
fault: .space 16
altstack: .space 65536
record: .space RECORD_SIZE
input: .space INPUT_SIZE
.section .note.GNU-stack,"",@progbits
