#ifndef APPLICATION_C_BRIDGE_H
#define APPLICATION_C_BRIDGE_H

#ifdef __cplusplus
#include <stdbool.h>
extern "C" {
#else
#include <stdbool.h>
#endif

// Opaque handle for the C code to hold the C++ Application pointer
typedef void* GeanyApplicationHandle;

// C API to interact with the C++ Application object
GeanyApplicationHandle geany_application_new(void);
void geany_application_free(GeanyApplicationHandle handle);

int geany_application_initialize(GeanyApplicationHandle handle, int argc, char** argv);
int geany_application_run(GeanyApplicationHandle handle);
void geany_application_quit(GeanyApplicationHandle handle);

// Go Backend FFI Declarations
void GeanyGo_Initialize(void);
void GeanyGo_Shutdown(void);
void GeanyGo_Scintilla_Bind(long long fnPtr, long long objPtr);
void GeanyGo_FreeString(char* s);
int GeanyGo_Editor_OpenDocument(const char* path);
void GeanyGo_Config_SetString(const char* section, const char* key, const char* value);
char* GeanyGo_Config_GetString(const char* section, const char* key, const char* fallback);
int GeanyGo_Project_Create(const char* name, const char* filename, const char* basePath);
int GeanyGo_Project_Open(const char* filename);
void GeanyGo_Project_Close(void);
char* GeanyGo_TextFX_SortLines(const char* text, bool ascending, bool caseSensitive);
char* GeanyGo_TextFX_ToProperCase(const char* text);
char* GeanyGo_TextFX_ToSentenceCase(const char* text);
char* GeanyGo_TextFX_TrimTrailingWhitespace(const char* text);
char* GeanyGo_TextFX_RemoveBlankLines(const char* text);
char* GeanyGo_TextFX_RemoveDuplicateLines(const char* text);
char* GeanyGo_TextFX_EncodeBase64(const char* text);
char* GeanyGo_TextFX_DecodeBase64(const char* text);
void GeanyGo_UI_SetTabOrientation(bool vertical);
void GeanyGo_UI_SetMultiLineTabs(bool enable);
bool GeanyGo_UI_IsMultiLineTabs(void);
void GeanyGo_UI_SetDocumentMapVisible(bool visible);
bool GeanyGo_UI_IsDocumentMapVisible(void);
void GeanyGo_UI_SetSyncScroll(bool enable);
bool GeanyGo_UI_IsSyncScroll(void);
void GeanyGo_UI_SetThemeName(const char* name);
char* GeanyGo_UI_GetThemeName(void);
void GeanyGo_UI_SetThemeStyle(const char* key, const char* fore, const char* back, bool bold, bool italic, int fontSize);
void GeanyGo_UI_ResetTheme(void);
void GeanyGo_UI_SetThemeFiletypeStyle(const char* filetype, const char* key, const char* fore, const char* back, bool bold, bool italic, int fontSize);
void GeanyGo_UI_ResetThemeFiletype(const char* filetype);
char* GeanyGo_UI_GetThemeStyleFore(const char* filetype, const char* key);
int GeanyGo_Session_Capture(const char* theme, const char* frontend);
int GeanyGo_Session_DocCount(void);
char* GeanyGo_Session_DocPath(int index);
int GeanyGo_Session_ApplyTheme(void);
int GeanyGo_Session_Save(const char* path);
int GeanyGo_Session_Load(const char* path);
int GeanyGo_Session_ReopenAll(void);
int GeanyGo_Configurator_RowCount(const char* filetype);
char* GeanyGo_Configurator_RowKey(const char* filetype, int index);
char* GeanyGo_Configurator_RowFore(const char* filetype, int index);
char* GeanyGo_Configurator_RowBack(const char* filetype, int index);
char* GeanyGo_Configurator_RowBadge(const char* filetype, int index);
void GeanyGo_UI_DispatchEvent(int eventType, const char* payload);
int GeanyGo_UI_SetActiveFrontend(const char* name);
char* GeanyGo_UI_GetActiveFrontend(void);
int GeanyGo_Parser_ParseAndIndex(const char* filename, const char* content, const char* lang);

// Rust Backend FFI Declarations
void GeanyRust_Initialize(void);
void GeanyRust_Shutdown(void);
void GeanyRust_FreeString(char* s);
void GeanyRust_UI_SetTabOrientation(bool vertical);
char* GeanyRust_TextFX_SortLines(const char* text, bool ascending, bool case_sensitive);
char* GeanyRust_TextFX_ToProperCase(const char* text);
char* GeanyRust_TextFX_ToSentenceCase(const char* text);
char* GeanyRust_TextFX_TrimTrailingWhitespace(const char* text);
char* GeanyRust_TextFX_RemoveBlankLines(const char* text);
char* GeanyRust_TextFX_RemoveDuplicateLines(const char* text);
char* GeanyRust_TextFX_EncodeBase64(const char* text);
char* GeanyRust_TextFX_DecodeBase64(const char* text);

#ifdef __cplusplus
}
#endif

#endif // APPLICATION_C_BRIDGE_H
