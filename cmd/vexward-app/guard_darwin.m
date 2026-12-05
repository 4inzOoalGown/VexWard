//go:build darwin

// The app's guard on macOS (WKWebView), on top of what Wails does (it
// refuses bridge calls from any page but its own): no navigation away from
// the app's page, no new windows, no downloads, no camera or microphone, no
// file dialogs. It stands in front of Wails' own delegates and hands them
// everything else. See guard_unix.go.

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#include "_cgo_export.h"

static volatile int vexward_state = 0;
static volatile long vexward_counts[5]; // navigations, frames, new windows, downloads, permissions
static char vexward_last[300];

static void vexward_note(int which, NSString *what, NSURL *url) {
	vexward_counts[which]++;
	snprintf(vexward_last, sizeof vexward_last, "%s %.200s", what.UTF8String, url ? url.absoluteString.UTF8String : "");
}

static BOOL vexward_ok(NSURL *url) {
	const char *s = url.absoluteString.UTF8String;
	return s != NULL && vexwardAllowedNavigation((char *)s) != 0;
}

@interface VexWardGuard : NSObject <WKNavigationDelegate, WKUIDelegate>
@property (assign) id inner; // Wails' WailsContext (it outlives the window)
@end

@implementation VexWardGuard
- (BOOL)respondsToSelector:(SEL)sel { return [super respondsToSelector:sel] || [self.inner respondsToSelector:sel]; }
- (id)forwardingTargetForSelector:(SEL)sel { return [self.inner respondsToSelector:sel] ? self.inner : nil; }

- (void)webView:(WKWebView *)w decidePolicyForNavigationAction:(WKNavigationAction *)a decisionHandler:(void (^)(WKNavigationActionPolicy))h {
	if (a.targetFrame == nil) { vexward_note(2, @"new window", a.request.URL); h(WKNavigationActionPolicyCancel); return; }
	if (!vexward_ok(a.request.URL)) {
		vexward_note(a.targetFrame.isMainFrame ? 0 : 1, @"navigation", a.request.URL);
		h(WKNavigationActionPolicyCancel);
		return;
	}
	if (a.shouldPerformDownload) { vexward_note(3, @"download", a.request.URL); h(WKNavigationActionPolicyCancel); return; }
	h(WKNavigationActionPolicyAllow);
}

- (void)webView:(WKWebView *)w decidePolicyForNavigationResponse:(WKNavigationResponse *)r decisionHandler:(void (^)(WKNavigationResponsePolicy))h {
	if (!r.canShowMIMEType) { vexward_note(3, @"download", r.response.URL); h(WKNavigationResponsePolicyCancel); return; }
	h(WKNavigationResponsePolicyAllow);
}

- (WKWebView *)webView:(WKWebView *)w createWebViewWithConfiguration:(WKWebViewConfiguration *)c forNavigationAction:(WKNavigationAction *)a windowFeatures:(WKWindowFeatures *)f {
	vexward_note(2, @"new window", a.request.URL);
	return nil;
}

- (void)webView:(WKWebView *)w requestMediaCapturePermissionForOrigin:(WKSecurityOrigin *)o initiatedByFrame:(WKFrameInfo *)f type:(WKMediaCaptureType)t decisionHandler:(void (^)(WKPermissionDecision))h API_AVAILABLE(macos(12.0)) {
	vexward_note(4, @"permission", nil);
	h(WKPermissionDecisionDeny);
}

- (void)webView:(WKWebView *)w runOpenPanelWithParameters:(WKOpenPanelParameters *)p initiatedByFrame:(WKFrameInfo *)f completionHandler:(void (^)(NSArray<NSURL *> *))h {
	vexward_note(4, @"file dialog", nil);
	h(nil);
}
@end

static VexWardGuard *vexward_guard; // kept: WKWebView holds its delegates weakly

static WKWebView *vexward_find(NSView *v) {
	if ([v isKindOfClass:[WKWebView class]]) return (WKWebView *)v;
	for (NSView *s in v.subviews) {
		WKWebView *w = vexward_find(s);
		if (w) return w;
	}
	return nil;
}

static void vexward_attach(void) {
	if (vexward_state != 0) return;
	WKWebView *w = nil;
	for (NSWindow *win in NSApp.windows) {
		w = vexward_find(win.contentView);
		if (w) break;
	}
	if (w == nil) return; // not made yet: Go asks again
	id nav = w.navigationDelegate, ui = w.UIDelegate;
	if (nav == nil || (ui != nil && ui != nav)) {
		snprintf(vexward_last, sizeof vexward_last, "unexpected delegates");
		vexward_state = -1;
		return;
	}
	vexward_guard = [[VexWardGuard alloc] init];
	vexward_guard.inner = nav;
	w.navigationDelegate = vexward_guard;
	w.UIDelegate = vexward_guard;
	if (@available(macOS 13.3, *)) { w.inspectable = NO; }
	w.configuration.preferences.javaScriptCanOpenWindowsAutomatically = NO;
	vexward_state = 1;
}

void vexward_guard_try(void) {
	if ([NSThread isMainThread]) { vexward_attach(); return; }
	dispatch_async(dispatch_get_main_queue(), ^{ vexward_attach(); });
}
int vexward_guard_state(void) { return vexward_state; }
long vexward_guard_count(int which) { return (which >= 0 && which < 5) ? vexward_counts[which] : 0; }
const char *vexward_guard_last(void) { return vexward_last; }
const char *vexward_engine(void) { return "WKWebView"; }
const char *vexward_guard_trouble(void) { return ""; }

// The person's own temporary folder, as macOS keeps it (whatever $TMPDIR
// says: the service starts the app without it).
static char vexward_tmp[1024];
const char *vexward_temp_dir(void) {
	snprintf(vexward_tmp, sizeof vexward_tmp, "%s", NSTemporaryDirectory().UTF8String);
	return vexward_tmp;
}
void vexward_guard_debug(int on) {}
void vexward_gl_renderer(char *out, int n) { out[0] = 0; } // WKWebView says what it has

// ---- a secret, in a window of the app's own (never on the page) ----

static void vexward_private(NSString *title, NSString *text) {
	NSAlert *a = [[NSAlert alloc] init];
	a.messageText = title;
	a.alertStyle = NSAlertStyleInformational;
	NSTextField *f = [NSTextField wrappingLabelWithString:text];
	f.selectable = YES;
	f.preferredMaxLayoutWidth = 420;
	[f setFrameSize:[f fittingSize]];
	a.accessoryView = f;
	[a addButtonWithTitle:@"OK"];
	[NSApp activateIgnoringOtherApps:YES];
	[a runModal];
	[a release];
}

void vexward_show_private(const char *title, const char *text) {
	NSString *t = [NSString stringWithUTF8String:title], *x = [NSString stringWithUTF8String:text];
	if ([NSThread isMainThread]) { vexward_private(t, x); return; }
	dispatch_sync(dispatch_get_main_queue(), ^{ vexward_private(t, x); });
}
