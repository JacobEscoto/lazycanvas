// Package watcher polls Canvas LMS data in the background to keep the local
// cache fresh, notifies listeners of updates, and sends native desktop
// notifications for approaching deadlines using OS-provided tools.
package watcher

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// Send displays a desktop notification with the given title and body.
func Send(title, body string) error {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" {
		return nil
	}

	switch runtime.GOOS {
	case "linux":
		return exec.Command("notify-send", "--app-name=LazyCanvas", title, body).Run()

	case "darwin":
		script := fmt.Sprintf(`display notification %q with title %q`, body, title)
		return exec.Command("osascript", "-e", script).Run()

	case "windows":
		ps := fmt.Sprintf(`
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
$template = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02)
$textNodes = $template.GetElementsByTagName("text")
$textNodes.Item(0).AppendChild($template.CreateTextNode(%q)) > $null
$textNodes.Item(1).AppendChild($template.CreateTextNode(%q)) > $null
$toast = [Windows.UI.Notifications.ToastNotification]::new($template)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("LazyCanvas").Show($toast)
`, title, body)
		return exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps).Run()

	default:
		return fmt.Errorf("notifications not supported on %s", runtime.GOOS)
	}
}
