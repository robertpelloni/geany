/**
 * Application.cpp
 *
 * Implementation of the C++ Application root class.
 */

#include "Application.h"
#include "DocumentManager.h"
#include "ProjectManager.h"
#include "PluginManager.h"
#include "KeybindingManager.h"
#include "FileTypeManager.h"
#include "ToolsManager.h"
#include "ConfigManager.h"
#include "Application_C_Bridge.h"
#include <iostream>

namespace geany {

Application::Application() : m_initialized(false) {
    // Instantiate all core managers.
    // The order here defines the fundamental dependency graph of the IDE.

    m_docManager = std::make_unique<DocumentManager>();
    m_projManager = std::make_unique<ProjectManager>();
    m_pluginManager = std::make_unique<PluginManager>();
    m_keyManager = std::make_unique<KeybindingManager>();
    m_fileTypeManager = std::make_unique<FileTypeManager>();

    // ToolsManager requires a pointer to the DocumentManager
    m_toolsManager = std::make_unique<ToolsManager>(m_docManager.get());
    m_configManager = std::make_unique<ConfigManager>();
}

Application::~Application() {
    if (m_initialized) {
        Quit();
    }
}

void Application::ParseArgs(int argc, char** argv) {
    for (int i = 0; i < argc; ++i) {
        if (argv[i]) {
            m_args.push_back(std::string(argv[i]));
        }
    }
}

bool Application::Initialize(int argc, char** argv) {
    if (m_initialized) {
        std::cerr << "[Application] Error: Already initialized." << std::endl;
        return false;
    }

    std::cout << "[Application] Initializing Geany Ultra-Project..." << std::endl;
    ParseArgs(argc, argv);

    // Simulate standard initialization sequences:
    // 1. Load settings (using Go config engine eventually)
    // 2. Load Filetypes
    // 3. Register Keybindings
    // 4. Scan for Plugins

    m_pluginManager->ScanDirectory("/usr/lib/geany");

    // If files were passed on CLI, open them
    for (size_t i = 1; i < m_args.size(); ++i) {
        // Skip basic flags
        if (!m_args[i].empty() && m_args[i][0] != '-') {
            m_docManager->OpenDocument(m_args[i]);
        }
    }

    m_initialized = true;
    return true;
}

int Application::Run() {
    if (!m_initialized) {
        std::cerr << "[Application] Cannot Run before Initialization." << std::endl;
        return 1;
    }

    std::cout << "[Application] Entering main event loop..." << std::endl;
    // Stub: This is where we hand off control to the UI framework (GTK, Qt, etc.)
    // For this C++ refactor phase, we return immediately.

    return 0;
}

void Application::Quit() {
    if (!m_initialized) return;

    std::cout << "[Application] Shutting down..." << std::endl;

    // Shutdown sequence:
    // 1. Save preferences
    // 2. Unload plugins gracefully
    m_pluginManager->UnloadAll();

    // 3. Prompt user for unsaved documents, then close
    // m_docManager->CloseAll();

    m_initialized = false;
}

void Application::BindGoScintilla(intptr_t fnPtr, intptr_t objPtr) {
    // Send raw Scintilla message function and object pointers across FFI to Go backend
    GeanyGo_Scintilla_Bind(static_cast<long long>(fnPtr), static_cast<long long>(objPtr));
}

void Application::SetThemeName(const std::string& name) {
    GeanyGo_UI_SetThemeName(name.c_str());
}

std::string Application::GetThemeName() {
    char* raw = GeanyGo_UI_GetThemeName();
    std::string out = raw ? raw : "";
    GeanyGo_FreeString(raw);
    return out;
}

void Application::SetThemeStyle(const std::string& key, const std::string& fore, const std::string& back, bool bold, bool italic, int fontSize) {
    GeanyGo_UI_SetThemeStyle(key.c_str(), fore.c_str(), back.c_str(), bold, italic, fontSize);
}

void Application::SetThemeFiletypeStyle(const std::string& filetype, const std::string& key, const std::string& fore, const std::string& back, bool bold, bool italic, int fontSize) {
    GeanyGo_UI_SetThemeFiletypeStyle(filetype.c_str(), key.c_str(), fore.c_str(), back.c_str(), bold, italic, fontSize);
}

void Application::ResetThemeFiletype(const std::string& filetype) {
    GeanyGo_UI_ResetThemeFiletype(filetype.c_str());
}

std::string Application::GetThemeStyleFore(const std::string& filetype, const std::string& key) {
    char* raw = GeanyGo_UI_GetThemeStyleFore(filetype.c_str(), key.c_str());
    std::string out = raw ? raw : "";
    GeanyGo_FreeString(raw);
    return out;
}

void Application::ResetTheme() {
    GeanyGo_UI_ResetTheme();
}

int Application::CaptureSession(const std::string& theme, const std::string& frontend) {
    return GeanyGo_Session_Capture(theme.c_str(), frontend.c_str());
}

int Application::SessionDocCount() {
    return GeanyGo_Session_DocCount();
}

std::string Application::SessionDocPath(int index) {
    char* raw = GeanyGo_Session_DocPath(index);
    std::string out = raw ? raw : "";
    GeanyGo_FreeString(raw);
    return out;
}

int Application::ApplySessionTheme() {
    return GeanyGo_Session_ApplyTheme();
}

int Application::SaveSession(const std::string& path) {
    return GeanyGo_Session_Save(path.c_str());
}

int Application::LoadSession(const std::string& path) {
    return GeanyGo_Session_Load(path.c_str());
}

int Application::ReopenSession() {
    return GeanyGo_Session_ReopenAll();
}

int Application::ConfiguratorRowCount(const std::string& filetype) {
    return GeanyGo_Configurator_RowCount(filetype.c_str());
}

std::string Application::ConfiguratorRowKey(const std::string& filetype, int index) {
    char* raw = GeanyGo_Configurator_RowKey(filetype.c_str(), index);
    std::string out = raw ? raw : "";
    GeanyGo_FreeString(raw);
    return out;
}

std::string Application::ConfiguratorRowFore(const std::string& filetype, int index) {
    char* raw = GeanyGo_Configurator_RowFore(filetype.c_str(), index);
    std::string out = raw ? raw : "";
    GeanyGo_FreeString(raw);
    return out;
}

std::string Application::ConfiguratorRowBack(const std::string& filetype, int index) {
    char* raw = GeanyGo_Configurator_RowBack(filetype.c_str(), index);
    std::string out = raw ? raw : "";
    GeanyGo_FreeString(raw);
    return out;
}

std::string Application::ConfiguratorRowBadge(const std::string& filetype, int index) {
    char* raw = GeanyGo_Configurator_RowBadge(filetype.c_str(), index);
    std::string out = raw ? raw : "";
    GeanyGo_FreeString(raw);
    return out;
}

bool Application::CreateProject(const std::string& name, const std::string& filename, const std::string& basePath) {
    return GeanyGo_Project_Create(name.c_str(), filename.c_str(), basePath.c_str()) != 0;
}

bool Application::OpenProject(const std::string& filename) {
    return GeanyGo_Project_Open(filename.c_str()) != 0;
}

void Application::CloseProject() {
    GeanyGo_Project_Close();
}

} // namespace geany

// C API Export mappings
extern "C" {
    GeanyApplicationHandle geany_application_new(void) {
        return new geany::Application();
    }

    void geany_application_free(GeanyApplicationHandle handle) {
        if (handle) {
            delete static_cast<geany::Application*>(handle);
        }
    }

    int geany_application_initialize(GeanyApplicationHandle handle, int argc, char** argv) {
        if (!handle) return 0;
        return static_cast<geany::Application*>(handle)->Initialize(argc, argv) ? 1 : 0;
    }

    int geany_application_run(GeanyApplicationHandle handle) {
        if (!handle) return 1;
        return static_cast<geany::Application*>(handle)->Run();
    }

    void geany_application_quit(GeanyApplicationHandle handle) {
        if (!handle) return;
        static_cast<geany::Application*>(handle)->Quit();
    }
}
