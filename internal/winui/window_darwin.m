//go:build darwin

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import <Carbon/Carbon.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#import <QuartzCore/QuartzCore.h>
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include "window_darwin.h"

static void bbpRunOnMainSync(void (^block)(void)) {
	if ([NSThread isMainThread]) {
		block();
	} else {
		dispatch_sync(dispatch_get_main_queue(), block);
	}
}

@interface BBPWebView : WKWebView
@end

@implementation BBPWebView
- (BOOL)acceptsFirstMouse:(NSEvent *)event {
	(void)event;
	return YES;
}
@end

@interface BBPNotchPanel : NSPanel
@property (nonatomic, weak) WKWebView *webView;
@end

@interface BBPNotchDelegate : NSObject <NSApplicationDelegate, NSWindowDelegate, WKScriptMessageHandler, WKNavigationDelegate>
@property (nonatomic, assign) BBPNotchPanel *panel;
@property (nonatomic, assign) WKWebView *webView;
@property (nonatomic, strong) NSStatusItem *statusItem;
@property (nonatomic, assign) bbpInvokeHandler invokeHandler;
@property (nonatomic, assign) void *invokeCtx;
@property (nonatomic, assign) bbpStateHandler stateHandler;
@property (nonatomic, assign) bbpHotkeyHandler hotkeyHandler;

@property (nonatomic, assign) int canvasW;
@property (nonatomic, assign) int canvasH;
@property (nonatomic, assign) int notchW;
@property (nonatomic, assign) int notchH;
@property (nonatomic, assign) int cardW;
@property (nonatomic, assign) int cardH;
@property (nonatomic, assign) int wingW;
@property (nonatomic, assign) int wingH;
@property (nonatomic, assign) int topOffset;
@property (nonatomic, assign) BOOL expanded;
@property (nonatomic, assign) BOOL pinned;
@property (nonatomic, assign) BOOL locked;
@property (nonatomic, assign) BOOL modalOpen;
@property (nonatomic, assign) BOOL overlayInteractive;
@property (nonatomic, assign) BOOL clickThrough;
@property (nonatomic, assign) BOOL suppressHoverUntilExit;
@property (nonatomic, assign) BOOL hotkeyRegistered;
@property (nonatomic, assign) EventHotKeyRef pasteHotKeyRef;
@property (nonatomic, strong) NSTimer *pollTimer;
@property (nonatomic, strong) id globalClickMonitor;
@property (nonatomic, strong) id localClickMonitor;
@property (nonatomic, strong) NSDate *leaveSince;
@property (nonatomic, strong) NSDate *startupUntil;
@property (nonatomic, strong) NSDate *suppressHoverUntil;
- (BOOL)isPointInCard:(NSPoint)pt;
- (BOOL)isPointInNotch:(NSPoint)pt;
- (void)dismissFromOutside:(BOOL)force;
@end

static BBPNotchDelegate *gDelegate = nil;
static bbpDispatchHandler gDispatchFn = NULL;

@implementation BBPNotchPanel
- (BOOL)canBecomeKeyWindow {
	return YES;
}
- (BOOL)canBecomeMainWindow {
	return YES;
}
- (NSRect)constrainFrameRect:(NSRect)frameRect toScreen:(NSScreen *)screen {
	(void)screen;
	// Allow the notch panel to sit flush at the very top edge over the macOS menu bar.
	return frameRect;
}
- (void)sendEvent:(NSEvent *)event {
	[super sendEvent:event];
	if (event.type == NSEventTypeLeftMouseDown) {
		[self makeKeyAndOrderFront:nil];
		if (![NSApp isActive]) {
			[NSApp activateIgnoringOtherApps:YES];
		}
	}
}
- (BOOL)performKeyEquivalent:(NSEvent *)event {
	if ([super performKeyEquivalent:event]) {
		return YES;
	}
	if (event.keyCode == kVK_Escape && gDelegate && gDelegate.expanded && !gDelegate.modalOpen && !gDelegate.overlayInteractive) {
		[gDelegate dismissFromOutside:YES];
		return YES;
	}
	NSEventModifierFlags flags = [event modifierFlags] & NSEventModifierFlagDeviceIndependentFlagsMask;
	if (flags == NSEventModifierFlagCommand && [[[event charactersIgnoringModifiers] lowercaseString] isEqualToString:@"v"]) {
		if (self.webView) {
			[self.webView evaluateJavaScript:@"window.__bbpHotkeyPaste && window.__bbpHotkeyPaste()" completionHandler:nil];
			return YES;
		}
	}
	return NO;
}
- (void)cancelOperation:(id)sender {
	(void)sender;
	if (gDelegate && gDelegate.expanded && !gDelegate.modalOpen && !gDelegate.overlayInteractive) {
		[gDelegate dismissFromOutside:YES];
	}
}
@end

static OSStatus bbpHotKeyCarbonCallback(EventHandlerCallRef nextHandler, EventRef theEvent, void *userData) {
	(void)nextHandler;
	(void)theEvent;
	(void)userData;
	if (gDelegate && gDelegate.hotkeyHandler) {
		gDelegate.hotkeyHandler();
	}
	return noErr;
}

@implementation BBPNotchDelegate

- (BOOL)applicationShouldTerminateAfterLastWindowClosed:(NSApplication *)sender {
	(void)sender;
	return NO;
}

- (BOOL)applicationShouldHandleReopen:(NSApplication *)sender hasVisibleWindows:(BOOL)flag {
	(void)sender;
	(void)flag;
	[self setExpandedState:YES];
	return YES;
}

- (void)statusOpenNotch:(id)sender {
	(void)sender;
	[NSApp activateIgnoringOtherApps:YES];
	[self setExpandedState:YES];
}

- (void)statusQuitApp:(id)sender {
	(void)sender;
	bbpTerminateApp();
}

- (void)applicationWillTerminate:(NSNotification *)notification {
	(void)notification;
	NSLog(@"[BBP] applicationWillTerminate");
}

- (void)windowWillClose:(NSNotification *)notification {
	(void)notification;
	NSLog(@"[BBP] windowWillClose");
}

- (void)webViewWebContentProcessDidTerminate:(WKWebView *)webView {
	NSLog(@"[BBP] WebContent process terminated; reloading");
	[webView reload];
}

- (void)webView:(WKWebView *)webView didFinishNavigation:(WKNavigation *)navigation {
	(void)webView;
	(void)navigation;
	if (self.stateHandler) {
		self.stateHandler(self.expanded ? 1 : 0);
	}
}

- (void)userContentController:(WKUserContentController *)userContentController
      didReceiveScriptMessage:(WKScriptMessage *)message {
	(void)userContentController;
	if (![message.body isKindOfClass:[NSDictionary class]]) {
		return;
	}
	NSDictionary *dict = (NSDictionary *)message.body;
	NSNumber *idNum = dict[@"id"];
	NSString *name = dict[@"name"];
	NSString *args = dict[@"args"];
	if (!idNum || !name) {
		return;
	}
	if ([name isEqualToString:@"bbpWindowDrag"] && self.panel) {
		// Notch HUD stays anchored at top-center of the screen.
	}
	if (self.invokeHandler) {
		const char *cName = [name UTF8String];
		const char *cArgs = args ? [args UTF8String] : "[]";
		self.invokeHandler([idNum unsignedLongLongValue], cName, cArgs, self.invokeCtx);
	}
}

- (void)setPasteHotKeyActive:(BOOL)active {
	if (active == self.hotkeyRegistered) {
		return;
	}
	if (active) {
		EventHotKeyID hotKeyID;
		hotKeyID.signature = 'BBPV';
		hotKeyID.id = 1;
		OSStatus st = RegisterEventHotKey(kVK_ANSI_V, cmdKey, hotKeyID, GetApplicationEventTarget(), 0, &_pasteHotKeyRef);
		if (st == noErr) {
			self.hotkeyRegistered = YES;
		}
	} else {
		if (_pasteHotKeyRef) {
			UnregisterEventHotKey(_pasteHotKeyRef);
			_pasteHotKeyRef = NULL;
		}
		self.hotkeyRegistered = NO;
	}
}

- (void)applyClickThrough:(BOOL)passThrough {
	if (self.clickThrough == passThrough) {
		return;
	}
	self.clickThrough = passThrough;
	[self.panel setIgnoresMouseEvents:passThrough];
}

- (void)setExpandedState:(BOOL)open {
	if (self.expanded == open) {
		return;
	}
	self.expanded = open;
	if (open) {
		// Use NSPopUpMenuWindowLevel while open so top-edge HUD buttons inside
		// the 0..37px menu bar band still receive clicks ahead of WindowServer.
		[self.panel setLevel:NSPopUpMenuWindowLevel];
		[self.panel orderFrontRegardless];
		[self applyClickThrough:NO];
	} else {
		[self applyClickThrough:YES];
		[self setPasteHotKeyActive:NO];
		[self.panel setLevel:NSStatusWindowLevel];
	}
	if (self.stateHandler) {
		self.stateHandler(open ? 1 : 0);
	}
}

- (BOOL)isPointInCard:(NSPoint)pt {
	if (!self.panel) return NO;
	NSRect pf = [self.panel frame];
	CGFloat centerX = NSMidX(pf);
	CGFloat topY = NSMaxY(pf);
	CGFloat dx = fabs(pt.x - centerX);
	if (dx <= ((CGFloat)self.cardW * 0.5 + 6.0) &&
	    pt.y <= topY + 2.0 &&
	    pt.y >= topY - ((CGFloat)self.topOffset + (CGFloat)self.cardH + 8.0)) {
		return YES;
	}
	if (self.wingW > self.cardW && self.wingH > 0) {
		return dx <= ((CGFloat)self.wingW * 0.5 + 10.0) &&
		       pt.y <= topY + 2.0 &&
		       pt.y >= topY - ((CGFloat)self.wingH + 10.0);
	}
	return NO;
}

- (BOOL)isPointInNotch:(NSPoint)pt {
	if (!self.panel) return NO;
	NSRect pf = [self.panel frame];
	CGFloat centerX = NSMidX(pf);
	CGFloat topY = NSMaxY(pf);
	return fabs(pt.x - centerX) <= ((CGFloat)self.notchW * 0.5 + 16.0) &&
	       pt.y <= topY + 2.0 &&
	       pt.y >= topY - ((CGFloat)self.notchH + 8.0);
}

- (void)dismissFromOutside:(BOOL)force {
	if (!self.expanded || self.modalOpen) {
		return;
	}
	if (!force && self.pinned) {
		return;
	}
	if (force && self.pinned) {
		self.pinned = NO;
	}
	self.locked = NO;
	self.startupUntil = nil;
	self.leaveSince = nil;
	if (self.webView) {
		NSString *js = force ? @"window.__bbpDismiss && window.__bbpDismiss(true)" : @"window.__bbpDismiss && window.__bbpDismiss(false)";
		[self.webView evaluateJavaScript:js completionHandler:nil];
	}
	[self setExpandedState:NO];
}

- (void)pollCursor:(NSTimer *)timer {
	(void)timer;
	if (!self.panel || self.modalOpen) {
		return;
	}
	if (self.overlayInteractive && self.expanded) {
		[self applyClickThrough:NO];
		self.leaveSince = nil;
		return;
	}
	NSPoint pt = [NSEvent mouseLocation];
	BOOL inNotch = [self isPointInNotch:pt];
	BOOL inCard = [self isPointInCard:pt];

	BOOL inStartupPeek = (self.startupUntil && [[NSDate date] compare:self.startupUntil] == NSOrderedAscending);
	if (inStartupPeek && inCard) {
		self.startupUntil = nil;
	}

	if (!self.expanded) {
		[self setPasteHotKeyActive:NO];
		self.leaveSince = nil;
		BOOL suppressHover = (self.suppressHoverUntil && [[NSDate date] compare:self.suppressHoverUntil] == NSOrderedAscending);
		if (self.suppressHoverUntilExit) {
			if (!inNotch) self.suppressHoverUntilExit = NO;
			suppressHover = YES;
		}
		if (inNotch && !suppressHover) {
			[self setExpandedState:YES];
		}
	} else {
		[self applyClickThrough:!inCard];
		[self setPasteHotKeyActive:(inCard && ![NSApp isActive])];
		if (inCard || self.pinned || self.locked || inStartupPeek) {
			self.leaveSince = nil;
		} else {
			if (!self.leaveSince) {
				self.leaveSince = [NSDate date];
			} else if ([[NSDate date] timeIntervalSinceDate:self.leaveSince] >= 0.12) {
				self.leaveSince = nil;
				if (self.webView) {
					[self.webView evaluateJavaScript:@"window.__bbpHoverOut && window.__bbpHoverOut()" completionHandler:nil];
				}
				[self setExpandedState:NO];
			}
		}
	}
}

@end

static void bbpSetupMainMenu(void) {
	NSMenu *mainMenu = [[NSMenu alloc] init];

	NSMenuItem *appItem = [[NSMenuItem alloc] init];
	[mainMenu addItem:appItem];
	NSMenu *appMenu = [[NSMenu alloc] initWithTitle:@"Sizzie"];
	[appMenu addItemWithTitle:@"Quit Sizzie" action:@selector(terminate:) keyEquivalent:@"q"];
	[appItem setSubmenu:appMenu];

	NSMenuItem *editItem = [[NSMenuItem alloc] init];
	[mainMenu addItem:editItem];
	NSMenu *editMenu = [[NSMenu alloc] initWithTitle:@"Edit"];
	[editMenu addItemWithTitle:@"Undo" action:@selector(undo:) keyEquivalent:@"z"];
	[editMenu addItemWithTitle:@"Redo" action:@selector(redo:) keyEquivalent:@"Z"];
	[editMenu addItem:[NSMenuItem separatorItem]];
	[editMenu addItemWithTitle:@"Cut" action:@selector(cut:) keyEquivalent:@"x"];
	[editMenu addItemWithTitle:@"Copy" action:@selector(copy:) keyEquivalent:@"c"];
	[editMenu addItemWithTitle:@"Paste" action:@selector(paste:) keyEquivalent:@"v"];
	[editMenu addItemWithTitle:@"Select All" action:@selector(selectAll:) keyEquivalent:@"a"];
	[editItem setSubmenu:editMenu];

	[NSApp setMainMenu:mainMenu];
}

static NSString *bbpBridgeScript(void) {
	return @"(function() {"
		"if (window.__bbpBridgeInstalled) return;"
		"window.__bbpBridgeInstalled = true;"
		"let nextId = 1;"
		"const pending = new Map();"
		"window.__bbpResolve = function(id, payload) {"
		"  const entry = pending.get(id);"
		"  if (!entry) return;"
		"  pending.delete(id);"
		"  entry.resolve(payload);"
		"};"
		"window.__bbpReject = function(id, message) {"
		"  const entry = pending.get(id);"
		"  if (!entry) return;"
		"  pending.delete(id);"
		"  entry.reject(new Error(message || 'error'));"
		"};"
		"const names = ["
		"  'bbpBootstrap','bbpParseRule','bbpSetSourceDataURL',"
		"  'bbpPickFile','bbpPasteClipboard','bbpProcess','bbpStartProcess','bbpCancelProcess','bbpPostCrop',"
		"  'bbpSetSlotDataURL','bbpPickSlotFile','bbpPasteSlotClipboard','bbpSwapSlots','bbpStartStitchA4',"
		"  'bbpCopyAgain','bbpSaveAs','bbpRevealOutput',"
		"  'bbpGetBatch','bbpPickBatchFiles','bbpAddBatchFiles','bbpRerunBatchJob','bbpApplyRuleToBatch',"
		"  'bbpSelectBatchJob','bbpRemoveBatchJob','bbpClearBatchDone','bbpCancelBatch',"
		"  'bbpCopyBatchJob','bbpSaveBatchJob','bbpRevealBatchJob','bbpSaveAllBatch',"
		"  'bbpSetArcZone',"
		"  'bbpGetAccountState','bbpCreateDodoCustomerPortalSession','bbpDownloadDodoInvoice',"
		"  'bbpSendAuthCode','bbpVerifyAuthCode','bbpActivateLicense',"
		"  'bbpSignOut','bbpDeleteAccountData','bbpUpdateSettings','bbpOpenExternalURL',"
		"  'bbpStartBrowserSignIn','bbpStartGoogleSignIn',"
		"  'bbpWindowDrag','bbpWindowMinimize','bbpWindowClose',"
		"  'bbpSetAlwaysOnTop','bbpResize','bbpSetPeekSize','bbpSetInteractionLock','bbpSetExpanded','bbpSuppressHoverUntilExit','bbpSetOverlayInteractive'"
		"];"
		"for (const name of names) {"
		"  window[name] = function(...args) {"
		"    return new Promise((resolve, reject) => {"
		"      const id = nextId++;"
		"      pending.set(id, { resolve, reject });"
		"      window.webkit.messageHandlers.bbp.postMessage({"
		"        id: id,"
		"        name: name,"
		"        args: JSON.stringify(args)"
		"      });"
		"    });"
		"  };"
		"}"
		"})();";
}

void *bbpCreateNotchWindow(const char *title, int canvasW, int canvasH,
                           bbpInvokeHandler handler, void *ctx,
                           bbpDispatchHandler dispatchFn,
                           bbpStateHandler stateFn,
                           bbpHotkeyHandler hotkeyFn) {
	__block void *result = NULL;
	gDispatchFn = dispatchFn;

	bbpRunOnMainSync(^{
		[[NSProcessInfo processInfo] disableAutomaticTermination:@"Sizzie notch utility"];
		[[NSProcessInfo processInfo] disableSuddenTermination];
		[NSApplication sharedApplication];
		[NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
		bbpSetupMainMenu();

		EventTypeSpec spec;
		spec.eventClass = kEventClassKeyboard;
		spec.eventKind = kEventHotKeyPressed;
		InstallApplicationEventHandler(NewEventHandlerUPP(bbpHotKeyCarbonCallback), 1, &spec, NULL, NULL);

		gDelegate = [[BBPNotchDelegate alloc] init];
		gDelegate.invokeHandler = handler;
		gDelegate.invokeCtx = ctx;
		gDelegate.stateHandler = stateFn;
		gDelegate.hotkeyHandler = hotkeyFn;
		gDelegate.notchW = 92;
		gDelegate.notchH = 22;
		gDelegate.cardW = 492;
		gDelegate.cardH = 172;
		gDelegate.topOffset = 0;
		gDelegate.clickThrough = YES;
		[NSApp setDelegate:gDelegate];

		NSScreen *scr = [NSScreen mainScreen] ?: [[NSScreen screens] firstObject];
		NSRect sf = scr ? [scr frame] : NSMakeRect(0, 0, 1440, 900);
		CGFloat fullW = sf.size.width;
		CGFloat fullH = sf.size.height;
		(void)canvasW;
		(void)canvasH;
		gDelegate.canvasW = (int)fullW;
		gDelegate.canvasH = (int)fullH;

		CGFloat x = sf.origin.x;
		CGFloat windowTop = NSMaxY(sf);
		CGFloat y = windowTop - fullH;

		NSRect frame = NSMakeRect(x, y, fullW, fullH);
		NSUInteger mask = NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel;
		BBPNotchPanel *panel = [[BBPNotchPanel alloc] initWithContentRect:frame
		                                                         styleMask:mask
		                                                           backing:NSBackingStoreBuffered
		                                                             defer:NO];
		[panel setTitle:(title ? [NSString stringWithUTF8String:title] : @"Sizzie")];
		[panel setOpaque:NO];
		[panel setBackgroundColor:[NSColor clearColor]];
		[panel setHasShadow:NO];
		[panel setLevel:NSPopUpMenuWindowLevel];
		[panel setCollectionBehavior:NSWindowCollectionBehaviorCanJoinAllSpaces |
		                             NSWindowCollectionBehaviorFullScreenAuxiliary |
		                             NSWindowCollectionBehaviorStationary |
		                             NSWindowCollectionBehaviorIgnoresCycle];
		[panel setHidesOnDeactivate:NO];
		[panel setCanHide:NO];
		[panel setFloatingPanel:YES];
		[panel setBecomesKeyOnlyIfNeeded:NO];
		[panel setMovableByWindowBackground:NO];
		[panel setReleasedWhenClosed:NO];
		[panel setIgnoresMouseEvents:YES];
		[panel setDelegate:gDelegate];

		WKWebViewConfiguration *cfg = [[WKWebViewConfiguration alloc] init];
		cfg.mediaTypesRequiringUserActionForPlayback = WKAudiovisualMediaTypeNone;
		WKUserContentController *ucc = [[WKUserContentController alloc] init];
		WKUserScript *script = [[WKUserScript alloc] initWithSource:bbpBridgeScript()
		                                              injectionTime:WKUserScriptInjectionTimeAtDocumentStart
		                                           forMainFrameOnly:YES];
		[ucc addUserScript:script];
		[ucc addScriptMessageHandler:gDelegate name:@"bbp"];
		cfg.userContentController = ucc;

		BBPWebView *webView = [[BBPWebView alloc] initWithFrame:[[panel contentView] bounds] configuration:cfg];
		[webView setAutoresizingMask:NSViewWidthSizable | NSViewHeightSizable];
		[webView setValue:@NO forKey:@"drawsBackground"];
		[webView setAllowsMagnification:NO];

		[[panel contentView] addSubview:webView];
		[webView setNavigationDelegate:gDelegate];
		panel.webView = webView;

		gDelegate.panel = panel;
		gDelegate.webView = webView;

		// Top-right macOS menu bar item so user can always open or quit Sizzie.
		NSStatusItem *statusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
		if (statusItem.button) {
			NSImage *icon = [NSImage imageWithSize:NSMakeSize(16, 16) flipped:NO drawingHandler:^BOOL(NSRect dstRect) {
				(void)dstRect;
				[[NSColor labelColor] setStroke];
				NSBezierPath *outer = [NSBezierPath bezierPathWithRoundedRect:NSMakeRect(1.5, 2.5, 13, 11) xRadius:3 yRadius:3];
				[outer setLineWidth:1.4];
				[outer stroke];
				NSBezierPath *pill = [NSBezierPath bezierPathWithRoundedRect:NSMakeRect(4.5, 10.2, 7, 1.8) xRadius:0.9 yRadius:0.9];
				[[NSColor labelColor] setFill];
				[pill fill];
				return YES;
			}];
			[icon setTemplate:YES];
			statusItem.button.image = icon;
			statusItem.button.toolTip = @"Sizzie";
		}
		NSMenu *statusMenu = [[NSMenu alloc] init];
		NSMenuItem *openItem = [[NSMenuItem alloc] initWithTitle:@"Open Notch" action:@selector(statusOpenNotch:) keyEquivalent:@""];
		[openItem setTarget:gDelegate];
		[statusMenu addItem:openItem];
		[statusMenu addItem:[NSMenuItem separatorItem]];
		NSMenuItem *quitItem = [[NSMenuItem alloc] initWithTitle:@"Quit Sizzie" action:@selector(statusQuitApp:) keyEquivalent:@"q"];
		[quitItem setTarget:gDelegate];
		[statusMenu addItem:quitItem];
		statusItem.menu = statusMenu;
		gDelegate.statusItem = statusItem;

		result = (__bridge_retained void *)panel;
	});
	return result;
}

void bbpNavigate(void *winPtr, const char *url) {
	(void)winPtr;
	if (!url) return;
	NSString *urlStr = [NSString stringWithUTF8String:url];
	dispatch_async(dispatch_get_main_queue(), ^{
		if (gDelegate && gDelegate.webView && urlStr) {
			NSURL *u = [NSURL URLWithString:urlStr];
			if (u) {
				[gDelegate.webView loadRequest:[NSURLRequest requestWithURL:u]];
			}
		}
	});
}

void bbpEval(void *winPtr, const char *js) {
	(void)winPtr;
	if (!js) return;
	NSString *jsStr = [NSString stringWithUTF8String:js];
	dispatch_async(dispatch_get_main_queue(), ^{
		if (gDelegate && gDelegate.webView && jsStr) {
			[gDelegate.webView evaluateJavaScript:jsStr completionHandler:nil];
		}
	});
}

void bbpRunApp(void *winPtr) {
	NSWindow *win = (__bridge NSWindow *)winPtr;
	[win orderFrontRegardless];
	[NSApp run];
}

void bbpTerminateApp(void) {
	NSLog(@"[BBP] bbpTerminateApp requested");
	dispatch_async(dispatch_get_main_queue(), ^{
		if (gDelegate) {
			[gDelegate setPasteHotKeyActive:NO];
		}
		[NSApp terminate:nil];
	});
}

void bbpDispatchMain(uint64_t fnID) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (gDispatchFn) {
			gDispatchFn(fnID);
		}
	});
}

void bbpNotchStart(void *winPtr) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		if (gDelegate.pollTimer) {
			[gDelegate.pollTimer invalidate];
		}
		// Briefly spring open on launch so the user sees the notch at top center,
		// then dock cleanly into the top capsule if not hovered/pinned.
		gDelegate.startupUntil = [NSDate dateWithTimeIntervalSinceNow:1.2];
		[gDelegate setExpandedState:YES];

		NSTimer *t = [NSTimer timerWithTimeInterval:(1.0 / 60.0)
		                                     target:gDelegate
		                                   selector:@selector(pollCursor:)
		                                   userInfo:nil
		                                    repeats:YES];
		[[NSRunLoop mainRunLoop] addTimer:t forMode:NSRunLoopCommonModes];
		gDelegate.pollTimer = t;

		if (!gDelegate.globalClickMonitor) {
			gDelegate.globalClickMonitor = [NSEvent addGlobalMonitorForEventsMatchingMask:(NSEventMaskLeftMouseDown | NSEventMaskRightMouseDown)
			                                                                      handler:^(NSEvent *ev) {
				(void)ev;
				if (!gDelegate || !gDelegate.expanded || gDelegate.pinned || gDelegate.modalOpen || gDelegate.overlayInteractive) return;
				NSPoint pt = [NSEvent mouseLocation];
				if (![gDelegate isPointInCard:pt] && ![gDelegate isPointInNotch:pt]) {
					[gDelegate dismissFromOutside:NO];
				}
			}];
		}
		if (!gDelegate.localClickMonitor) {
			gDelegate.localClickMonitor = [NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskLeftMouseDown
			                                                                    handler:^NSEvent *(NSEvent *ev) {
				if (gDelegate && gDelegate.expanded && !gDelegate.pinned && !gDelegate.modalOpen && !gDelegate.overlayInteractive) {
					NSPoint pt = [NSEvent mouseLocation];
					if (![gDelegate isPointInCard:pt] && ![gDelegate isPointInNotch:pt]) {
						[gDelegate dismissFromOutside:NO];
					}
				}
				return ev;
			}];
		}
	});
}

void bbpNotchStop(void *winPtr) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		if (gDelegate.pollTimer) {
			[gDelegate.pollTimer invalidate];
			gDelegate.pollTimer = nil;
		}
		if (gDelegate.globalClickMonitor) {
			[NSEvent removeMonitor:gDelegate.globalClickMonitor];
			gDelegate.globalClickMonitor = nil;
		}
		if (gDelegate.localClickMonitor) {
			[NSEvent removeMonitor:gDelegate.localClickMonitor];
			gDelegate.localClickMonitor = nil;
		}
		[gDelegate setPasteHotKeyActive:NO];
	});
}

void bbpNotchSetCardDimensions(void *winPtr, int cardW, int cardH) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		gDelegate.cardW = cardW;
		gDelegate.cardH = cardH;
	});
}

void bbpNotchSetPeekDimensions(void *winPtr, int notchW, int notchH) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		gDelegate.notchW = notchW;
		gDelegate.notchH = notchH;
	});
}

void bbpNotchSetPinned(void *winPtr, int pinned) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		gDelegate.pinned = (pinned != 0);
		if (gDelegate.pinned) {
			[gDelegate setExpandedState:YES];
		}
	});
}

void bbpNotchSetLocked(void *winPtr, int locked) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		gDelegate.locked = (locked != 0);
		if (gDelegate.locked) {
			[gDelegate setExpandedState:YES];
		}
	});
}

void bbpNotchSetExpanded(void *winPtr, int open) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		if (open != 0) {
			gDelegate.startupUntil = [NSDate dateWithTimeIntervalSinceNow:1.4];
			gDelegate.suppressHoverUntil = nil;
		} else {
			gDelegate.startupUntil = nil;
			gDelegate.suppressHoverUntil = [NSDate dateWithTimeIntervalSinceNow:0.75];
		}
		[gDelegate setExpandedState:(open != 0)];
	});
}

void bbpNotchSuppressHoverUntilExit(void *winPtr) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		gDelegate.suppressHoverUntilExit = YES;
		gDelegate.startupUntil = nil;
		[gDelegate setExpandedState:NO];
	});
}

void bbpNotchSetOverlayInteractive(void *winPtr, int active) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		gDelegate.overlayInteractive = (active != 0);
		if (gDelegate.overlayInteractive) {
			[gDelegate setExpandedState:YES];
			[gDelegate applyClickThrough:NO];
		}
	});
}

void bbpNotchSetArcZone(void *winPtr, int wingW, int wingH) {
	(void)winPtr;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!gDelegate) return;
		gDelegate.wingW = wingW;
		gDelegate.wingH = wingH;
	});
}

void bbpStartDrag(void *winPtr) {
	(void)winPtr;
}

void bbpMinimizeWindow(void *winPtr) {
	(void)winPtr;
	bbpNotchSetExpanded(winPtr, 0);
}

static char *bbpRunSaveOrOpenPanel(NSSavePanel * (^createPanel)(void)) {
	__block char *selected = NULL;
	void (^prepareState)(void) = ^{
		if (gDelegate) {
			gDelegate.modalOpen = YES;
			gDelegate.startupUntil = nil;
			gDelegate.suppressHoverUntil = [NSDate dateWithTimeIntervalSinceNow:0.75];
			[gDelegate setExpandedState:NO];
		}
		[NSApp activateIgnoringOtherApps:YES];
	};

	if ([NSThread isMainThread]) {
		prepareState();
		NSSavePanel *panel = createPanel();
		if ([panel runModal] == NSModalResponseOK) {
			NSURL *url = [panel URL];
			if (url && [url path]) {
				selected = strdup([[url path] UTF8String]);
			}
		}
		if (gDelegate) gDelegate.modalOpen = NO;
		return selected;
	}

	dispatch_semaphore_t sem = dispatch_semaphore_create(0);
	dispatch_async(dispatch_get_main_queue(), ^{
		prepareState();
		NSSavePanel *panel = createPanel();
		[panel beginWithCompletionHandler:^(NSModalResponse result) {
			if (result == NSModalResponseOK) {
				NSURL *url = [panel URL];
				if (url && [url path]) {
					selected = strdup([[url path] UTF8String]);
				}
			}
			if (gDelegate) gDelegate.modalOpen = NO;
			dispatch_semaphore_signal(sem);
		}];
	});
	dispatch_semaphore_wait(sem, DISPATCH_TIME_FOREVER);
	return selected;
}

char *bbpPickOpenImageFile(void *winPtr) {
	(void)winPtr;
	return bbpRunSaveOrOpenPanel(^NSSavePanel *{
		NSOpenPanel *panel = [NSOpenPanel openPanel];
		[panel setTitle:@"Select Image"];
		[panel setCanChooseFiles:YES];
		[panel setCanChooseDirectories:NO];
		[panel setAllowsMultipleSelection:NO];
		if (@available(macOS 11.0, *)) {
			NSMutableArray<UTType *> *types = [NSMutableArray arrayWithObjects:
				UTTypeJPEG, UTTypePNG, UTTypeGIF, UTTypeBMP, UTTypeWebP, nil];
			[panel setAllowedContentTypes:types];
		}
		return panel;
	});
}

char *bbpPickOpenImageFiles(void *winPtr) {
	(void)winPtr;
	__block char *jsonOut = NULL;
	void (^prepareState)(void) = ^{
		if (gDelegate) {
			gDelegate.modalOpen = YES;
			gDelegate.startupUntil = nil;
			gDelegate.suppressHoverUntil = [NSDate dateWithTimeIntervalSinceNow:0.75];
			[gDelegate setExpandedState:NO];
		}
		[NSApp activateIgnoringOtherApps:YES];
	};
	NSOpenPanel *(^buildPanel)(void) = ^NSOpenPanel *{
		NSOpenPanel *panel = [NSOpenPanel openPanel];
		[panel setTitle:@"Select Images for Batch"];
		[panel setCanChooseFiles:YES];
		[panel setCanChooseDirectories:NO];
		[panel setAllowsMultipleSelection:YES];
		if (@available(macOS 11.0, *)) {
			NSMutableArray<UTType *> *types = [NSMutableArray arrayWithObjects:
				UTTypeJPEG, UTTypePNG, UTTypeGIF, UTTypeBMP, UTTypeWebP, nil];
			[panel setAllowedContentTypes:types];
		}
		return panel;
	};
	char *(^encodeURLs)(NSArray<NSURL *> *) = ^char *(NSArray<NSURL *> *urls) {
		if (!urls || [urls count] == 0) return NULL;
		NSMutableArray<NSString *> *paths = [NSMutableArray arrayWithCapacity:[urls count]];
		for (NSURL *u in urls) {
			if ([u path]) [paths addObject:[u path]];
		}
		NSData *data = [NSJSONSerialization dataWithJSONObject:paths options:0 error:nil];
		if (!data) return NULL;
		NSString *s = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
		return s ? strdup([s UTF8String]) : NULL;
	};

	if ([NSThread isMainThread]) {
		prepareState();
		NSOpenPanel *panel = buildPanel();
		if ([panel runModal] == NSModalResponseOK) {
			jsonOut = encodeURLs([panel URLs]);
		}
		if (gDelegate) gDelegate.modalOpen = NO;
		return jsonOut;
	}
	dispatch_semaphore_t sem = dispatch_semaphore_create(0);
	dispatch_async(dispatch_get_main_queue(), ^{
		prepareState();
		NSOpenPanel *panel = buildPanel();
		[panel beginWithCompletionHandler:^(NSModalResponse result) {
			if (result == NSModalResponseOK) {
				jsonOut = encodeURLs([panel URLs]);
			}
			if (gDelegate) gDelegate.modalOpen = NO;
			dispatch_semaphore_signal(sem);
		}];
	});
	dispatch_semaphore_wait(sem, DISPATCH_TIME_FOREVER);
	return jsonOut;
}

char *bbpPickOutputFolder(void *winPtr) {
	(void)winPtr;
	return bbpRunSaveOrOpenPanel(^NSSavePanel *{
		NSOpenPanel *panel = [NSOpenPanel openPanel];
		[panel setTitle:@"Choose Export Folder"];
		[panel setPrompt:@"Save All Here"];
		[panel setCanChooseFiles:NO];
		[panel setCanChooseDirectories:YES];
		[panel setCanCreateDirectories:YES];
		[panel setAllowsMultipleSelection:NO];
		return panel;
	});
}

char *bbpPickSaveImageFile(void *winPtr, const char *suggestedName, const char *ext) {
	(void)winPtr;
	NSString *nameStr = suggestedName ? [NSString stringWithUTF8String:suggestedName] : @"";
	NSString *extStr = ext ? [[NSString stringWithUTF8String:ext] stringByTrimmingCharactersInSet:[NSCharacterSet characterSetWithCharactersInString:@"."]] : @"";
	return bbpRunSaveOrOpenPanel(^NSSavePanel *{
		NSSavePanel *panel = [NSSavePanel savePanel];
		[panel setTitle:@"Save Processed Image"];
		if ([nameStr length] > 0) {
			[panel setNameFieldStringValue:nameStr];
		}
		if ([extStr length] > 0) {
			if (@available(macOS 11.0, *)) {
				UTType *ut = [UTType typeWithFilenameExtension:extStr];
				if (ut) {
					[panel setAllowedContentTypes:@[ut]];
				}
			}
		}
		return panel;
	});
}

char *bbpPickSavePDFFile(void *winPtr, const char *suggestedName) {
	(void)winPtr;
	NSString *nameStr = suggestedName ? [NSString stringWithUTF8String:suggestedName] : @"";
	return bbpRunSaveOrOpenPanel(^NSSavePanel *{
		NSSavePanel *panel = [NSSavePanel savePanel];
		[panel setTitle:@"Save Invoice PDF"];
		if ([nameStr length] > 0) {
			[panel setNameFieldStringValue:nameStr];
		}
		if (@available(macOS 11.0, *)) {
			UTType *pdfType = [UTType typeWithFilenameExtension:@"pdf"];
			if (pdfType) {
				[panel setAllowedContentTypes:@[pdfType]];
			}
		}
		return panel;
	});
}
