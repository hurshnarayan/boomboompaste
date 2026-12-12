#ifndef BBP_WINDOW_DARWIN_H
#define BBP_WINDOW_DARWIN_H

#include <stdint.h>

typedef void (*bbpInvokeHandler)(uint64_t id, const char *name, const char *argsJSON, void *ctx);
typedef void (*bbpDispatchHandler)(uint64_t fnID);
typedef void (*bbpStateHandler)(int expanded);
typedef void (*bbpHotkeyHandler)(void);

void *bbpCreateNotchWindow(const char *title, int canvasW, int canvasH,
                           bbpInvokeHandler handler, void *ctx,
                           bbpDispatchHandler dispatchFn,
                           bbpStateHandler stateFn,
                           bbpHotkeyHandler hotkeyFn);
void bbpNavigate(void *winPtr, const char *url);
void bbpEval(void *winPtr, const char *js);
void bbpRunApp(void *winPtr);
void bbpTerminateApp(void);
void bbpDispatchMain(uint64_t fnID);

void bbpNotchStart(void *winPtr);
void bbpNotchStop(void *winPtr);
void bbpNotchSetCardDimensions(void *winPtr, int cardW, int cardH);
void bbpNotchSetPeekDimensions(void *winPtr, int notchW, int notchH);
void bbpNotchSetPinned(void *winPtr, int pinned);
void bbpNotchSetLocked(void *winPtr, int locked);
void bbpNotchSetExpanded(void *winPtr, int open);
void bbpNotchSuppressHoverUntilExit(void *winPtr);
void bbpNotchSetOverlayInteractive(void *winPtr, int active);
void bbpNotchSetArcZone(void *winPtr, int wingW, int wingH);

void bbpStartDrag(void *winPtr);
void bbpMinimizeWindow(void *winPtr);
char *bbpPickOpenImageFile(void *winPtr);
char *bbpPickOpenImageFiles(void *winPtr);
char *bbpPickOutputFolder(void *winPtr);
char *bbpPickSaveImageFile(void *winPtr, const char *suggestedName, const char *ext);
char *bbpPickSavePDFFile(void *winPtr, const char *suggestedName);

#endif
