#import <Cocoa/Cocoa.h>
#include "tray_native_darwin.h"

extern void fteTrayAction(int action);
extern void fteTrayRespond(char *requestID, int accept);
extern void fteTrayDrop(char *payload);

static NSStatusItem *item;
static NSMenuItem *contentItem, *activityItem, *copyItem, *localItem, *openItem, *startItem, *stopItem;
static NSImage *idleIcon, *preparingIcon, *liveIcon, *requestIcon, *dropIcon, *copiedIcon, *errorIcon;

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

static NSDictionary *labels, *approval;
static NSMenuItem *approvalItem;
static NSPopover *popover;
static NSTextField *requestTitle, *requestName, *requestIP;
static NSButton *acceptButton, *rejectButton;
static NSTimeInterval lastDecision;

static NSString *localized(NSString *key) { return labels[key] ?: key; }

static NSDictionary *readPayload(const char *json) {
    NSData *data = [NSData dataWithBytes:json length:strlen(json)];
    return [NSJSONSerialization JSONObjectWithData:data options:0 error:NULL];
}

@interface FTETrayController : NSObject
- (void)showApproval:(id)sender;
- (void)respond:(NSButton *)sender;
- (void)activate:(NSMenuItem *)sender;
@end
@implementation FTETrayController
- (void)showApproval:(id)sender {
    if (!approvalItem.hidden && !popover.shown) {
        [popover showRelativeToRect:item.button.bounds ofView:item.button preferredEdge:NSRectEdgeMinY];
    }
}
- (void)respond:(NSButton *)sender {
    // A queued click must never be reassigned to the next visitor.
    if (!sender.enabled || ![sender.identifier isEqualToString:approval[@"ID"]] ||
        (sender != acceptButton && sender != rejectButton)) return;
    if (NSProcessInfo.processInfo.systemUptime - lastDecision < NSEvent.doubleClickInterval) return;
    lastDecision = NSProcessInfo.processInfo.systemUptime;
    acceptButton.enabled = rejectButton.enabled = NO;
    [popover close];
    fteTrayRespond((char *)sender.identifier.UTF8String, sender == acceptButton);
}
- (void)activate:(NSMenuItem *)sender { fteTrayAction((int)sender.tag); }
@end

static FTETrayController *controller;
static FTETrayDropView *drop;

static NSMenuItem *addAction(NSMenu *menu, NSString *title, NSString *icon, NSInteger action) {
    NSMenuItem *entry = [menu addItemWithTitle:title action:@selector(activate:) keyEquivalent:@""];
    entry.image = symbol(icon);
    entry.target = controller;
    entry.tag = action;
    entry.representedObject = title;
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
    requestIcon = trayImage(symbol(@"person.crop.circle.badge.questionmark") ?: symbol(@"person.crop.circle"), 20, FTEIndicatorNone);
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
    approvalItem = [menu addItemWithTitle:@"" action:@selector(showApproval:) keyEquivalent:@""];
    approvalItem.target = controller;
    approvalItem.image = symbol(@"person.crop.circle.badge.questionmark");
    approvalItem.hidden = YES;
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

void fteTrayLabels(const char *json) {
    [labels release];
    labels = [readPayload(json) copy];
    for (NSMenuItem *entry in item.menu.itemArray) {
        if (entry.representedObject) entry.title = localized(entry.representedObject);
    }
    item.button.accessibilityHelp = localized(@"Arrastra archivos o carpetas aquí para compartirlos.");
}

static NSTextField *approvalLabel(NSView *view, CGFloat y, CGFloat size, CGFloat weight) {
    NSTextField *label = [NSTextField labelWithString:@""];
    label.frame = NSMakeRect(14, y, 332, 24);
    label.font = [NSFont systemFontOfSize:size weight:weight];
    label.alignment = NSTextAlignmentCenter;
    label.lineBreakMode = NSLineBreakByTruncatingTail;
    [view addSubview:label];
    return label;
}

static NSButton *approvalButton(NSView *view, NSString *requestID) {
    NSButton *button = [NSButton buttonWithTitle:@"" target:controller action:@selector(respond:)];
    button.identifier = requestID;
    button.bezelStyle = NSBezelStyleRounded;
    button.controlSize = NSControlSizeLarge;
    [view addSubview:button];
    return button;
}

void fteTrayApproval(const char *json) {
    NSDictionary *next = readPayload(json);
    BOOL fresh = ![next[@"ID"] isEqualToString:approval[@"ID"]];
    [approval release];
    approval = [next copy];
    if (fresh) {
        [popover close];
        [popover release];
        popover = nil;
    }
    approvalItem.hidden = [approval[@"ID"] length] == 0;
    if (approvalItem.hidden) return;
    if (!popover) {
        popover = [[NSPopover alloc] init];
        popover.animates = NO;
        popover.behavior = NSPopoverBehaviorTransient;
        NSViewController *vc = [[[NSViewController alloc] init] autorelease];
        NSView *view = [[[NSView alloc] initWithFrame:NSMakeRect(0, 0, 360, 152)] autorelease];
        vc.view = view;
        popover.contentViewController = vc;
        requestTitle = approvalLabel(view, 112, 14, NSFontWeightSemibold);
        requestName = approvalLabel(view, 86, 16, NSFontWeightMedium);
        requestIP = approvalLabel(view, 63, 13, NSFontWeightRegular);
        requestIP.baseWritingDirection = NSWritingDirectionLeftToRight;
        acceptButton = approvalButton(view, approval[@"ID"]);
        rejectButton = approvalButton(view, approval[@"ID"]);
        acceptButton.bezelColor = NSColor.controlAccentColor;
    }
    BOOL rtl = [approval[@"Direction"] isEqualToString:@"rtl"];
    requestTitle.stringValue = approval[@"Title"];
    requestName.stringValue = approval[@"Name"];
    requestName.toolTip = approval[@"Name"];
    requestIP.stringValue = approval[@"IP"];
    BOOL named = requestName.stringValue.length > 0;
    requestIP.font = [NSFont monospacedSystemFontOfSize:named ? 12 : 14 weight:NSFontWeightRegular];
    requestIP.textColor = named ? NSColor.secondaryLabelColor : NSColor.labelColor;
    [requestIP setFrameOrigin:NSMakePoint(14, named ? 63 : 76)];
    acceptButton.title = approval[@"Accept"];
    rejectButton.title = approval[@"Reject"];
    acceptButton.frame = NSMakeRect(rtl ? 14 : 182, 12, 164, 40);
    rejectButton.frame = NSMakeRect(rtl ? 182 : 14, 12, 164, 40);
    approvalItem.title = [NSString stringWithFormat:@"%@ · %@", approval[@"Title"], approval[@"IP"]];
    if (fresh) [controller showApproval:nil];
}

void fteTrayUpdate(const char *content, const char *activity, int state) {
    contentItem.title = [NSString stringWithUTF8String:content];
    activityItem.title = [NSString stringWithUTF8String:activity];
    copyItem.enabled = (state & FTETrayLive) != 0;
    openItem.enabled = (state & (FTETrayLive | FTETrayCopyLocal)) != 0;
    localItem.hidden = !(state & FTETrayCopyLocal);
    startItem.hidden = !(state & FTETrayStart);
    startItem.title = localized(state & FTETrayError ? @"Reintentar" : @"Compartir");
    stopItem.hidden = !(state & FTETrayStop);
    stopItem.title = localized(state & FTETrayPreparing ? @"Cancelar preparación" : @"Dejar de compartir");

    NSString *description = [NSString stringWithFormat:@"%@ · %@", contentItem.title, activityItem.title];
    item.button.accessibilityValue = description;
    drop.toolTip = approvalItem.hidden
        ? [NSString stringWithFormat:@"File Transfer Easy\n%@\n%@", description, item.button.accessibilityHelp]
        : approvalItem.title;
    // A LAN fallback can be ready while the public URL is still being verified.
    drop.statusIcon = approvalItem.hidden
        ? (state & FTETrayPreparing ? preparingIcon : (openItem.enabled ? liveIcon : idleIcon))
        : requestIcon;
    [drop refreshIcon];
}

void fteTrayCopyFeedback(bool success) {
    [drop flash:success ? copiedIcon : errorIcon];
}
