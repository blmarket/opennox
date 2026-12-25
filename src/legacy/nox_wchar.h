#ifndef NOX_WCHAR_H
#define NOX_WCHAR_H

#include <stddef.h>
#include <stdint.h>

#include "static_assert.h"

typedef uint16_t wchar2_t;

_Static_assert(sizeof(wchar2_t) == 2, "wrong size of wchar2_t!");

#include "noxstring.h"

#endif // NOX_WCHAR_H
