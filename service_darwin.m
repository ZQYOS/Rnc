#import <Cocoa/Cocoa.h>

@interface RncService : NSObject
@end
@implementation RncService
- (void)sendToWindows:(NSPasteboard *)pb userData:(NSString *)data error:(NSString **)error {
    NSArray *urls = [pb readObjectsForClasses:@[[NSURL class]]
        options:@{NSPasteboardURLReadingFileURLsOnlyKey:@YES}];
    NSMutableArray *args = [NSMutableArray arrayWithObject:@"--send"];
    for (NSURL *url in urls) {
        if (url.fileURL && url.path) [args addObject:url.path];
    }
    if (args.count == 1) {
        for (NSString *path in [pb propertyListForType:@"NSFilenamesPboardType"]) {
            if (path.isAbsolutePath) [args addObject:path];
        }
    }
    if (args.count == 1) return;
    NSTask *task = [[NSTask alloc] init];
    task.executableURL = NSBundle.mainBundle.executableURL;
    task.arguments = args;
    NSError *err = nil;
    if (![task launchAndReturnError:&err] && error) *error = err.localizedDescription;
    [task release];
}
@end

void registerRnc(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        static RncService *provider;
        provider = [[RncService alloc] init];
        [NSApp setServicesProvider:provider];
        NSUpdateDynamicServices();
    });
}

#import <UserNotifications/UserNotifications.h>
@interface RncAlerts : NSObject <UNUserNotificationCenterDelegate>
@end
@implementation RncAlerts
- (void)userNotificationCenter:(UNUserNotificationCenter *)center
       willPresentNotification:(UNNotification *)notification
         withCompletionHandler:(void (^)(UNNotificationPresentationOptions))reply {
    reply(UNNotificationPresentationOptionBanner | UNNotificationPresentationOptionList);
}
@end

static UNUserNotificationCenter *rncCenter(void) {
    static RncAlerts *delegate;
    if (!delegate) delegate = [[RncAlerts alloc] init];
    UNUserNotificationCenter *center = UNUserNotificationCenter.currentNotificationCenter;
    center.delegate = delegate;
    return center;
}
int requestAlerts(void) {
    if (![NSBundle.mainBundle.bundleIdentifier isEqualToString:@"local.rnc.app"]) return 0;
    dispatch_semaphore_t gate = dispatch_semaphore_create(0);
    __block BOOL allowed = NO;
    dispatch_async(dispatch_get_main_queue(), ^{
        [rncCenter() requestAuthorizationWithOptions:UNAuthorizationOptionAlert
          completionHandler:^(BOOL granted, NSError *error) {
            allowed = granted;
            dispatch_semaphore_signal(gate);
        }];
    });
    long result = dispatch_semaphore_wait(gate,dispatch_time(DISPATCH_TIME_NOW,60*NSEC_PER_SEC));
    dispatch_release(gate);
    return result == 0 && allowed;
}
void rncAlert(const char *text, int sound, int notify,int english) {
    @autoreleasepool {
        NSString *body = [NSString stringWithUTF8String:text];
        dispatch_async(dispatch_get_main_queue(), ^{
            if (sound) [[NSSound soundNamed:@"Glass"] play];
            if (!notify) return;
            UNMutableNotificationContent *content = [[UNMutableNotificationContent alloc] init];
            content.title = english ? @"File received" : @"文件接收完成";
            content.body = body;
            content.sound = nil;
            UNNotificationRequest *request = [UNNotificationRequest requestWithIdentifier:NSUUID.UUID.UUIDString content:content trigger:nil];
            [rncCenter() addNotificationRequest:request withCompletionHandler:^(NSError *error) {
                if (error) NSLog(@"Rnc notification: %@",error);
            }];
            [content release];
        });
    }
}

#import <Carbon/Carbon.h>
static EventHotKeyRef shortcut;
static int activeKey=-1;
static int triggered;
static BOOL finderActive(void) {
    return [NSWorkspace.sharedWorkspace.frontmostApplication.bundleIdentifier isEqualToString:@"com.apple.finder"];
}
static OSStatus rncKey(EventHandlerCallRef next,EventRef event,void *unused){
    EventHotKeyID key;
    if(GetEventParameter(event,kEventParamDirectObject,typeEventHotKeyID,NULL,sizeof(key),NULL,&key)!=noErr || key.signature!='RNCK') return eventNotHandledErr;
    triggered=finderActive()?2:1;
    return noErr;
}
int rncPoll(int key,int flags){
    __block int result=0;
    dispatch_sync(dispatch_get_main_queue(),^{
        static EventHandlerRef handler;
        if (!handler) {
            EventTypeSpec type={kEventClassKeyboard,kEventHotKeyPressed};
            if(InstallApplicationEventHandler(rncKey,1,&type,NULL,&handler)!=noErr){result=-1;return;}
        }
        int want=key>=0 ? (key|(flags<<8)):-1;
        UInt32 modifiers=((flags&1)?optionKey:0)|((flags&2)?controlKey:0)|((flags&4)?shiftKey:0)|((flags&8)?cmdKey:0);
        if(want!=activeKey){
            triggered=NO;
            if(shortcut){UnregisterEventHotKey(shortcut);shortcut=NULL;}
            activeKey=-1;
            if(want>=0){
                EventHotKeyID id={'RNCK',1};
                if(RegisterEventHotKey(key,modifiers,id,GetApplicationEventTarget(),0,&shortcut)!=noErr){result=-1;return;}
                activeKey=want;
            }
        }
        result=triggered;triggered=NO;
    });
    return result;
}

void rncDock(void){
    dispatch_async(dispatch_get_main_queue(),^{
        NSString *path = [NSBundle.mainBundle pathForResource:@"Rnc" ofType:@"icns"];
        if (path) {
            NSImage *icon=[[NSImage alloc] initWithContentsOfFile:path];
            NSApp.applicationIconImage=icon;
            [icon release];
        }
        [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
        [NSApp activateIgnoringOtherApps:YES];
    });
}

int englishUI(void){
    @autoreleasepool { return ![NSLocale.preferredLanguages.firstObject hasPrefix:@"zh"]; }
}

char *rncChoose(const char *title) {
    __block char *result = NULL;
    dispatch_sync(dispatch_get_main_queue(), ^{
        @autoreleasepool {
            NSOpenPanel *panel = [NSOpenPanel openPanel];
            panel.message = [NSString stringWithUTF8String:title];
            panel.allowsMultipleSelection = YES;
            panel.canChooseFiles = YES;
            panel.canChooseDirectories = YES;
            [NSApp activateIgnoringOtherApps:YES];
            if ([panel runModal] != NSModalResponseOK) return;
            NSMutableArray *paths = [NSMutableArray array];
            for (NSURL *url in panel.URLs)
                if (url.fileURL && url.path) [paths addObject:url.path];
            NSData *json = [NSJSONSerialization dataWithJSONObject:paths options:0 error:nil];
            if (json) result = strdup([[[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding] autorelease].UTF8String);
        }
    });
    return result;
}
