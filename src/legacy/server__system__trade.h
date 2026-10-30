#ifndef NOX_PORT_SERVER_SYSTEM_TRADE
#define NOX_PORT_SERVER_SYSTEM_TRADE

#include "defs.h"

int sub_50E7A0(nox_trade_session_t* a1, int a2);
int nox_xxx_servSendShopItems_50F280(int a1, nox_trade_session_t* a2);
int sub_510540(int a1);
int sub_5105D0(int a1);
int sub_50FAE0(int a1, int a2, int a3, int a4, int a5);
int sub_5104F0(int a1, short a2);
nox_trade_session_t* nox_xxx_servShopStart_50EF10_trade(int a1, int a2);
nox_trade_session_t* nox_xxx_tradeSetPlayer_50F370(nox_trade_session_t* a1, int a2);
int nox_xxx_tradeP2PAddOffer2_50F820_trade(nox_trade_session_t* a1, int a2, float a3); // idb
void sub_5100C0_trade(int a1, nox_trade_session_t* a2, int a3);
float* sub_510640_trade(int a1, nox_trade_session_t* a2, int a3, float* a4);
uint32_t* sub_5109C0_trade(int* a1, int a2, uint32_t* a3);
uint32_t* sub_510BE0_trade(int* a1, int a2, uint32_t* a3);
void sub_510320(int a1, nox_trade_session_t* a2);

#endif // NOX_PORT_SERVER_SYSTEM_TRADE
