#ifndef NOX_STRING_H
#define NOX_STRING_H
#include <stdarg.h>
#include "nox_wchar.h"

int _nox_wcsicmp(wchar2_t* string1, wchar2_t* string2);
int nox_strcmpi(char* string1, char* string2);
int nox_strnicmp(char* string1, char* string2, int sz);
wchar2_t* nox_wcscat(wchar2_t* dest, wchar2_t* src);
wchar2_t* nox_wcschr(wchar2_t* nox_wcs, wchar2_t wc);
int nox_wcscmp(wchar2_t* s1, wchar2_t* s2);
wchar2_t* nox_wcscpy(wchar2_t* dest, wchar2_t* src);
size_t nox_wcslen(wchar2_t* nox_wcs);
wchar2_t* nox_wcsncpy(wchar2_t* dest, wchar2_t* src, size_t n);
size_t nox_wcsspn(wchar2_t* nox_wcs, wchar2_t* accept);
long nox_wcstol(wchar2_t* nptr, wchar2_t** endptr, int base);
wchar2_t* nox_wcstok(wchar2_t*, wchar2_t*);

char* nox_itoa(int val, char* s, int radix);
wchar2_t* nox_itow(int val, wchar2_t* s, int radix);

#endif // NOX_STRING_H
