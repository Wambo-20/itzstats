# Next update development
This branch is not a distributable update. Existing 0.5.4 releases are unchanged.

Implemented for review:
- Light/dark/system appearance for all three existing interfaces.
- Dismiss individual/all notifications in each UI; this hides them locally and does not erase earned awards. Server pairing remains read-only. Cross-device read/delete acknowledgement is not yet implemented.
- Explicit model selection and time-based maintenance catalog (confirmed primary sources only). Other FDM models use general inspection guidance. Per-printer maintenance confirmations are saved in the collector's database. Connected Windows shows the same maintenance records read-only. Unknown past maintenance stays unknown; observed hours are not machine lifetime hours. Background reminders emit once per confirmed task baseline through the existing notification pipeline. Adjustable generic intervals remain open.
- Annual recap using recorded successful completions and PNG export with existing username mechanism and real statistics.
- Daily consistent Bolt database snapshots, seven dated copies in Backups. No snapshot of separate encryption identity files; not a full migration/remote backup. Existing export or host backup is still required for disaster recovery.
- More visible color tint on story cards.

Still open: new secret/monthly medals and matching art, full DE/EN translation, cross-device notification state; verify visually and test real printers and migration before publishing. No change to printer connectivity or statistics calculation.
