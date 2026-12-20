#import <Cocoa/Cocoa.h>
int main(int argc,char** argv){@autoreleasepool{
[NSApplication sharedApplication];
NSURL*url=[NSURL fileURLWithPath:[NSString stringWithUTF8String:argv[1]]];
NSPasteboard*p=[NSPasteboard pasteboardWithUniqueName];
[p writeObjects:@[url]];
BOOL ok=NSPerformService(@"发送到 Windows（Rnc）",p);
NSLog(@"service result %d",ok);return !ok;
}}
