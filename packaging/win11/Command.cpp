// Build with MSVC x64. Windows hosts this STA extension in a COM surrogate.
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <shobjidl.h>
#include <shlwapi.h>
#include <wrl.h>
#include <string>
#include <vector>
using namespace Microsoft::WRL;
static HMODULE module;
BOOL WINAPI DllMain(HMODULE h,DWORD reason,LPVOID){
    if(reason==DLL_PROCESS_ATTACH) module=h;
    return TRUE;
}
static std::wstring executable(){
    std::vector<wchar_t> buf(32768);
    DWORD n=GetModuleFileNameW(module,buf.data(),(DWORD)buf.size());
    if(!n || n>=buf.size())return {};
    std::wstring path(buf.data(),n);
    return path.substr(0,path.find_last_of(L'\\')+1)+L"Rnc.exe";
}

class __declspec(uuid("F4E1CA61-EB90-441A-BFA7-2CE09DE63242")) Command final :
    public RuntimeClass<RuntimeClassFlags<ClassicCom>, IExplorerCommand> {
public:
    HRESULT STDMETHODCALLTYPE GetTitle(IShellItemArray*,LPWSTR* out) override {
        return SHStrDupW(PRIMARYLANGID(GetUserDefaultUILanguage())==LANG_CHINESE ? L"发送到 Mac（Rnc）" : L"Send to Mac (Rnc)",out);
    }
    HRESULT STDMETHODCALLTYPE GetIcon(IShellItemArray*,LPWSTR* out) override {
        return SHStrDupW((executable()+L",0").c_str(),out);
    }
    HRESULT STDMETHODCALLTYPE GetToolTip(IShellItemArray*,LPWSTR* out) override {
        *out=nullptr; return E_NOTIMPL;
    }
    HRESULT STDMETHODCALLTYPE GetCanonicalName(GUID* id) override {
        *id=__uuidof(Command);return S_OK;
    }
    HRESULT STDMETHODCALLTYPE GetState(IShellItemArray* items,BOOL,EXPCMDSTATE* state) override {
        DWORD count=0,hide=0,size=sizeof(hide);
        RegGetValueW(HKEY_CURRENT_USER,L"Software\\Rnc",L"HideCommand",RRF_RT_REG_DWORD,nullptr,&hide,&size);
        *state=(!hide && items && SUCCEEDED(items->GetCount(&count)) && count)?ECS_ENABLED:ECS_HIDDEN;
        return S_OK;
    }
    HRESULT STDMETHODCALLTYPE Invoke(IShellItemArray* items,IBindCtx*) override {
        if(!items)return E_INVALIDARG;
        auto exe=executable();
        if(exe.empty())return E_FAIL;
        std::wstring cmd=L"\""+exe+L"\" --send";
        DWORD count=0;
        if(FAILED(items->GetCount(&count)) || !count)return E_INVALIDARG;
        for(DWORD i=0;i<count;i++){
            ComPtr<IShellItem> item;
            auto hr=items->GetItemAt(i,&item);
            if(FAILED(hr))return hr;
            PWSTR path=nullptr;
            hr=item->GetDisplayName(SIGDN_FILESYSPATH,&path);
            if(FAILED(hr))return hr;
            std::wstring file(path);
            CoTaskMemFree(path);
            if(file.empty() || file.find(L'"')!=std::wstring::npos || file.back()==L'\\')return E_INVALIDARG;
            cmd+=L" \""+file+L"\"";
            if(cmd.size()>=32767)return HRESULT_FROM_WIN32(ERROR_FILENAME_EXCED_RANGE);
        }
        STARTUPINFOW si={sizeof(si)};
        PROCESS_INFORMATION pi={};
        if(!CreateProcessW(exe.c_str(),cmd.data(),nullptr,nullptr,FALSE,0,nullptr,nullptr,&si,&pi))
            return HRESULT_FROM_WIN32(GetLastError());
        CloseHandle(pi.hThread);CloseHandle(pi.hProcess);
        return S_OK;
    }
    HRESULT STDMETHODCALLTYPE GetFlags(EXPCMDFLAGS* flags) override {*flags=ECF_DEFAULT;return S_OK;}
    HRESULT STDMETHODCALLTYPE EnumSubCommands(IEnumExplorerCommand** out) override {*out=nullptr;return E_NOTIMPL;}
};
CoCreatableClass(Command);
extern "C" __declspec(dllexport) HRESULT __stdcall DllGetClassObject(REFCLSID cls,REFIID iid,LPVOID *p){
    return Module<InProc>::GetModule().GetClassObject(cls,iid,p);
}
extern "C" __declspec(dllexport) HRESULT __stdcall DllCanUnloadNow(){
    return Module<InProc>::GetModule().Terminate()?S_OK:S_FALSE;
}
