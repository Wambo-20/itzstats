package de.itzdruckt.itzstats.hub;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.util.Log;

public class BootReceiver extends BroadcastReceiver {
    @Override public void onReceive(Context c, Intent i) {
        if (Intent.ACTION_BOOT_COMPLETED.equals(i.getAction()) && HubPrefs.enabled(c)
                && HubPrefs.get(c).getBoolean("autostart", false)) {
            try { c.startForegroundService(new Intent(c, TrackerService.class)); }
            catch (RuntimeException e) { Log.w("itzStats", "Autostart nicht möglich"); }
        }
    }
}
