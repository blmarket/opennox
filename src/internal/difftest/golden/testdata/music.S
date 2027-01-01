# Golden music driver: executes Game.exe's original music routines (0x43D2D0..0x43DDB6)
# and interp timers (0x4862E0..0x486542) with deterministic ticks and stubbed AIL calls.
.section .original,"ax"
.macro original addr, end
    .org \addr-0x400000, 0xcc
    .incbin "game.bin", \addr-0x400000, \end-\addr
.endm

original 0x406780, 0x4068e0 # strncpy
original 0x408bf0, 0x408cac # strchr

# Sub_413890 (fallback dir): return NULL
.org 0x413890-0x400000, 0xcc
    xor %eax, %eax
    ret

# PlatformTicks (0x416bb0): return 64-bit mock_ticks in edx:eax
.org 0x416bb0-0x400000, 0xcc
    mov mock_ticks, %eax
    mov mock_ticks+4, %edx
    ret

original 0x43d2d0, 0x43ddb6 # music module routines

# Sub_43F130 (get audio driver): return 1
.org 0x43f130-0x400000, 0xcc
    mov $1, %eax
    ret

# Sub_44D930 (dialogs active): return 0
.org 0x44d930-0x400000, 0xcc
    xor %eax, %eax
    ret

original 0x4862e0, 0x486550 # interp timer routines

# Map Game.exe's .rdata and .data (0x581000..0x5d5000) writable so .data globals
# and IAT function slots can be used directly.
.section .gamedata,"aw"
    .incbin "game.bin", 0x181000, 0x54000

# Zeroed BSS globals covering 0x5d5000..0x6a0000 (includes 0x5d4594+816060 = 0x69b950).
.section .globals,"aw",@nobits
    .space 0x6a0000-0x5d5000

.section .rodata
steps: .incbin "steps.bin"
steps_end:

.data
mock_ticks:      .long 1000, 0
mock_open_fail:  .long 0
stream_open:     .long 0
stream_status:   .long 0
stream_pos:      .long 0
open_count:      .long 0
close_count:     .long 0
start_count:     .long 0
pause_st_count:  .long 0
unpause_st_cnt:  .long 0
last_set_pos:    .long 0
last_volume:     .long 0

.bss
master_timers:   .space 96
last_path:       .space 32
tmp_state:       .space 16
snapshot:        .space 144

.text
# AIL stdcall stubs (Windows __stdcall cleans stack on ret).
stub_stream_position:
    mov stream_pos, %eax
    ret $4

stub_open_stream:
    # args: 4(%esp)=driver, 8(%esp)=filename, 12(%esp)=mem
    push %esi
    push %edi
    incl open_count
    # clear last_path (32 bytes)
    mov $last_path, %edi
    xor %eax, %eax
    mov $8, %ecx
    rep stosl
    # copy up to 31 bytes of filename normalizing '\' -> '/'
    mov 16(%esp), %esi
    mov $last_path, %edi
    mov $31, %ecx
1:
    lodsb
    test %al, %al
    jz 2f
    cmp $0x5c, %al
    jne 3f
    mov $0x2f, %al
3:
    stosb
    loop 1b
2:
    pop %edi
    pop %esi
    cmpl $0, mock_open_fail
    jne 4f
    movl $1, stream_open
    movl $2, stream_status
    movl $0, stream_pos
    mov $1, %eax
    ret $12
4:
    xor %eax, %eax
    ret $12

stub_set_stream_position:
    # args: 4(%esp)=stream, 8(%esp)=offset
    mov 8(%esp), %eax
    mov %eax, last_set_pos
    mov %eax, stream_pos
    xor %eax, %eax
    ret $8

stub_start_stream:
    incl start_count
    movl $4, stream_status
    xor %eax, %eax
    ret $4

stub_pause_stream:
    # args: 4(%esp)=stream, 8(%esp)=onoff
    cmpl $0, 8(%esp)
    je 1f
    incl pause_st_count
    cmpl $4, stream_status
    jne 2f
    movl $8, stream_status
    jmp 2f
1:
    incl unpause_st_cnt
    cmpl $8, stream_status
    jne 2f
    movl $4, stream_status
2:
    xor %eax, %eax
    ret $8

stub_close_stream:
    incl close_count
    movl $0, stream_open
    movl $0, stream_status
    movl $0, stream_pos
    xor %eax, %eax
    ret $4

stub_stream_status:
    mov stream_status, %eax
    ret $4

stub_set_stream_volume:
    # args: 4(%esp)=stream, 8(%esp)=volume
    mov 8(%esp), %eax
    mov %eax, last_volume
    xor %eax, %eax
    ret $8

.global _start
_start:
    cld
    # Patch AIL IAT slots in .gamedata
    movl $stub_stream_position,     0x581404
    movl $stub_open_stream,         0x581408
    movl $stub_set_stream_position, 0x58140c
    movl $stub_start_stream,        0x581410
    movl $stub_pause_stream,        0x581414
    movl $stub_close_stream,        0x581418
    movl $stub_stream_status,       0x58141c
    movl $stub_set_stream_volume,   0x581430

    # Initialize master timer group (ptr_counter_587000_81128 = 0x59ace8)
    # and music volume timer group (counter_5d4594_816244 = 0x69ba08).
    movl $master_timers, 0x59ace8
    push $master_timers
    call 0x4864a0
    add $4, %esp
    push $0x69ba08
    call 0x4864a0
    add $4, %esp

    mov $steps, %esi
loop_steps:
    cmp $steps_end, %esi
    jae done

    # Read step: op=0(%esi), arg0=4(%esi), arg1=8(%esi), arg2=12(%esi), arg3=16(%esi)
    mov 0(%esi), %eax
    cmp $0, %eax
    je op_init
    cmp $1, %eax
    je op_set_next
    cmp $2, %eax
    je op_update
    cmp $3, %eax
    je op_tick
    cmp $4, %eax
    je op_pause
    cmp $5, %eax
    je op_unpause
    cmp $6, %eax
    je op_override_start
    cmp $7, %eax
    je op_override_end
    cmp $8, %eax
    je op_set_enabled
    cmp $9, %eax
    je op_advance_ticks
    cmp $10, %eax
    je op_stream_eof
    cmp $11, %eax
    je op_stream_pos
    cmp $12, %eax
    je op_open_fail
    cmp $13, %eax
    je op_stop
    jmp failed

op_init:
    call 0x43d8e0
    jmp emit

op_set_next:
    mov 4(%esi), %eax
    mov %eax, tmp_state
    mov 8(%esi), %eax
    mov %eax, tmp_state+4
    mov 12(%esi), %eax
    mov %eax, tmp_state+8
    mov 16(%esi), %eax
    mov %eax, tmp_state+12
    push $tmp_state
    call 0x43d9e0
    add $4, %esp
    jmp emit

op_update:
    call 0x43d440
    jmp emit

op_tick:
    call 0x43d2d0
    jmp emit

op_pause:
    call 0x43dbd0
    jmp emit

op_unpause:
    call 0x43dbe0
    jmp emit

op_override_start:
    push 8(%esi)
    push 4(%esi)
    call 0x43dd70
    add $8, %esp
    jmp emit

op_override_end:
    call 0x43dda0
    jmp emit

op_set_enabled:
    mov 4(%esi), %eax
    mov %eax, 0x59dbe4
    jmp emit

op_advance_ticks:
    mov 4(%esi), %eax
    add %eax, mock_ticks
    adcl $0, mock_ticks+4
    jmp emit

op_stream_eof:
    cmpl $0, stream_open
    je emit
    movl $2, stream_status
    jmp emit

op_stream_pos:
    mov 4(%esi), %eax
    mov %eax, stream_pos
    jmp emit

op_open_fail:
    mov 4(%esi), %eax
    mov %eax, mock_open_fail
    jmp emit

op_stop:
    call 0x43d650
    jmp emit

emit:
    push %esi
    # Call GetCurrentBlock (0x43dd10) into tmp_state
    push $tmp_state
    call 0x43dd10
    add $4, %esp

    mov $snapshot, %edi
    mov 0x69ba70, %eax   # State
    stosl
    mov 0x69ba74, %eax   # BlockIdx
    stosl
    mov 0x69ba78, %eax   # PauseCount
    stosl
    mov 0x69ba6c, %eax   # Override
    stosl
    mov 0x59dbe4, %eax   # Enabled
    stosl
    mov 0x69b970, %eax   # CurIdx
    stosl
    mov 0x69b974, %eax   # CurVol
    stosl
    mov 0x69b978, %eax   # CurPos
    stosl
    mov tmp_state, %eax  # GetIdx
    stosl
    mov tmp_state+4, %eax # GetVol
    stosl
    mov tmp_state+8, %eax # GetPos
    stosl
    # blocks[0] at 0x69b980 (20 bytes: Idx, Vol, Pos, D, Loaded)
    mov 0x69b980, %eax
    stosl
    mov 0x69b984, %eax
    stosl
    mov 0x69b988, %eax
    stosl
    mov 0x69b990, %eax
    stosl
    # blocks[1] at 0x69b994 (20 bytes: Idx, Vol, Pos, D, Loaded)
    mov 0x69b994, %eax
    stosl
    mov 0x69b998, %eax
    stosl
    mov 0x69b99c, %eax
    stosl
    mov 0x69b9a4, %eax
    stosl
    # Stream counters/state
    xor %eax, %eax
    cmpl $0, 0x69ba80
    setne %al
    stosl
    mov stream_status, %eax
    stosl
    mov open_count, %eax
    stosl
    mov close_count, %eax
    stosl
    mov start_count, %eax
    stosl
    mov pause_st_count, %eax
    stosl
    mov unpause_st_cnt, %eax
    stosl
    mov last_set_pos, %eax
    stosl
    mov last_volume, %eax
    stosl
    # LastPath (32 bytes)
    mov $last_path, %esi
    mov $8, %ecx
    rep movsl

    # write(1, snapshot, 144)
    mov $4, %eax
    mov $1, %ebx
    mov $snapshot, %ecx
    mov $144, %edx
    int $0x80
    pop %esi
    cmp $144, %eax
    jne failed

    add $20, %esi
    jmp loop_steps

failed:
    mov $1, %ebx
    jmp exit
done:
    xor %ebx, %ebx
exit:
    mov $1, %eax
    int $0x80
.section .note.GNU-stack,"",@progbits
