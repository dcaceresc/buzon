import Cocoa

// Compilation: swiftc menubar.swift -o menubar
// Usage: ./menubar <mailrailPath>

class MenubarController: NSObject {
    private var statusItem: NSStatusItem
    private var mailrailPath: String
    private var unreadCount: Int = 0
    
    init(mailrailPath: String) {
        self.mailrailPath = mailrailPath
        self.statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        super.init()
        
        setupMenu()
        updateTitle()
        setupNotifications()
    }
    
    private func setupMenu() {
        let menu = NSMenu()
        
        let openItem = NSMenuItem(title: "Open Mailrail", action: #selector(openMailrail), keyEquivalent: "o")
        openItem.target = self
        menu.addItem(openItem)
        
        let composeItem = NSMenuItem(title: "Compose Message", action: #selector(openCompose), keyEquivalent: "n")
        composeItem.target = self
        menu.addItem(composeItem)
        
        menu.addItem(NSMenuItem.separator())
        
        let refreshItem = NSMenuItem(title: "Check for Mail", action: #selector(refreshMail), keyEquivalent: "r")
        refreshItem.target = self
        menu.addItem(refreshItem)
        
        menu.addItem(NSMenuItem.separator())
        
        let quitItem = NSMenuItem(title: "Quit Menubar Helper", action: #selector(terminate), keyEquivalent: "q")
        quitItem.target = self
        menu.addItem(quitItem)
        
        statusItem.menu = menu
    }
    
    private func updateTitle() {
        if let button = statusItem.button {
            // Using a system symbol or a custom string
            let icon = unreadCount > 0 ? "✉️ " : "📩 "
            button.title = icon + (unreadCount > 0 ? "\(unreadCount)" : "")
        }
    }
    
    private func setupNotifications() {
        // Listen for updates from the main Mailrail Go process
        DistributedNotificationCenter.default().addObserver(
            self,
            selector: #selector(handleUpdateNotification(_:)),
            name: NSNotification.Name("io.github.dcaceresc.mailrail.UpdateUnread"),
            object: nil
        )
    }
    
    @objc private func handleUpdateNotification(_ notification: Notification) {
        if let userInfo = notification.userInfo,
           let countString = userInfo["count"] as? String,
           let count = Int(countString) {
            self.unreadCount = count
            updateTitle()
        }
    }
    
    @objc private func openMailrail() {
        runTerminalCommand(command: "'\(mailrailPath)'")
    }
    
    @objc private func openCompose() {
        runTerminalCommand(command: "'\(mailrailPath)' send")
    }
    
    @objc private func refreshMail() {
        // Trigger a notification that the Go app can listen for, or just run a command
        DistributedNotificationCenter.default().postNotificationName(
            NSNotification.Name("io.github.dcaceresc.mailrail.RefreshRequest"),
            object: nil,
            userInfo: nil,
            deliverImmediately: true
        )
    }
    
    private func runTerminalCommand(command: String) {
        let script = """
        tell application "Terminal"
            activate
            if (count of windows) is 0 then
                do script "\(command)"
            else
                do script "\(command)" in window 1
            end if
        end tell
        """
        
        if let appleScript = NSAppleScript(source: script) {
            var error: NSDictionary?
            appleScript.executeAndReturnError(&error)
        }
    }
    
    @objc private func terminate() {
        NSApplication.shared.terminate(nil)
    }
}

let args = ProcessInfo.processInfo.arguments
guard args.count > 1 else {
    print("Usage: ./menubar <mailrailPath>")
    exit(1)
}

let mailrailPath = args[1]

let app = NSApplication.shared
let controller = MenubarController(mailrailPath: mailrailPath)
app.setActivationPolicy(.prohibited) // Run as a background agent
app.run()
