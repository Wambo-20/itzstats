# 0.6.0 test 2
Development branch, no stable release.
- File-backed UI preferences (theme, expanded navigation, read and dismissed notifications), instead of depending on browser localStorage. Preferences are per installed UI/collector, not cross-device synchronized.
- Collapsible left icon navigation, retained narrow Windows tray view, tooltips and labels.
- Achievement rules beside each category and in individual medal details, matched against existing successful-completion logic.
- Separate medal showcase, grouped by collection, only earned medals, detail and sharing remain available.
- Maintenance uses the same server-side records; Windows paired mode remains read-only. Server must be updated before testing.
- Original 0.6.0 development features: annual review export, stronger story card gradients, confirmed maintenance tasks with one-time reminders, general fallback, daily seven database snapshots. Backups are not full migration backups.
- Still open: new secret/ monthly medal art and definitions, full DE/EN translation, cross-device read/dismiss and maintenance editing, visual and real hardware tests.
