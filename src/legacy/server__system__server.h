#ifndef NOX_PORT_SERVER_SYSTEM_SERVER
#define NOX_PORT_SERVER_SYSTEM_SERVER

#include "defs.h"

unsigned int nox_server_NextObjectScriptID();
unsigned int nox_server_LastObjectScriptID();
void nox_server_SetLastObjectScriptID(unsigned int val);
void nullsub_25(uint32_t a1);
void sub_4D10F0(char* a1);
int nox_xxx_mapLoadRequired_4DCC80();
void sub_500510(char* a1);
int sub_51A920(int a1);
char* nox_xxx_getSomeMapName_4D0CF0();
int sub_4EF660(nox_object_t* a1p);
int sub_4E76C0();

#endif // NOX_PORT_SERVER_SYSTEM_SERVER
