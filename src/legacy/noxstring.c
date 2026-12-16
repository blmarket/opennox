#include "nox_wchar.h"
#include <ctype.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <wctype.h>

char* nox_itoa(int val, char* s, int radix);

wchar2_t* nox_itow(int val, wchar2_t* s, int radix) {
	char tmp[32];
	unsigned int i;

	nox_itoa(val, tmp, radix);
	for (i = 0; tmp[i]; i++)
		s[i] = tmp[i];
	s[i] = 0;

	return s;
}

wchar2_t* nox_wcscat(wchar2_t* dest, const wchar2_t* src) {
	wchar2_t* ret = dest;
	if (!src) {
		return ret;
	}

	while (*dest)
		dest++;

	while (*src)
		*dest++ = *src++;
	*dest = 0;

	return ret;
}

wchar2_t* nox_wcschr(wchar2_t* nox_wcs, wchar2_t wc) {
	size_t result;
	for (result = 0; nox_wcs[result]; result++)
		if (nox_wcs[result] == wc)
			return &nox_wcs[result];
	return NULL;
}

int nox_wcscmp(const wchar2_t* s1, const wchar2_t* s2) {
	if (s1 == s2)
		return 0;
	if (!s1)
		return -1;
	if (!s2)
		return +1;
	size_t result;
	for (result = 0; s1[result] && s1[result] == s2[result]; result++)
		;
	return s1[result] - s2[result];
}

wchar2_t* nox_wcscpy(wchar2_t* dest, const wchar2_t* src) {
	size_t result;
	for (result = 0; src[result]; result++)
		dest[result] = src[result];
	dest[result] = 0;
	return dest;
}

size_t nox_wcslen(const wchar2_t* nox_wcs) {
	size_t result;
	for (result = 0; nox_wcs[result]; result++)
		;
	return result;
}

wchar2_t* nox_wcsncpy(wchar2_t* dest, const wchar2_t* src, size_t n) {
	size_t result;
	for (result = 0; src[result] && result < n; result++)
		dest[result] = src[result];
	while (result < n)
		dest[result++] = 0;
	return dest;
}

size_t nox_wcsspn(const wchar2_t* nox_wcs, const wchar2_t* accept) {
	size_t i;

	for (i = 0; nox_wcs[i]; i++)
		if (!nox_wcschr(accept, nox_wcs[i]))
			break;

	return i;
}

wchar2_t* nox_wcstok(wchar2_t* str, const wchar2_t* delim) {
	static wchar2_t* next;
	size_t i;

	if (str == NULL)
		str = next;
	if (str == NULL)
		return NULL;

	// skip deliminators
	while (*str) {
		if (!nox_wcschr(delim, *str))
			break;
		str++;
	}

	if (!*str) {
		next = NULL;
		return NULL;
	}

	// lookup for next delim
	for (i = 0; str[i]; i++) {
		if (nox_wcschr(delim, str[i])) {
			str[i] = 0;
			next = &str[i + 1];
			return str;
		}
	}

	next = &str[i];
	return str;
}

int _nox_wcsicmp(const wchar2_t* string1, const wchar2_t* string2) {
	size_t i;

	for (i = 0; string1[i] && towlower(string1[i]) == towlower(string2[i]); i++)
		;

	return towlower(string1[i]) - towlower(string2[i]);
}

int nox_strcmpi(const char* _l, const char* _r) {
	// MUSL implementation
	const unsigned char *l=(void *)_l, *r=(void *)_r;
	for (; *l && *r && (*l == *r || tolower(*l) == tolower(*r)); l++, r++);
	int ret = tolower(*l) - tolower(*r);
	// Old code may expect this
	if (ret < -1) { ret = -1; }
	if (ret > +1) { ret = +1; }
	return ret;
}

int nox_strnicmp(const char* _l, const char* _r, int n) {
	// MUSL implementation
	const unsigned char *l=(void *)_l, *r=(void *)_r;
	if (!n--) { return 0; }
	for (; *l && *r && n && (*l == *r || tolower(*l) == tolower(*r)); l++, r++, n--);
	int ret = tolower(*l) - tolower(*r);
	// Old code may expect this
	if (ret < -1) { ret = -1; }
	if (ret > +1) { ret = +1; }
	return ret;
}

long nox_wcstol(const wchar2_t* nptr, wchar2_t** endptr, int base) {
	long result;
	size_t i, len = nox_wcslen(nptr);
	char *tmp, *ptr;

	tmp = calloc(len + 1, 1);

	for (i = 0; i < len; i++)
		tmp[i] = nptr[i] < 0x80 ? nptr[i] : 0x7f;
	tmp[i] = 0;

	result = strtol(tmp, &ptr, base);

	if (endptr)
		*endptr = &nptr[ptr - tmp];

	free(tmp);
	return result;
}
