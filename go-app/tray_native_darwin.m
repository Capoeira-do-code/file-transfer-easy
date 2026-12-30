#import <Cocoa/Cocoa.h>
#include "tray_native_darwin.h"

extern void fteTrayAction(int action);
extern void fteTrayDrop(char *payload);

static NSStatusItem *item;
static NSMenuItem *contentItem, *activityItem, *copyItem, *localItem, *openItem, *startItem, *stopItem;
static NSImage *idleIcon, *preparingIcon, *liveIcon, *dropIcon, *copiedIcon, *errorIcon;

typedef NS_ENUM(NSInteger, FTEIndicator) {
    FTEIndicatorNone, FTEIndicatorPreparing, FTEIndicatorLive
};

// Keep every state the same size, so the drop target and its neighbours
// never move during a drag. AppKit supplies the menu bar colour and contrast.
static NSImage *trayImage(NSImage *source, CGFloat size, FTEIndicator indicator) {
    NSImage *image = [NSImage imageWithSize:NSMakeSize(22, 22) flipped:NO drawingHandler:^BOOL(NSRect rect) {
        CGFloat scale = size / MAX(source.size.width, source.size.height);
        CGFloat width = scale * source.size.width, height = scale * source.size.height;
        [source drawInRect:NSMakeRect((22-width)/2, (22-height)/2, width, height)];
        NSRect dot = NSMakeRect(17, 1, 4, 4);
        if (indicator == FTEIndicatorPreparing) {
            [NSColor.blackColor setStroke];
            NSBezierPath *ring = [NSBezierPath bezierPathWithOvalInRect:NSInsetRect(dot, .5, .5)];
            ring.lineWidth = 1;
            [ring stroke];
        } else if (indicator == FTEIndicatorLive) {
            [NSColor.blackColor setFill];
            [[NSBezierPath bezierPathWithOvalInRect:dot] fill];
        }
        return YES;
    }];
    image.template = YES;
    return [image retain];
}

static NSImage *symbol(NSString *name) {
    return [NSImage imageWithSystemSymbolName:name accessibilityDescription:nil];
}

// A status item can have a taller hit area than its button on displays with
// a camera housing. Cover the full height, including the top screen edge.
@interface FTETrayDropView : NSView
@property(assign) NSStatusBarButton *button;
@property(assign) NSImage *statusIcon;
@property(assign) BOOL accepting;
@property(assign) NSImage *feedback;
- (void)refreshIcon;
- (void)flash:(NSImage *)image;
@end

@implementation FTETrayDropView
- (instancetype)initWithFrame:(NSRect)frame {
    if ((self = [super initWithFrame:frame])) {
        [self registerForDraggedTypes:@[NSPasteboardTypeFileURL, NSPasteboardTypeURL]];
        self.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
    }
    return self;
}

// Delegate the menu itself to the original status button, including VoiceOver.
- (BOOL)isAccessibilityElement { return NO; }
- (BOOL)acceptsFirstMouse:(NSEvent *)event { return YES; }
- (void)mouseDown:(NSEvent *)event { [self.button mouseDown:event]; }
- (void)rightMouseDown:(NSEvent *)event { [self.button rightMouseDown:event]; }

- (void)refreshIcon {
    NSImage *image = self.accepting ? dropIcon : self.feedback ?: self.statusIcon;
    if (self.button.image != image) self.button.image = image;
}
- (void)clearFeedback {
    self.feedback = nil;
    [self refreshIcon];
}
- (void)flash:(NSImage *)image {
    [NSObject cancelPreviousPerformRequestsWithTarget:self selector:@selector(clearFeedback) object:nil];
    self.feedback = image;
    [self refreshIcon];
    [self performSelector:@selector(clearFeedback) withObject:nil afterDelay:1.25 inModes:@[NSRunLoopCommonModes]];
}
- (void)highlightDrop:(BOOL)accepting {
    if (self.accepting == accepting) return;
    self.accepting = accepting;
    [self.button highlight:accepting];
    [self refreshIcon];
}

// Finder normally offers copy. A source may only offer references (link or
// generic). Never acknowledge move or delete: the originals stay in place.
- (NSDragOperation)operationForDrag:(id<NSDraggingInfo>)sender {
    NSDragOperation mask = sender.draggingSourceOperationMask;
    if (!(mask & (NSDragOperationCopy | NSDragOperationLink | NSDragOperationGeneric))) return NSDragOperationNone;
    if (![sender.draggingPasteboard canReadObjectForClasses:@[NSURL.class]
        options:@{NSPasteboardURLReadingFileURLsOnlyKey: @YES}]) return NSDragOperationNone;
    if (mask & NSDragOperationCopy) return NSDragOperationCopy;
    return mask & NSDragOperationLink ? NSDragOperationLink : NSDragOperationGeneric;
}
- (NSDragOperation)draggingEntered:(id<NSDraggingInfo>)sender {
    NSDragOperation operation = [self operationForDrag:sender];
    [self highlightDrop:operation != NSDragOperationNone];
    return operation;
}
- (NSDragOperation)draggingUpdated:(id<NSDraggingInfo>)sender { return [self draggingEntered:sender]; }
- (void)draggingExited:(id<NSDraggingInfo>)sender { [self highlightDrop:NO]; }
- (void)draggingEnded:(id<NSDraggingInfo>)sender { [self highlightDrop:NO]; }
- (void)concludeDragOperation:(id<NSDraggingInfo>)sender { [self highlightDrop:NO]; }
- (BOOL)prepareForDragOperation:(id<NSDraggingInfo>)sender {
    return [self draggingEntered:sender] != NSDragOperationNone;
}
- (BOOL)performDragOperation:(id<NSDraggingInfo>)sender {
    [self highlightDrop:NO];
    if ([self operationForDrag:sender] == NSDragOperationNone) return NO;

    // Materialise URLs only at drop time, never on every mouse movement.
    NSArray<NSURL *> *urls = [sender.draggingPasteboard readObjectsForClasses:@[NSURL.class]
        options:@{NSPasteboardURLReadingFileURLsOnlyKey: @YES}];
    NSMutableOrderedSet<NSString *> *paths = [NSMutableOrderedSet orderedSet];
    for (NSURL *url in urls) {
        if (url.isFileURL && url.path.isAbsolutePath) [paths addObject:url.path];
    }
    if (paths.count == 0) return NO;
    NSData *data = [NSJSONSerialization dataWithJSONObject:paths.array options:0 error:NULL];
    if (!data) return NO;
    NSString *payload = [[[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding] autorelease];
    fteTrayDrop((char *)payload.UTF8String);
    return YES;
}
@end

@interface FTETrayController : NSObject
- (void)activate:(NSMenuItem *)sender;
@end
@implementation FTETrayController
- (void)activate:(NSMenuItem *)sender { fteTrayAction((int)sender.tag); }
@end

static FTETrayController *controller;
static FTETrayDropView *drop;

static NSMenuItem *addAction(NSMenu *menu, NSString *title, NSString *icon, NSInteger action) {
    NSMenuItem *entry = [menu addItemWithTitle:title action:@selector(activate:) keyEquivalent:@""];
    entry.image = symbol(icon);
    entry.target = controller;
    entry.tag = action;
    return entry;
}

void fteTrayCreate(const void *bytes, size_t length) {
    if (item) return;
    controller = [[FTETrayController alloc] init];
    item = [[[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength] retain];
    NSData *data = [NSData dataWithBytes:bytes length:length];
    NSImage *image = [[[NSImage alloc] initWithData:data] autorelease];
    idleIcon = trayImage(image, 22, FTEIndicatorNone);
    preparingIcon = trayImage(image, 22, FTEIndicatorPreparing);
    liveIcon = trayImage(image, 22, FTEIndicatorLive);
    dropIcon = trayImage(symbol(@"plus.circle.fill"), 19, FTEIndicatorNone);
    copiedIcon = trayImage(symbol(@"checkmark.circle.fill"), 19, FTEIndicatorNone);
    errorIcon = trayImage(symbol(@"exclamationmark.triangle.fill"), 18, FTEIndicatorNone);
    item.button.image = idleIcon;
    item.button.accessibilityLabel = @"File Transfer Easy";
    item.button.accessibilityHelp = @"Arrastra archivos o carpetas aquí para compartirlos.";
    NSView *target = item.button.window.contentView ?: item.button;
    drop = [[FTETrayDropView alloc] initWithFrame:target.bounds];
    drop.button = item.button;
    [target addSubview:drop];

    NSMenu *menu = [[[NSMenu alloc] initWithTitle:@"File Transfer Easy"] autorelease];
    menu.autoenablesItems = NO;
    contentItem = [menu addItemWithTitle:@"Sin archivos" action:nil keyEquivalent:@""];
    activityItem = [menu addItemWithTitle:@"Listo" action:nil keyEquivalent:@""];
    contentItem.enabled = activityItem.enabled = NO;
    [menu addItem:NSMenuItem.separatorItem];
    addAction(menu, @"Abrir la ventana", @"macwindow", FTEOpenWindow);
    openItem = addAction(menu, @"Abrir el enlace", @"arrow.up.forward.app", FTEOpenLink);
    copyItem = addAction(menu, @"Copiar enlace", @"doc.on.doc", FTECopyLink);
    localItem = addAction(menu, @"Copiar enlace local", @"wifi", FTECopyLocal);
    [menu addItem:NSMenuItem.separatorItem];
    addAction(menu, @"Añadir archivos…", @"doc.badge.plus", FTEAddFiles);
    addAction(menu, @"Añadir carpeta…", @"folder.badge.plus", FTEAddFolder);
    startItem = addAction(menu, @"Compartir", @"link", FTEStart);
    stopItem = addAction(menu, @"Dejar de compartir", @"stop.circle", FTEStop);
    [menu addItem:NSMenuItem.separatorItem];
    addAction(menu, @"Salir", @"power", FTEQuit);
    item.menu = menu;
    fteTrayUpdate("Sin archivos", "Listo", 0);
}

void fteTrayUpdate(const char *content, const char *activity, int state) {
    contentItem.title = [NSString stringWithUTF8String:content];
    activityItem.title = [NSString stringWithUTF8String:activity];
    copyItem.enabled = (state & FTETrayLive) != 0;
    openItem.enabled = (state & (FTETrayLive | FTETrayCopyLocal)) != 0;
    localItem.hidden = !(state & FTETrayCopyLocal);
    startItem.hidden = !(state & FTETrayStart);
    startItem.title = state & FTETrayError ? @"Reintentar" : @"Compartir";
    stopItem.hidden = !(state & FTETrayStop);
    stopItem.title = state & FTETrayPreparing ? @"Cancelar preparación" : @"Dejar de compartir";

    NSString *description = [NSString stringWithFormat:@"%@ · %@", contentItem.title, activityItem.title];
    item.button.accessibilityValue = description;
    drop.toolTip = [NSString stringWithFormat:@"File Transfer Easy\n%@\n%@", description, item.button.accessibilityHelp];
    // A LAN fallback can be ready while the public URL is still being verified.
    drop.statusIcon = state & FTETrayPreparing ? preparingIcon : (openItem.enabled ? liveIcon : idleIcon);
    [drop refreshIcon];
}

void fteTrayCopyFeedback(bool success) {
    [drop flash:success ? copiedIcon : errorIcon];
}
