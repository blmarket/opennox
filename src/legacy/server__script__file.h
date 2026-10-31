#ifndef NOX_SERVER_SCRIPT_FILE_H
#define NOX_SERVER_SCRIPT_FILE_H

#include <stdio.h>

int sub_543110(const char* lpExistingFileName, int* a2);
int nox_script_readInt_542B70(FILE* f);
double nox_script_readFloat_542B90(FILE* f);
int nox_script_writeFloat_542BD0(float v, FILE* f);
int nox_script_writeInt_542BB0(int v, FILE* f);
int nox_script_readWriteJjj_5418C0(FILE* a1, FILE* a2, FILE* a3);
int nox_script_readWriteIii_541D80(FILE* a1, FILE* a2);

#endif // NOX_SERVER_SCRIPT_FILE_H
