package de.itzdruckt.itzstats.hub;

import android.app.*;
import android.content.*;
import android.os.*;
import android.net.wifi.WifiManager;
import android.util.Log;
import java.io.*;
import java.lang.Process;

public class TrackerService extends Service {
    static final String STOP = "de.itzdruckt.itzstats.hub.STOP";
    static volatile String status = "Tracker gestoppt";
    private static volatile TrackerService current;
    private volatile boolean running;
    private Process child;
    private Thread worker;
    private PowerManager.WakeLock cpu;
    private WifiManager.WifiLock wifiLock;
    private WifiManager.MulticastLock multicast;
    private static final String CHANNEL = "tracker";
    @Override public IBinder onBind(Intent intent) { return null; }

    @Override public int onStartCommand(Intent intent, int flags, int id) {
        if (intent != null && STOP.equals(intent.getAction())) {
            HubPrefs.enable(this, false);
            stopSelf();
            return START_NOT_STICKY;
        }
        if (!HubPrefs.enabled(this)) { stopSelf(); return START_NOT_STICKY; }
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel(CHANNEL, "Dauerbetrieb", NotificationManager.IMPORTANCE_LOW));
        startForeground(1, notification("Tracker wird gestartet"));
        if (!running) {
            running = true;
            current = this;
            status = "Tracker wird gestartet";
            acquireLocks();
            worker = new Thread(this::supervise, "itzstats-supervisor");
            worker.start();
        }
        return START_STICKY;
    }
    private Notification notification(String message) {
        PendingIntent open = PendingIntent.getActivity(this, 0, new Intent(this, MainActivity.class),
                PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        PendingIntent stop = PendingIntent.getService(this, 1, new Intent(this, TrackerService.class).setAction(STOP),
                PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        return new Notification.Builder(this, CHANNEL).setSmallIcon(android.R.drawable.stat_notify_sync)
                .setContentTitle("itzStats Hub").setContentText(message).setOngoing(true)
                .setContentIntent(open).addAction(new Notification.Action.Builder(null, "Stoppen", stop).build()).build();
    }
    private void update(String value) {
        if (!running) return;
        status = value;
        getSystemService(NotificationManager.class).notify(1, notification(value));
    }
    @SuppressWarnings("deprecation") private void acquireLocks() {
        try {
            cpu = getSystemService(PowerManager.class).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "itzStats:tracker");
            cpu.setReferenceCounted(false); cpu.acquire();
            WifiManager wm = (WifiManager)getApplicationContext().getSystemService(WIFI_SERVICE);
            if (wm != null) {
                wifiLock = wm.createWifiLock(WifiManager.WIFI_MODE_FULL_HIGH_PERF, "itzStats:network");
                wifiLock.setReferenceCounted(false); wifiLock.acquire();
                multicast = wm.createMulticastLock("itzStats:discovery");
                multicast.setReferenceCounted(false); multicast.acquire();
            }
        } catch (RuntimeException e) { Log.w("itzStats", "Energiesperren nur teilweise verfügbar"); }
    }
    // Übernimmt geänderte Einstellungen. Die Überwachung startet den Tracker gleich wieder.
    static void restartTracker() {
        TrackerService s = current;
        if (s != null) synchronized (s) { if (s.child != null) s.child.destroy(); }
    }
    private void supervise() {
        while (running) {
            Process p = null;
            try {
                File data = new File(getFilesDir(), "tracker");
                if (!data.isDirectory() && !data.mkdirs()) throw new IOException("Datenordner fehlt");
                File binary = new File(getApplicationInfo().nativeLibraryDir, "libitzstats.so");
                ProcessBuilder builder = new ProcessBuilder(binary.getAbsolutePath()).directory(data).redirectErrorStream(true);
                builder.environment().put("ITZSTATS_DATA", data.getAbsolutePath());
                builder.environment().put("ITZSTATS_PASSWORD", HubPrefs.password(this));
                builder.environment().put("ITZSTATS_LISTEN", "127.0.0.1:8765");
                builder.environment().put("ITZSTATS_SYNC", "true");
                builder.environment().put("ITZSTATS_ANDROID", "true");
                String lanKey = HubPrefs.lanKey(this);
                if (lanKey != null) builder.environment().put("ITZSTATS_VIEW_KEY", lanKey);
                builder.environment().put("TZ", java.util.TimeZone.getDefault().getID());
                synchronized (this) {
                    if (!running) break;
                    child = p = builder.start();
                }
                update("Tracker läuft");
                try (InputStream input = p.getInputStream()) {
                    byte[] buffer = new byte[4096];
                    while (running && input.read(buffer) != -1) { /* avoid logging secrets */ }
                }
                p.waitFor();
                if (running) update("Tracker beendet, Neustart folgt");
            } catch (Exception e) {
                if (running) {
                    Log.w("itzStats", "Trackerstart fehlgeschlagen: " + e.getClass().getSimpleName());
                    update("Tracker nicht erreichbar, Neustart folgt");
                }
            } finally {
                synchronized (this) {
                    if (p != null && p.isAlive()) p.destroyForcibly();
                    if (child == p) child = null;
                }
            }
            if (running) try { Thread.sleep(4000); } catch (InterruptedException ignored) {}
        }
    }
    @Override public void onDestroy() {
        running = false;
        if (current == this) current = null;
        synchronized (this) { if (child != null) child.destroyForcibly(); }
        if (worker != null) worker.interrupt();
        if (multicast != null && multicast.isHeld()) multicast.release();
        if (wifiLock != null && wifiLock.isHeld()) wifiLock.release();
        if (cpu != null && cpu.isHeld()) cpu.release();
        status = "Tracker gestoppt";
        stopForeground(STOP_FOREGROUND_REMOVE);
        super.onDestroy();
    }
}
