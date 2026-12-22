/**
 * Application.h
 *
 * Modern C++ refactor of the core startup sequence in `src/main.c` and `src/libmain.c`.
 * This class acts as the central object-oriented root of the IDE,
 * instantiating and owning all major C++ managers.
 */

#ifndef GEANY_APPLICATION_H
#define GEANY_APPLICATION_H

#include <memory>
#include <string>
#include <vector>

namespace geany {

// Forward declarations of all managers
class DocumentManager;
class ProjectManager;
class PluginManager;
class KeybindingManager;
class FileTypeManager;
class ToolsManager;
class ConfigManager;

class Application {
public:
    Application();
    ~Application();

    // Prevent copying
    Application(const Application&) = delete;
    Application& operator=(const Application&) = delete;

    // Initializes the application state, configuration directories, and managers.
    // Replaces the sprawling `main_init()` in libmain.c.
    bool Initialize(int argc, char** argv);

    // Enters the main execution loop (typically handing off to GTK or Qt).
    int Run();

    // Cleanly shuts down the application, saving states and tearing down plugins.
    // Replaces `main_finalize()`.
    void Quit();
    void BindGoScintilla(intptr_t fnPtr, intptr_t objPtr);

    // --- Style Configurator theme bridge (thin forwarders to the Go backend,
    // which owns the shared ThemeManager; see geany-go/editor/theme.go) ---
    void SetThemeName(const std::string& name);
    std::string GetThemeName();
    void SetThemeStyle(const std::string& key, const std::string& fore, const std::string& back, bool bold, bool italic, int fontSize);
    void SetThemeFiletypeStyle(const std::string& filetype, const std::string& key, const std::string& fore, const std::string& back, bool bold, bool italic, int fontSize);
    void ResetThemeFiletype(const std::string& filetype);
    std::string GetThemeStyleFore(const std::string& filetype, const std::string& key);
    void ResetTheme();

    // --- Session snapshot bridge (thin forwarders to the Go backend,
    // see geany-go/session/snapshot.go). Counts and paths describe the
    // last captured or loaded snapshot; ReopenSession reopens through
    // the Go editor registry and returns the opened count, or -1 when
    // no editor backend or no valid snapshot is available.
    int CaptureSession(const std::string& theme, const std::string& frontend);
    int SessionDocCount();
    std::string SessionDocPath(int index);
    int ApplySessionTheme();
    int SaveSession(const std::string& path);
    int LoadSession(const std::string& path);
    int ReopenSession();

    // --- Configurator list bridge (thin forwarders to the Go backend,
    // see the configuratorRow projection in geany-go/main.go). Counts and
    // cell strings describe the effective rows for one filetype ("" for
    // the base table); out-of-range cells read as "".
    int ConfiguratorRowCount(const std::string& filetype);
    std::string ConfiguratorRowKey(const std::string& filetype, int index);
    std::string ConfiguratorRowFore(const std::string& filetype, int index);
    std::string ConfiguratorRowBack(const std::string& filetype, int index);
    std::string ConfiguratorRowBadge(const std::string& filetype, int index);

    // --- Project bridge (thin forwarders to the Go backend, which
    // owns the project registry; see GeanyGo_Project_* in
    // geany-go/main.go). Create/Open report success as bool; Close
    // is infallible like its Go counterpart.
    bool CreateProject(const std::string& name, const std::string& filename, const std::string& basePath);
    bool OpenProject(const std::string& filename);
    void CloseProject();

    // --- Accessors for Managers ---
    DocumentManager* GetDocumentManager() const { return m_docManager.get(); }
    ProjectManager* GetProjectManager() const { return m_projManager.get(); }
    PluginManager* GetPluginManager() const { return m_pluginManager.get(); }
    KeybindingManager* GetKeybindingManager() const { return m_keyManager.get(); }
    FileTypeManager* GetFileTypeManager() const { return m_fileTypeManager.get(); }
    ToolsManager* GetToolsManager() const { return m_toolsManager.get(); }
    ConfigManager* GetConfigManager() const { return m_configManager.get(); }

private:
    bool m_initialized;

    // Core IDE Managers
    std::unique_ptr<DocumentManager> m_docManager;
    std::unique_ptr<ProjectManager> m_projManager;
    std::unique_ptr<PluginManager> m_pluginManager;
    std::unique_ptr<KeybindingManager> m_keyManager;
    std::unique_ptr<FileTypeManager> m_fileTypeManager;
    std::unique_ptr<ToolsManager> m_toolsManager;
    std::unique_ptr<ConfigManager> m_configManager;

    // Parses raw command line arguments into an internal vector.
    void ParseArgs(int argc, char** argv);
    std::vector<std::string> m_args;
};

} // namespace geany

#endif // GEANY_APPLICATION_H
